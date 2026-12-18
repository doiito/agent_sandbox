#!/usr/bin/env python3
"""Production API/owner KVM execution pause across Python, Node and MCP clients."""
import argparse
import hashlib
import json
import os
from pathlib import Path
import queue
import subprocess
import sys
import threading
import time


class MCP:
    def __init__(self, binary, config, stderr):
        self.process = subprocess.Popen([str(binary), '-config', str(config)], stdin=subprocess.PIPE,
                                        stdout=subprocess.PIPE, stderr=stderr)
        self.messages = queue.Queue()
        self.pending = {}
        self.sequence = 0
        self.reader = threading.Thread(target=self.read, daemon=True)
        self.reader.start()

    def read(self):
        try:
            while True:
                line = self.process.stdout.readline((32 << 20) + 1)
                if not line:
                    break
                if len(line) > 32 << 20:
                    raise ValueError('MCP frame exceeds limit')
                self.messages.put(json.loads(line))
        except BaseException as error:
            self.messages.put(error)
        finally:
            self.messages.put(None)

    def request(self, name, arguments):
        self.sequence += 1
        value = {'jsonrpc': '2.0', 'id': self.sequence, 'method': 'tools/call',
                 'params': {'name': name, 'arguments': arguments, '_meta': {
                     'io.modelcontextprotocol/protocolVersion': '2026-07-28',
                     'io.modelcontextprotocol/clientCapabilities': {}}}}
        self.process.stdin.write(json.dumps(value).encode() + b'\n')
        self.process.stdin.flush()
        return self.sequence

    def receive(self, identity):
        deadline = time.monotonic() + 25
        while identity not in self.pending:
            value = self.messages.get(timeout=max(.01, deadline - time.monotonic()))
            assert isinstance(value, dict) and 'id' in value, 'MCP ended or returned invalid frame'
            assert value['id'] not in self.pending, 'duplicate MCP reply'
            self.pending[value['id']] = value
        value = self.pending.pop(identity)
        assert 'error' not in value, 'MCP rejected native execution action'
        result = value['result']
        assert result['resultType'] == 'complete' and result['isError'] is False
        assert result['structuredContent'] == json.loads(result['content'][0]['text'])
        return result['structuredContent']

    def call(self, name, **arguments):
        return self.receive(self.request(name, arguments))

    def stop(self):
        self.process.stdin.close()
        assert self.process.wait(timeout=5) == 0, 'MCP process did not shut down cleanly'
        self.reader.join(timeout=2)
        assert not self.reader.is_alive()


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--root', type=Path, required=True)
    p.add_argument('--sdk-directory', type=Path, required=True)
    p.add_argument('--node-script', type=Path, required=True)
    p.add_argument('--mcp-binary', type=Path, required=True)
    p.add_argument('--expected-mode', choices=('cold', 'warm'), required=True)
    p.add_argument('--in-netns', action='store_true')
    args = p.parse_args()
    root = args.root
    assert root.parent == Path('/var/lib') and root.name.startswith('osv-offline-validation-20261030-') and root.resolve() == root
    assert args.sdk_directory.resolve().is_relative_to(root) and args.mcp_binary.resolve().is_relative_to(root)
    if not args.in_netns:
        pid = subprocess.check_output(['systemctl', 'show', '-p', 'MainPID', '--value', root.name + '-api.service'], text=True).strip()
        assert int(pid) > 1
        argv = ['nsenter', '-t', pid, '-n', sys.executable, __file__, *sys.argv[1:], '--in-netns']
        raise SystemExit(subprocess.run(argv).returncode)
    sys.path.insert(0, str(args.sdk_directory / 'python'))
    import osv_sandbox_client as sdk
    config = json.loads((root / 'config.production.json').read_text())
    origin = 'https://localhost:' + config['listen'].rsplit(':', 1)[1]
    options = dict(ca_file=str(root / 'tls/ca.crt'), cert_file=str(root / 'tls/client.crt'),
                   key_file=str(root / 'tls/client.key'), request_timeout_seconds=30)
    a = sdk.Client(origin, token=(root / 'secrets/token').read_text(), **options)
    b = sdk.Client(origin, token=(root / 'secrets/token-b').read_text(), **options)
    cases, sessions = [], []

    def check(name, value):
        assert value, name
        cases.append(name)

    def rejected(name, action, status, code=None):
        try:
            action()
        except sdk.APIError as error:
            check(name, error.status == status and (code is None or error.code == code))
        else:
            raise AssertionError(name + ' accepted')

    def until(predicate, timeout=5):
        deadline = time.monotonic() + timeout
        while not predicate():
            assert time.monotonic() < deadline, 'bounded observation expired'
            time.sleep(.02)

    def create(ttl=60000, explicit_quota_retry=False):
        if args.expected_mode == 'warm':
            def ready():
                doctor = a.doctor()
                pool = doctor['warm_pool']
                return (pool['healthy'] and not pool['memory_pressure'] and
                        doctor['vm_capacity']['active'] == 0 and
                        len(pool['profiles']) == 1 and pool['profiles'][0]['ready'] >= 1)
            until(ready, 22)  # observe readiness before an admission; no cold fallback
        deadline = time.monotonic() + 22
        while True:
            try:
                s = a.create_session(sdk.SessionRequest(memory_mib=128, vcpus=1, ttl_ms=ttl))
                sessions.append(s)
                return s
            except sdk.APIError as error:
                if not explicit_quota_retry or error.status != 429 or time.monotonic() >= deadline:
                    raise
                time.sleep(.1)  # only an explicit pre-admission quota rejection

    mcp = None
    stderr = (root / 'results/native-execution-mcp.stderr.log').open('xb')
    mcp_config = root / 'vmm-control/mcp-execution.json'
    mcp_config.write_text(json.dumps(dict(api_url=origin, ca_file=options['ca_file'], cert_file=options['cert_file'],
                                          key_file=options['key_file'], token_file=str(root / 'secrets/token'), max_in_flight=1)) + '\n')
    mcp_config.chmod(0o600)
    try:
        check('signed-opt-in-capability', a.capabilities()['features']['pause_resume'] is True)
        s = create()
        initial = s.info()
        check('expected-route', initial.startup_mode == args.expected_mode)
        marker = '/workspace/native-execution-marker'
        s.write_file(marker, b'preserved')
        command = s.start_command(sdk.SessionCommand('/bin/bash', ('-c',
            "volatile=kept-in-guest-memory; printf 'ready\\n'; while ! read -r -t 0.01 trigger; do :; done; printf '%s:%s' \"$volatile\" \"$trigger\""),
            timeout_ms=20000, interactive_stdin=True))
        until(lambda: bool(command.poll()['events']) and command.poll()['info'].get('pid', 0) > 1)
        paused = s.pause()
        check('python-pause-confirmed', paused.state == 'paused' and paused.lease_revision == initial.lease_revision + 1)
        check('pause-keeps-expiry-and-hard-lifetime', paused.expires_at == initial.expires_at and paused.max_expires_at == initial.max_expires_at)
        checkpoint = root / 'results/native-execution-paused.json'
        temporary = checkpoint.with_suffix('.new')
        temporary.write_text(json.dumps(dict(session_id=s.id, state=paused.state, lease_revision=paused.lease_revision)) + '\n')
        temporary.replace(checkpoint)
        time.sleep(5.3)  # cross the production API heartbeat interval
        check('paused-owner-survives-api-heartbeat', s.info().state == 'paused')
        renewed = s.set_timeout(30000)
        check('paused-renewal-revision', renewed.state == 'paused' and renewed.lease_revision > paused.lease_revision)
        rejected('foreign-pause-404', lambda: sdk.Session(b, s.created).pause(), 404)
        rejected('paused-capacity-retained', lambda: a.create_session(sdk.SessionRequest(ttl_ms=10000)), 429)
        rejected('paused-file-denied', lambda: s.read_file(marker), 409, 'session_paused')
        rejected('paused-command-denied', lambda: s.start_command(sdk.SessionCommand('/bin/sh')), 409, 'session_paused')
        rejected('paused-stdin-denied', lambda: command.submit_stdin(b'never-send\n'), 409, 'session_paused')
        rejected('paused-cancel-denied', command.kill, 409, 'session_paused')
        check('paused-command-journal-readable', command.poll()['info']['state'] == 'running')
        node = subprocess.run(['node', str(args.node_script), '--root', str(root), '--sdk-directory', str(args.sdk_directory / 'node'),
                               '--session-id', s.id, '--command-id', command.id], text=True, capture_output=True, timeout=20)
        (root / 'results/native-execution-node.log').write_text(node.stdout + node.stderr)
        check('node-cross-client-resume', node.returncode == 0)
        result = command.wait()
        check('volatile-memory-and-original-command-continue', result.succeeded and result.guest_result['stdout'] == 'ready\nkept-in-guest-memory:go')
        check('fresh-vsock-workspace-after-resume', s.read_file(marker) == b'preserved')
        mcp = MCP(args.mcp_binary, mcp_config, stderr)
        mcp.request('sandbox.session.pause', {'session_id': s.id})
        until(lambda: s.info().state == 'paused')
        cases.append('mcp-pause-known-by-independent-info')
        mcp.stop();mcp = None
        check('unobserved-mcp-reply-exit-keeps-known-state', s.info().state == 'paused')
        check('python-resumes-mcp-pause', s.resume().state == 'running')
        mcp = MCP(args.mcp_binary, mcp_config, stderr)
        work = mcp.request('sandbox.exec', {'session_id': s.id, 'entrypoint': '/bin/sh',
                                           'args': ['-c', 'sleep 5; printf mcp-work'], 'timeout_ms': 15000})

        def busy():
            try:
                s.read_file(marker)
            except sdk.APIError as error:
                return error.status == 429
            return False

        until(busy)
        reply = mcp.call('sandbox.session.pause', session_id=s.id)
        check('mcp-independent-lane-during-blocked-exec', reply['state'] == 'paused' and work not in mcp.pending)
        check('mcp-resume-during-blocked-exec', mcp.call('sandbox.session.resume', session_id=s.id)['state'] == 'running')
        completed = mcp.receive(work)
        check('mcp-original-exec-completes', completed['result']['state'] == 'succeeded' and completed['result']['protocol_ok'])
        mcp.stop();mcp = None
        s.pause()
        started = time.monotonic();s.close()
        check('idle-paused-api-close-bounded', time.monotonic() - started < 2)
        sessions.remove(s)
        ttl = create(2000)
        check('ttl-victim-paused', ttl.pause().state == 'paused')

        def expired():
            try:
                ttl.info()
            except sdk.APIError as error:
                return error.status in (404, 410)
            return False

        until(expired, 7)
        try:
            ttl.resume()
        except sdk.APIError as error:
            check('expired-owner-cannot-resume', error.status in (404, 410))
        else:
            raise AssertionError('expired paused owner resumed')
        sessions.remove(ttl)
        until(lambda: a.doctor()['vm_capacity']['active'] == 0)
        replacement = create(explicit_quota_retry=True)
        check('tenant-and-physical-capacity-recovered', replacement.info().state == 'running')
        replacement.close();sessions.remove(replacement)
        report = dict(passed=True, suite='native-execution-python-mcp-real-kvm/v1', expected_mode=args.expected_mode,
                      cases=cases, case_count=len(cases), performance_gate_evidence=False,
                      installed_python_sdk_sha256=hashlib.sha256(Path(sdk.__file__).read_bytes()).hexdigest(),
                      node_and_mcp_same_live_owner=True)
        (root / 'results/native-execution-python-mcp.json').write_text(json.dumps(report, indent=2) + '\n')
        print(json.dumps(dict(passed=True, cases=len(cases))), flush=True)
    finally:
        if mcp is not None:
            mcp.stop()
        stderr.close()
        mcp_config.unlink(missing_ok=True)
        for s in sessions:
            try:
                s.close()
            except sdk.APIError as error:
                if error.status not in (404, 410):
                    raise


if __name__ == '__main__':
    main()
