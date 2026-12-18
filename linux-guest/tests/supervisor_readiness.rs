//! Isolated PID1 checks of the production readiness function, never host mounts.
#![allow(dead_code)]

#[path = "../src/workload.rs"]
mod workload;

use std::fs;
use std::os::unix::fs::PermissionsExt;
use std::process::Command;

#[test]
#[ignore = "requires isolated QEMU PID1 and the actual packaged supervisor"]
fn actual_supervisor_readiness() {
    assert_eq!(unsafe { libc::getpid() }, 1, "never modify a host helper");
    assert_eq!(unsafe { libc::geteuid() }, 0);
    assert_eq!(std::env::var("OSV_SUPERVISOR_READINESS_QEMU").as_deref(), Ok("1"));
    let path = workload::SUPERVISOR_PATH;
    let saved = "/sbin/supervisor-readiness.saved";
    let original = fs::read(path).unwrap();
    assert!(original.starts_with(b"\x7fELF") && !original.is_empty());
    fs::rename(path, saved).unwrap();
    assert!(workload::initialize().is_err(), "missing helper accepted");
    fs::write(path, []).unwrap();
    fs::set_permissions(path, fs::Permissions::from_mode(0o755)).unwrap();
    assert!(workload::initialize().is_err(), "empty helper accepted");
    fs::remove_file(path).unwrap();
    let oversized = fs::File::create(path).unwrap();
    oversized.set_len(4 * 1024 * 1024 + 1).unwrap();
    fs::set_permissions(path, fs::Permissions::from_mode(0o755)).unwrap();
    assert!(workload::initialize().is_err(), "unbounded helper accepted");
    fs::remove_file(path).unwrap();
    std::os::unix::fs::symlink(saved, path).unwrap();
    assert!(workload::initialize().is_err(), "linked helper accepted");
    fs::remove_file(path).unwrap();
    fs::rename(saved, path).unwrap();
    for mode in [0o644, 0o777, 0o4755, 0o2755] {
        fs::set_permissions(path, fs::Permissions::from_mode(mode)).unwrap();
        assert!(workload::initialize().is_err(), "unsafe mode accepted: {mode:o}");
    }
    fs::set_permissions(path, fs::Permissions::from_mode(0o755)).unwrap();
    assert_eq!(unsafe { libc::chown(c"/sbin/osv-workload-supervisor".as_ptr(), 65534, 65534) }, 0);
    assert!(workload::initialize().is_err(), "nonroot helper accepted");
    assert_eq!(unsafe { libc::chown(c"/sbin/osv-workload-supervisor".as_ptr(), 0, 0) }, 0);
    assert_eq!(fs::read(path).unwrap(), original);
    workload::initialize().expect("actual supervisor must pass real cgroup/read readiness");
    assert!(fs::read_dir("/run/osv-workloads").unwrap().all(|e| !e.unwrap().file_name().to_string_lossy().starts_with('w')));
    for args in [vec![], vec!["--unknown"], vec!["--workload-supervisor"], vec!["--workload-supervisor", "extra"]] {
        let output = Command::new(path).args(args).output().unwrap();
        assert_eq!(output.status.code(), Some(2));
        assert!(output.stdout.is_empty() && output.stderr.is_empty());
    }
    assert_eq!(fs::read(path).unwrap(), original);
    println!("ARM_SUPERVISOR_READINESS_PASS");
    unsafe {
        libc::sync();
        libc::reboot(libc::LINUX_REBOOT_CMD_POWER_OFF);
    }
    loop {
        std::thread::park();
    }
}
