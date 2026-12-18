//! Actual shared Rust supervisor under an isolated validation guest PID 1.
use firecracker_linux_agent::workload;
use std::collections::BTreeMap;
use std::fs;
use std::io::{self, Read, Write};
use std::os::fd::{AsRawFd, FromRawFd};
use std::os::unix::fs::{MetadataExt, PermissionsExt};
use std::os::unix::process::CommandExt;
use std::process::Command;
use std::process::ExitStatus;
use std::time::{Duration, Instant};

fn mount(kind: &str, target: &str, data: &str) {
    let (kind, target, data) = (
        std::ffi::CString::new(kind).unwrap(),
        std::ffi::CString::new(target).unwrap(),
        std::ffi::CString::new(data).unwrap(),
    );
    if unsafe {
        libc::mount(
            kind.as_ptr(),
            target.as_ptr(),
            kind.as_ptr(),
            0,
            data.as_ptr().cast(),
        )
    } < 0
    {
        panic!("mount: {}", io::Error::last_os_error());
    }
}

fn setup() {
    for path in ["/dev", "/proc", "/run", "/tmp", "/workspace"] {
        fs::create_dir_all(path).unwrap();
    }
    mount("devtmpfs", "/dev", "");
    mount("proc", "/proc", "");
    mount("tmpfs", "/run", "mode=0755,size=16m");
    mount("tmpfs", "/tmp", "mode=1777,size=32m");
    mount("tmpfs", "/workspace", "mode=0777,size=64m");
    let helper = workload::SUPERVISOR_PATH;
    let original = fs::metadata(helper).unwrap().permissions();
    fs::set_permissions(helper, fs::Permissions::from_mode(0o644)).unwrap();
    assert!(workload::initialize().is_err());
    fs::set_permissions(helper, original).unwrap();
    let backup = format!("{helper}.validation-save");
    fs::rename(helper, &backup).unwrap();
    assert!(workload::initialize().is_err());
    std::os::unix::fs::symlink(&backup, helper).unwrap();
    assert!(workload::initialize().is_err());
    fs::remove_file(helper).unwrap();
    fs::rename(&backup, helper).unwrap();
    fs::rename(helper, &backup).unwrap();
    let invalid = fs::File::create(helper).unwrap();
    fs::set_permissions(helper, fs::Permissions::from_mode(0o755)).unwrap();
    assert!(workload::initialize().is_err());
    invalid.set_len(4 * 1024 * 1024 + 1).unwrap();
    assert!(workload::initialize().is_err());
    drop(invalid);
    fs::remove_file(helper).unwrap();
    fs::rename(&backup, helper).unwrap();
    workload::initialize().unwrap();
    for user in [0, 1000] {
        let status = Command::new(helper)
            .arg("--workload-supervisor")
            .uid(user)
            .gid(user)
            .status()
            .unwrap();
        assert_eq!(status.code(), Some(2));
    }
    println!("PASS workload-independent-helper-readiness-and-private-entry");
}

fn spec(script: &str) -> workload::Spec {
    workload::Spec {
        argv: vec!["/bin/bash".into(), "-c".into(), script.into()],
        environment: BTreeMap::from([
            ("PATH".into(), "/usr/bin:/bin".into()),
            ("HOME".into(), "/workspace".into()),
        ]),
        cwd: "/workspace".into(),
    }
}

fn nonblocking(fd: i32) {
    let flags = unsafe { libc::fcntl(fd, libc::F_GETFL) };
    assert!(flags >= 0 && unsafe { libc::fcntl(fd, libc::F_SETFL, flags | libc::O_NONBLOCK) } >= 0);
}

struct Capture {
    process: workload::Process,
    stdout: Vec<u8>,
    stderr: Vec<u8>,
    out_eof: bool,
    err_eof: bool,
    status: Option<ExitStatus>,
}

impl Capture {
    fn start(spec: workload::Spec, input: bool) -> Self {
        let process = workload::Process::spawn(spec, input).unwrap();
        nonblocking(process.stdout.as_ref().unwrap().as_raw_fd());
        nonblocking(process.stderr.as_ref().unwrap().as_raw_fd());
        Self {
            process,
            stdout: Vec::new(),
            stderr: Vec::new(),
            out_eof: false,
            err_eof: false,
            status: None,
        }
    }
    fn tick(&mut self) {
        self.status = self.process.try_wait().unwrap();
        for (reader, output, eof) in [
            (
                self.process.stdout.as_mut().map(|p| p as &mut dyn Read),
                &mut self.stdout,
                &mut self.out_eof,
            ),
            (
                self.process.stderr.as_mut().map(|p| p as &mut dyn Read),
                &mut self.stderr,
                &mut self.err_eof,
            ),
        ] {
            if *eof {
                continue;
            }
            if let Some(reader) = reader {
                for _ in 0..16 {
                    let mut bytes = [0u8; 8192];
                    match reader.read(&mut bytes) {
                        Ok(0) => {
                            *eof = true;
                            break;
                        }
                        Ok(n) => {
                            output.extend_from_slice(&bytes[..n]);
                            output.truncate(512 * 1024);
                        }
                        Err(e) if e.kind() == io::ErrorKind::WouldBlock => break,
                        Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
                        Err(e) => panic!("read capture: {e}"),
                    }
                }
            }
            assert!(output.len() <= 512 * 1024);
        }
    }
    fn done(&self) -> bool {
        self.status.is_some() && self.out_eof && self.err_eof
    }
    fn finish(&mut self) {
        let deadline = Instant::now() + Duration::from_secs(10);
        while !self.done() {
            self.tick();
            assert!(Instant::now() < deadline, "workload finish timeout");
            std::thread::sleep(Duration::from_millis(1));
        }
        assert!(self.process.clean());
        assert!(!workload::unusable());
    }
    fn text(&self) -> String {
        String::from_utf8(self.stdout.clone()).unwrap()
    }
}

fn run() {
    let mut first = Capture::start(spec("printf '%s' \"$$\""), false);
    first.finish();
    let pid = first.process.pid().unwrap();
    assert_eq!(first.text(), pid.to_string());
    let mut second = Capture::start(spec("printf '%s' \"$$\"; exit 7"), false);
    second.finish();
    assert_eq!(second.text(), second.process.pid().unwrap().to_string());
    assert_ne!(pid, second.process.pid().unwrap());
    assert_eq!(second.status.unwrap().code(), Some(7));
    println!("PASS workload-real-distinct-bash-pids-and-nonzero-exit");

    fs::create_dir("/workspace/custom").unwrap();
    fs::set_permissions("/workspace/custom", fs::Permissions::from_mode(0o777)).unwrap();
    let mut request = spec(
        "printf '%s|%s|' \"$X\" \"$PWD\"; id -u; test ! -e /proc/$$/fd/9; test ! -e /proc/$$/fd/10",
    );
    request.cwd = "/workspace/custom".into();
    request
        .environment
        .insert("X".into(), "tenant-value".into());
    let mut user = Capture::start(request, false);
    user.finish();
    assert_eq!(user.text(), "tenant-value|/workspace/custom|10000\n");
    assert!(user.status.unwrap().success());
    println!("PASS workload-uid-environment-cwd-and-private-fds");

    // A live helper must not keep the target's read end alive after fd0 closes.
    let mut closed_input = Capture::start(spec("exec 0<&-; printf closed; sleep 30"), true);
    let deadline = Instant::now() + Duration::from_secs(5);
    while closed_input.process.pid().is_none() || !closed_input.stdout.ends_with(b"closed") {
        closed_input.tick();
        assert!(closed_input.status.is_none());
        assert!(Instant::now() < deadline, "stdin-close readiness timeout");
        std::thread::sleep(Duration::from_millis(1));
    }
    assert!(closed_input.process.pid().is_some());
    let written = closed_input
        .process
        .stdin
        .as_mut()
        .unwrap()
        .write(b"unused");
    closed_input.process.stop();
    closed_input.finish();
    assert_eq!(
        written.unwrap_err().kind(),
        io::ErrorKind::BrokenPipe,
        "a supervisor retained the closed target's stdin reader"
    );
    println!("PASS workload-live-target-stdin-close-produces-epipe");

    let mut closed_output = Capture::start(
        spec("printf out; printf err >&2; exec 1>&- 2>&-; sleep 30"),
        false,
    );
    let deadline = Instant::now() + Duration::from_secs(5);
    while !closed_output.out_eof || !closed_output.err_eof {
        closed_output.tick();
        assert!(
            closed_output.status.is_none(),
            "target ended before pipe EOF"
        );
        assert!(
            Instant::now() < deadline,
            "a supervisor retained output writers"
        );
        std::thread::sleep(Duration::from_millis(1));
    }
    assert_eq!(closed_output.stdout, b"out");
    assert_eq!(closed_output.stderr, b"err");
    closed_output.process.stop();
    closed_output.finish();
    println!("PASS workload-live-target-output-close-produces-eof");

    let mut orphan = Capture::start(
        spec(
            "/bin/busybox setsid /bin/bash -c 'echo $$ > /workspace/detached; sleep 30' & while [ ! -s /workspace/detached ]; do sleep .01; done; printf main-done; exit 9",
        ),
        false,
    );
    orphan.finish();
    let detached = fs::read_to_string("/workspace/detached")
        .unwrap()
        .trim()
        .parse::<u32>()
        .unwrap();
    assert!(!std::path::Path::new(&format!("/proc/{detached}")).exists());
    assert_eq!(orphan.text(), "main-done");
    assert_eq!(orphan.status.unwrap().code(), Some(9));
    println!("PASS workload-normal-exit-reaps-setsid-descendant");

    let mut a = Capture::start(
        spec(
            "/bin/busybox setsid /bin/bash -c 'echo $$ > /workspace/a-child; sleep 30' & echo ready; while :; do sleep 1; done",
        ),
        false,
    );
    let mut b = Capture::start(
        spec("echo ready; while :; do echo tick >> /workspace/b-ticks; sleep .05; done"),
        false,
    );
    let deadline = Instant::now() + Duration::from_secs(5);
    while a.process.pid().is_none()
        || b.process.pid().is_none()
        || fs::read_to_string("/workspace/a-child")
            .ok()
            .and_then(|value| value.trim().parse::<u32>().ok())
            .is_none()
        || !std::path::Path::new("/workspace/b-ticks").exists()
    {
        a.tick();
        b.tick();
        assert!(Instant::now() < deadline);
        std::thread::sleep(Duration::from_millis(2));
    }
    let child = fs::read_to_string("/workspace/a-child")
        .unwrap()
        .trim()
        .parse::<u32>()
        .unwrap();
    let before = fs::metadata("/workspace/b-ticks").unwrap().len();
    a.process.stop();
    a.finish();
    assert!(!std::path::Path::new(&format!("/proc/{child}")).exists());
    let until = Instant::now() + Duration::from_secs(2);
    while fs::metadata("/workspace/b-ticks").unwrap().len() == before {
        b.tick();
        assert!(b.status.is_none());
        assert!(Instant::now() < until);
        std::thread::sleep(Duration::from_millis(5));
    }
    b.process.stop();
    b.finish();
    println!("PASS workload-stop-a-preserves-b-and-reaps-detached-child");

    let mut input = Capture::start(spec("cat; printf stderr >&2"), true);
    input
        .process
        .stdin
        .take()
        .unwrap()
        .write_all(b"binary\0input\n")
        .unwrap();
    input.finish();
    assert_eq!(input.stdout, b"binary\0input\n");
    assert_eq!(input.stderr, b"stderr");
    let mut flood = Capture::start(spec("head -c 200000 /dev/zero"), false);
    flood.finish();
    assert_eq!(flood.stdout.len(), 200000);
    println!("PASS workload-real-stdin-and-output-flood");

    let mut cancelled =
        Capture::start(spec("echo unexpected > /workspace/should-not-start"), false);
    cancelled.process.stop();
    cancelled.finish();
    assert!(cancelled.process.pid().is_none());
    assert!(!std::path::Path::new("/workspace/should-not-start").exists());
    let mut missing = spec("");
    missing.argv = vec!["/missing-runtime-entrypoint".into()];
    let mut missing = Capture::start(missing, false);
    missing.finish();
    assert!(missing.process.spawn_error().is_some());
    assert_eq!(missing.status.unwrap().code(), Some(127));
    println!("PASS workload-cancel-before-start-and-spawn-error");

    assert_eq!(
        fs::read_dir("/run/osv-workloads")
            .unwrap()
            .filter_map(Result::ok)
            .filter(|entry| entry.file_name().to_string_lossy().starts_with('w'))
            .count(),
        0
    );
    println!("PASS workload-zero-owned-cgroups");

    let mut interrupt = Capture::start(
        spec("trap 'echo interrupted' INT; echo ready; while :; do sleep .05; done"),
        false,
    );
    let deadline = Instant::now() + Duration::from_secs(5);
    while interrupt.process.pid().is_none()
        || !interrupt.stdout.windows(6).any(|part| part == b"ready\n")
    {
        interrupt.tick();
        assert!(Instant::now() < deadline);
        std::thread::sleep(Duration::from_millis(2));
    }
    interrupt.process.interrupt().unwrap();
    let deadline = Instant::now() + Duration::from_secs(2);
    while !interrupt
        .stdout
        .windows(12)
        .any(|part| part == b"interrupted\n")
    {
        interrupt.tick();
        assert!(interrupt.status.is_none());
        assert!(Instant::now() < deadline);
        std::thread::sleep(Duration::from_millis(2));
    }
    interrupt.process.stop();
    interrupt.finish();
    println!("PASS workload-targeted-interrupt-preserves-live-process");

    let mut output = Capture::start(spec("yes output"), false);
    let deadline = Instant::now() + Duration::from_secs(5);
    while output.stdout.len() < 65536 {
        output.tick();
        assert!(Instant::now() < deadline);
        std::thread::sleep(Duration::from_millis(1));
    }
    output.process.stop();
    output.process.stop();
    output.process.stop();
    output.finish();
    assert!(output.stdout.len() <= 512 * 1024);
    println!("PASS workload-stop-during-output-flood-is-idempotent");

    let mut broken = Capture::start(spec("echo ready; sleep 30"), false);
    let deadline = Instant::now() + Duration::from_secs(5);
    while broken.process.pid().is_none() {
        broken.tick();
        assert!(Instant::now() < deadline);
        std::thread::sleep(Duration::from_millis(1));
    }
    let helper = fs::read_dir("/proc")
        .unwrap()
        .filter_map(Result::ok)
        .find_map(|entry| {
            let pid = entry.file_name().to_string_lossy().parse::<u32>().ok()?;
            let command = fs::read(entry.path().join("cmdline")).ok()?;
            (pid > 1
                && entry.metadata().ok()?.uid() == 0
                && command.starts_with(workload::SUPERVISOR_PATH.as_bytes())
                && command.ends_with(b"\0--workload-supervisor\0"))
            .then_some(pid)
        })
        .expect("one owned root helper");
    let fd = unsafe { libc::syscall(libc::SYS_pidfd_open, helper, 0) };
    assert!(fd >= 0);
    let fd = unsafe { fs::File::from_raw_fd(fd as i32) };
    assert_eq!(
        unsafe {
            libc::syscall(
                libc::SYS_pidfd_send_signal,
                fd.as_raw_fd(),
                libc::SIGKILL,
                std::ptr::null::<libc::siginfo_t>(),
                0,
            )
        },
        0
    );
    let deadline = Instant::now() + Duration::from_secs(2);
    loop {
        if broken.process.try_wait().is_err() {
            break;
        }
        assert!(Instant::now() < deadline);
        std::thread::sleep(Duration::from_millis(1));
    }
    assert!(workload::unusable());
    drop(broken);
    assert!(workload::Process::spawn(spec("true"), false).is_err());
    println!("PASS workload-helper-failure-poisons-VM-and-denies-reuse");
}

fn main() {
    osv_runtime_allocator::initialize();
    if let Some(status) = workload::dispatch_helper() {
        std::process::exit(status);
    }
    assert_eq!(unsafe { libc::getpid() }, 1);
    setup();
    run();
    println!("RUST_WORKLOAD_SUPERVISION_PASS");
    unsafe {
        libc::sync();
        libc::reboot(libc::LINUX_REBOOT_CMD_POWER_OFF);
    }
    loop {
        std::thread::park();
    }
}
