#!/usr/bin/env python3
"""Real code contexts, inotify and loopback TCP across native VM execution pause."""
import argparse
import base64
from concurrent.futures import ThreadPoolExecutor, TimeoutError as FutureTimeout
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time


ECHO = '''import os,socketserver,threading
class Echo(socketserver.BaseRequestHandler):
 def handle(self):
  while True:
   data=self.request.recv(16384)
   if not data:return
   self.request.sendall(data)
class Server(socketserver.ThreadingTCPServer):
 allow_reuse_address=True
 daemon_threads=True
server=Server(('127.0.0.1',8081),Echo)
threading.Thread(target=server.serve_forever,daemon=True).start()
os.getpid()
'''


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--root', type=Path, required=True)
    parser.add_argument('--sdk-directory', type=Path, required=True)
    parser.add_argument('--expected-mode', choices=('cold', 'warm'), required=True)
    parser.add_argument('--in-netns', action='store_true')
    args = parser.parse_args()
    root = args.root
    assert root.parent == Path('/var/lib') and root.name.startswith('osv-offline-validation-20261030-') and root.resolve() == root
    assert args.sdk_directory.resolve().is_relative_to(root)
    if not args.in_netns:
        pid = subprocess.check_output(['systemctl', 'show', '-p', 'MainPID', '--value', root.name + '-api.service'], text=True).strip()
        assert int(pid) > 1
        raise SystemExit(subprocess.run(['nsenter', '-t', pid, '-n', sys.executable, __file__,
                                        *sys.argv[1:], '--in-netns']).returncode)
    sys.path.insert(0, str(args.sdk_directory / 'python'))
    import osv_sandbox_client as sdk
    config = json.loads((root / 'config.production.json').read_text())
    options = dict(ca_file=str(root / 'tls/ca.crt'), cert_file=str(root / 'tls/client.crt'),
                   key_file=str(root / 'tls/client.key'), request_timeout_seconds=30)
    origin = 'https://localhost:' + config['listen'].rsplit(':', 1)[1]
    a = sdk.Client(origin, token=(root / 'secrets/token').read_text(), **options)
    b = sdk.Client(origin, token=(root / 'secrets/token-b').read_text(), **options)
    cases, sessions, connections = [], [], []
    report = dict(passed=False, suite='stateful-native-pause-real-kvm/v1', expected_mode=args.expected_mode,
                  cases=cases, performance_gate_evidence=False,
                  installed_sdk_sha256=hashlib.sha256(Path(sdk.__file__).read_bytes()).hexdigest())

    def check(name, ok):
        assert ok, name
        assert name not in cases
        cases.append(name)
        print('PASS ' + name, flush=True)

    def until(predicate, timeout=8):
        deadline = time.monotonic() + timeout
        while True:
            value = predicate()
            if value:
                return value
            assert time.monotonic() < deadline, 'bounded state observation expired'
            time.sleep(.025)

    def denied(name, action, statuses=(409,), code='session_paused'):
        try:
            action()
        except sdk.APIError as error:
            check(name, error.status in statuses and (code is None or error.code == code))
        else:
            raise AssertionError(name + ' unexpectedly accepted')

    def create():
        until(lambda: a.doctor()['vm_capacity']['active'] == 0, 10)
        if args.expected_mode == 'warm':
            until(lambda: any(p['name'] == 'code' and p['ready'] >= 1 for p in a.doctor()['warm_pool']['profiles']), 35)
        deadline = time.monotonic() + 35
        while True:
            try:
                session = a.create_session(sdk.SessionRequest(memory_mib=1024, vcpus=1, ttl_ms=120000))
                break
            except sdk.APIError as error:
                if error.status != 429 or error.code != 'busy' or time.monotonic() >= deadline:
                    raise
                report['pre_admission_busy_rejections_observed'] = report.get('pre_admission_busy_rejections_observed', 0) + 1
                time.sleep(.1)  # explicit rejected admission; never retry an uncertain result
        sessions.append(session)
        check('actual-route-' + str(len(report.setdefault('session_ids', [])) + 1), session.info().startup_mode == args.expected_mode)
        report['session_ids'].append(session.id)
        return session

    def context_ready(controller, context):
        return until(lambda: (v if (v := controller.get(context.id)).state == 'idle' else None))

    def journal(execution):
        cursor, events = 0, []
        deadline = time.monotonic() + 20
        while True:
            page = execution.poll(cursor)
            events.extend(row['event'] for row in page['events'])
            cursor = page['next_sequence']
            if page['status'] != 'running' and cursor == page['last_sequence']:
                assert page['status'] == 'completed' and events[-1]['type'] == 'finished' and events[-1]['context_usable']
                return events
            assert time.monotonic() < deadline
            time.sleep(.025)

    def code(controller, context, source):
        events = journal(controller.execute(context, source, timeout_ms=20000))
        assert not any(v['type'] == 'error' for v in events)
        return next((v['data'].get('text/plain') for v in reversed(events) if v['type'] == 'result' and v['is_main_result']), None)

    def server(session):
        context = context_ready(session.code, session.code.default())
        pid = int(code(session.code, context, ECHO))
        assert pid > 1 and pid == context.pid
        return context, pid

    def open_port(session):
        connection = session.ports.open(8081, timeout_ms=45000, idle_timeout_ms=45000, max_bytes=65536)
        connections.append(connection)
        return connection

    def echo(connection, payload):
        connection.write(payload)
        output = bytearray()
        while len(output) < len(payload):
            frame = connection.read_frame()
            assert frame.kind == 'data'
            output.extend(frame.data)
        assert output == payload

    def closed_transport(connection, allow_confirmed_terminal=False):
        def termination():
            frame = connection.read_frame()
            if allow_confirmed_terminal and frame.kind == 'eof':
                frame = connection.read_frame()
            return frame

        with ThreadPoolExecutor(max_workers=1) as pool:
            pending = pool.submit(termination)
            try:
                frame = pending.result(timeout=1.5)
            except sdk.TransportError:
                return True
            except FutureTimeout:
                connection.close()
                return False
            return (allow_confirmed_terminal and frame.kind == 'finished' and
                    frame.info['status'] in ('completed', 'cancelled', 'failed'))

    try:
        cap = a.capabilities()
        check('signed-stateful-opt-in-contract', cap['artifact_authenticated'] and all(cap['features'][key] for key in
              ('pause_resume', 'code_contexts', 'file_watch', 'port_forward')))
        s = create()
        controller = s.code
        contexts = {language: context_ready(controller, controller.default(language))
                    for language in ('python', 'javascript', 'typescript')}
        check('python-memory-created', code(controller, contexts['python'], 'paused_value=41\npaused_value') == '41')
        check('javascript-memory-created', code(controller, contexts['javascript'], 'globalThis.pausedValue=41; pausedValue') == '41')
        check('typescript-memory-created', code(controller, contexts['typescript'], 'globalThis.pausedTS=41; (globalThis.pausedTS as number)') == '41')
        watcher = s.start_file_watch('/workspace')
        s.write_file('/workspace/before-stateful-pause', b'before')
        def observed_initial_write():
            page = watcher.poll()
            return page if any(v['name'] == 'before-stateful-pause' for v in page['events']) else None

        before = until(observed_initial_write)
        check('real-inotify-event-before-pause', before['info']['state'] == 'watching')
        server_context, server_pid = server(s)
        port = open_port(s)
        data = bytes(range(256)) * 4
        echo(port, data)
        check('real-loopback-tcp-before-pause', port.info()['status'] == 'open')
        stop_watch = s.start_file_watch('/workspace')
        timed_watch = s.start_file_watch('/workspace', timeout_ms=600)
        paused = s.pause()
        checkpoint = root / 'results/stateful-paused.json'
        temporary = checkpoint.with_suffix('.new')
        temporary.write_text(json.dumps(dict(session_id=s.id, state=paused.state, lease_revision=paused.lease_revision)) + '\n')
        temporary.replace(checkpoint)
        check('same-live-owner-paused', paused.state == 'paused')
        denied('paused-context-query-denied', lambda: controller.get(contexts['python'].id))
        denied('paused-code-submission-denied', lambda: controller.execute(contexts['python'], '42'))
        denied('paused-new-watch-denied', lambda: s.start_file_watch('/workspace'))
        denied('paused-file-write-denied', lambda: s.write_file('/workspace/never-written', b'no'))
        denied('foreign-resume-hidden', lambda: sdk.Session(b, s.created).resume(), (404,), None)
        check('paused-watch-local-journal-readable', watcher.poll()['info']['state'] == 'watching')
        check('paused-watch-local-stop', stop_watch.stop() and stop_watch.poll()['complete'])
        until(lambda: timed_watch.poll()['complete'])
        check('paused-watch-original-host-timeout', timed_watch.poll()['info']['state'] == 'closed')
        time.sleep(.2)
        s.resume()
        for language, original in contexts.items():
            observed = context_ready(controller, original)
            check(language + '-same-context-pid-generation', (observed.id, observed.pid, observed.generation) ==
                  (original.id, original.pid, original.generation))
        check('python-memory-preserved', code(controller, contexts['python'], 'paused_value+1') == '42')
        check('javascript-memory-preserved', code(controller, contexts['javascript'], 'pausedValue+1') == '42')
        check('typescript-memory-preserved', code(controller, contexts['typescript'], '(globalThis.pausedTS as number)+1') == '42')
        echo(port, data[::-1])
        check('original-port-and-service-continue', controller.get(server_context.id).pid == server_pid)
        s.write_file('/workspace/after-stateful-pause', b'after')
        until(lambda: any(v['name'] == 'after-stateful-pause' for v in watcher.poll(before['next_sequence'])['events']))
        check('original-inotify-stream-continues', watcher.poll(before['next_sequence'])['info']['id'] == watcher.id)
        check('stopped-watch-not-resurrected', stop_watch.poll()['complete'])
        watcher.stop()
        active = controller.execute(contexts['python'], "import os,time\nphase_counter=globals().get('phase_counter',0)+1\nprint('STATEFUL-ACTIVE',flush=True)\nwhile not os.path.exists('/workspace/release-code'): time.sleep(.01)\nphase_counter", timeout_ms=15000)
        until(lambda: any(v['event']['type'] == 'stdout' and b'STATEFUL-ACTIVE' in base64.b64decode(v['event']['data']) for v in active.poll()['events']))
        s.pause()
        denied('paused-original-code-journal-is-guest-operation', active.poll)
        denied('paused-code-cancel-is-guest-operation', active.cancel)
        s.resume()
        s.write_file('/workspace/release-code', b'go')
        events = journal(active)
        check('same-code-execution-finishes-once', sum(v['type'] == 'started' for v in events) == 1 and
              any(v['type'] == 'result' and v['data'].get('text/plain') == '1' for v in events))
        check('same-code-state-after-running-pause', code(controller, contexts['python'], 'phase_counter') == '1')
        s.pause()
        started = time.monotonic()
        denied('paused-port-cancel-has-no-guest-terminal-proof', port.cancel)
        check('paused-port-host-cancel-bounded', time.monotonic() - started < 1.5)
        check('paused-port-host-transport-closes', closed_transport(port))
        denied('paused-port-new-guest-open-denied', lambda: open_port(s))
        time.sleep(2.3)
        denied('paused-port-info-requires-guest-proof', port.info)
        check('paused-port-wait-exceeds-active-budget-without-killing-owner', s.info().state == 'paused')
        s.resume()
        def guest_terminal():
            observed = port.info()
            report['last_observed_original_port'] = observed
            return observed if observed['status'] in ('completed', 'cancelled', 'failed') else None

        terminal = until(guest_terminal, 5)
        valid_terminal = ((terminal['status'] == 'completed' and terminal['error'] is None) or
                          (terminal['status'] == 'cancelled' and terminal['error'] in ('cancelled', 'service_closed')) or
                          (terminal['status'] == 'failed' and terminal['error'] == 'connection_lost'))
        check('resume-reconciles-original-port-id', terminal['id'] == port.id and valid_terminal and
              terminal['sent_bytes'] == terminal['received_bytes'] == len(data) * 2)
        replacement_port = open_port(s)
        echo(replacement_port, data)
        check('confirmed-terminal-releases-port-capacity', replacement_port.info()['status'] == 'open')
        s.start_file_watch('/workspace')
        s.pause();started = time.monotonic();s.close();sessions.remove(s)
        check('paused-close-with-code-watch-port-bounded', time.monotonic() - started < 2)
        denied('closed-stateful-owner-cannot-resume', s.resume, (404, 410), None)
        ttl = create()
        context_ready(ttl.code, ttl.code.default())
        ttl_watch = ttl.start_file_watch('/workspace')
        server(ttl)
        ttl_port = open_port(ttl)
        echo(ttl_port, data)
        ttl.set_timeout(1500)
        ttl.pause()

        def expired():
            try:
                ttl.info()
            except sdk.APIError as error:
                return error.status in (404, 410)
            return False

        until(expired, 7)
        denied('stateful-TTL-cannot-resume', ttl.resume, (404, 410), None)
        denied('stateful-TTL-watch-owner-gone', ttl_watch.poll, (404, 410), None)
        check('stateful-TTL-host-port-transport-closes', closed_transport(ttl_port, allow_confirmed_terminal=True))
        sessions.remove(ttl)
        replacement = create()
        check('stateful-physical-and-tenant-capacity-recovered', replacement.info().state == 'running')
        replacement.close();sessions.remove(replacement)
        report.update(passed=True,original_contexts={language: vars(value) for language, value in contexts.items()},
                      original_server_guest_pid=server_pid,original_port_id=port.id)
    finally:
        for connection in connections:
            connection.close()
        for session in sessions:
            try:
                session.close()
            except sdk.APIError as error:
                if error.status not in (404, 410):
                    raise
        report['case_count'] = len(cases)
        (root / 'results/stateful-pause.json').write_text(json.dumps(report, indent=2) + '\n')
    print(json.dumps(dict(passed=True,case_count=len(cases))), flush=True)


if __name__ == '__main__':
    main()
