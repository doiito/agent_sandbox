#!/usr/bin/env python3
"""Real installed three-template catalog with execution control enabled."""
import argparse
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import time


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--root', type=Path, required=True)
    p.add_argument('--package', type=Path, required=True)
    p.add_argument('--expected-mode', choices=('cold', 'warm'), required=True)
    p.add_argument('--in-netns', action='store_true')
    args = p.parse_args()
    root = args.root
    assert root.parent == Path('/var/lib') and root.name.startswith('osv-offline-validation-20261030-')
    assert root.resolve() == root
    if not args.in_netns:
        pid = subprocess.check_output(['systemctl', 'show', '-p', 'MainPID', '--value',
                                       root.name + '-api.service'], text=True).strip()
        assert int(pid) > 1
        raise SystemExit(subprocess.run(['nsenter', '-t', pid, '-n', sys.executable,
                                        __file__, *sys.argv[1:], '--in-netns']).returncode)
    release, = (root / 'releases').iterdir()
    sys.path.insert(0, str(release / 'sdk/python'))
    import osv_sandbox_client as sdk
    config = json.loads((root / 'config.production.json').read_text())
    assert config['production'] is True and config['vm_execution_control'] is True
    options = dict(ca_file=str(root / 'tls/ca.crt'), cert_file=str(root / 'tls/client.crt'),
                   key_file=str(root / 'tls/client.key'), request_timeout_seconds=65)
    url = 'https://localhost:' + config['listen'].rsplit(':', 1)[1]
    a = sdk.Client(url, token=(root / 'secrets/token').read_text(), **options)
    b = sdk.Client(url, token=(root / 'secrets/token-b').read_text(), **options)
    cases, sessions, owners = [], [], []

    def check(name, value):
        assert value, name
        assert name not in cases
        cases.append(name)
        print('PASS ' + name, flush=True)

    def until(action, seconds=45):
        deadline = time.monotonic() + seconds
        while True:
            value = action()
            if value:
                return value
            assert time.monotonic() < deadline, 'catalog readiness deadline'
            time.sleep(.05)

    def ready():
        if args.expected_mode == 'warm':
            until(lambda: a.doctor()['warm_pool']['healthy'] and
                  all(row['ready'] >= 1 for row in a.doctor()['warm_pool']['profiles']))

    entries = a.templates()['templates']
    check('three-authenticated-installed-templates', len(entries) == 3 and
          all(row['available'] and row['capabilities']['artifact_authenticated'] for row in entries))
    by_id = {row['id']: row for row in entries}
    check('expected-template-identities', set(by_id) == {'linux', 'linux-code', 'python-science'})
    try:
        for template_id in ('linux', 'linux-code'):
            row = by_id[template_id]
            cap = row['capabilities']
            selected = sdk.TemplateSelector(cap['backend'], cap['artifact_manifest_sha256'])
            check(template_id + '-selected-capability', a.capabilities(template=selected)['features']['pause_resume'] is True)
            ready()
            session = a.create_session(sdk.SessionRequest(memory_mib=1024 if template_id == 'linux-code' else 128,
                                                        vcpus=1, ttl_ms=60000), template=selected)
            sessions.append(session)
            before = session.info()
            check(template_id + '-actual-route-and-template', before.startup_mode == args.expected_mode and
                  before.backend == selected.backend and before.artifact_manifest_sha256 == selected.artifact_manifest_sha256)
            owners.append(session.id)
            session.write_file('/workspace/catalog-marker', b'kept')
            command = session.start_command(sdk.SessionCommand('/bin/bash', ('-c',
                "volatile=preserved; printf ready; read trigger; printf '%s:%s' \"$volatile\" \"$trigger\""),
                timeout_ms=20000, interactive_stdin=True))
            until(lambda: bool(command.poll()['events']) and command.poll()['info'].get('pid', 0) > 1, 8)
            paused = session.pause()
            check(template_id + '-same-owner-paused', paused.id == session.id and paused.state == 'paused' and
                  paused.lease_revision == before.lease_revision + 1)
            check(template_id + '-paused-lifetime-retained', paused.expires_at == before.expires_at and
                  paused.max_expires_at == before.max_expires_at)
            try:
                sdk.Session(b, session.created).resume()
            except sdk.APIError as error:
                check(template_id + '-foreign-resume-hidden', error.status == 404)
            else:
                raise AssertionError('foreign owner resumed catalog session')
            try:
                session.read_file('/workspace/catalog-marker')
            except sdk.APIError as error:
                check(template_id + '-paused-guest-access-denied', error.status == 409 and error.code == 'session_paused')
            else:
                raise AssertionError('paused guest accessed')
            resumed = session.resume()
            check(template_id + '-same-owner-resumed', resumed.id == before.id and resumed.state == 'running')
            command.submit_stdin(b'go\n')
            result = command.wait()
            check(template_id + '-volatile-memory-and-command-retained', result.succeeded and
                  result.guest_result['stdout'] == 'readypreserved:go' and
                  session.read_file('/workspace/catalog-marker') == b'kept')
            session.close()
            sessions.remove(session)
            until(lambda: a.doctor()['vm_capacity']['active'] == 0, 8)
        cap = by_id['python-science']['capabilities']
        selected = sdk.TemplateSelector(cap['backend'], cap['artifact_manifest_sha256'])
        check('OSv-execution-control-remains-unsupported', cap['backend'] == 'firecracker-osv' and
              cap['features']['pause_resume'] is False and
              a.capabilities(template=selected)['features']['pause_resume'] is False)
        ready()
        value = a.run(sdk.JobRequest('/python3.12.so', ('-c', 'import numpy as np; print(int(np.arange(5).sum()))'),
                                     memory_mib=512, timeout_ms=15000), template=selected)
        check('OSv-actually-runs-with-global-opt-in', value.succeeded and
              value.guest_result['stdout'].strip() == '10' and value.startup_mode == args.expected_mode and
              value.artifact_manifest_sha256 == selected.artifact_manifest_sha256)
        check('normal-doctor-remains-ready', a.doctor()['ready'] is True)
        until(lambda: a.doctor()['vm_capacity']['active'] == 0, 8)
        check('catalog-physical-and-tenant-capacity-released', not list((root / 'run').glob('job-*'))
              if args.expected_mode == 'cold' else a.doctor()['vm_capacity']['active'] == 0)
        with args.package.open('rb') as f:
            candidate = hashlib.file_digest(f, 'sha256').hexdigest()
        report = dict(suite='native-pause-complete-catalog-real-kvm/v1', passed=True, cases=cases,
                      case_count=len(cases), candidate_sha256=candidate, expected_mode=args.expected_mode,
                      session_ids=owners, installed_sdk_sha256=hashlib.sha256(Path(sdk.__file__).read_bytes()).hexdigest(),
                      performance_gate_evidence=False)
        (root / 'results/native-pause-catalog.json').write_text(json.dumps(report, indent=2) + '\n')
    finally:
        for session in sessions:
            session.close()


if __name__ == '__main__':
    main()
