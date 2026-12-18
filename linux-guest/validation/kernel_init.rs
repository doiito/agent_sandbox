//! Actual interpreters using the production workload helper, as guest PID 1.
use firecracker_linux_agent::workload::{self, KernelIo, Process, Spec};
use serde_json::{Value, json};
use std::collections::BTreeMap;
use std::fs;
use std::io::{self, Read, Write};
use std::os::fd::AsRawFd;
use std::time::{Duration, Instant};

fn setup() {
    for (kind, path, data) in [
        ("devtmpfs", "/dev", ""),
        ("proc", "/proc", ""),
        ("tmpfs", "/run", "mode=0755,size=16m"),
        ("tmpfs", "/tmp", "mode=1777,size=64m"),
        ("tmpfs", "/workspace", "mode=0777,size=64m"),
    ] {
        fs::create_dir_all(path).unwrap();
        let (kind, path, data) = (
            std::ffi::CString::new(kind).unwrap(),
            std::ffi::CString::new(path).unwrap(),
            std::ffi::CString::new(data).unwrap(),
        );
        assert_eq!(
            unsafe {
                libc::mount(
                    kind.as_ptr(),
                    path.as_ptr(),
                    kind.as_ptr(),
                    0,
                    data.as_ptr().cast(),
                )
            },
            0
        );
    }
    workload::initialize().unwrap();
}

fn specification(language: &str) -> Spec {
    Spec {
        argv: if language == "python" {
            vec![
                "/opt/python/bin/python3.12".into(),
                "-B".into(),
                "/validation/kernels/python.py".into(),
            ]
        } else {
            vec![
                "/opt/node/bin/node".into(),
                "/validation/kernels/node.cjs".into(),
                language.into(),
            ]
        },
        environment: BTreeMap::from([
            (
                "PATH".into(),
                "/opt/python/bin:/opt/node/bin:/usr/bin:/bin".into(),
            ),
            ("HOME".into(), "/workspace".into()),
            ("LANG".into(), "C.UTF-8".into()),
            ("PYTHONDONTWRITEBYTECODE".into(), "1".into()),
            ("OPENBLAS_NUM_THREADS".into(), "1".into()),
            ("OMP_NUM_THREADS".into(), "1".into()),
            ("UV_THREADPOOL_SIZE".into(), "1".into()),
        ]),
        cwd: "/workspace".into(),
    }
}

fn nonblocking(fd: i32) {
    let flags = unsafe { libc::fcntl(fd, libc::F_GETFL) };
    assert!(flags >= 0 && unsafe { libc::fcntl(fd, libc::F_SETFL, flags | libc::O_NONBLOCK) } >= 0);
}

struct Kernel {
    process: Process,
    io: KernelIo,
    pending: Vec<u8>,
    sent: usize,
    buffer: Vec<u8>,
    events: Vec<Value>,
    stdout: Vec<u8>,
    stderr: Vec<u8>,
    count: u64,
    ended: bool,
    framed_interrupts: bool,
}

impl Kernel {
    fn start(spec: Spec) -> Self {
        let (process, io) = Process::spawn_kernel(spec).unwrap();
        for fd in [io.input.as_raw_fd(), io.output.as_raw_fd()] {
            assert_ne!(
                unsafe { libc::fcntl(fd, libc::F_GETFL) } & libc::O_NONBLOCK,
                0
            );
        }
        nonblocking(process.stdout.as_ref().unwrap().as_raw_fd());
        nonblocking(process.stderr.as_ref().unwrap().as_raw_fd());
        Self {
            process,
            io,
            pending: Vec::new(),
            sent: 0,
            buffer: Vec::new(),
            events: Vec::new(),
            stdout: Vec::new(),
            stderr: Vec::new(),
            count: 0,
            ended: false,
            framed_interrupts: false,
        }
    }

    fn launch(language: &str) -> Self {
        let mut kernel = Self::start(specification(language));
        kernel.framed_interrupts = language != "python";
        let ready = kernel.until("ready");
        assert_eq!(ready.len(), 1, "{ready:?}");
        assert_eq!(ready[0]["language"], language);
        assert_eq!(
            ready[0]["version"],
            if language == "python" {
                "3.12.16"
            } else {
                "22.23.4"
            }
        );
        assert!(kernel.process.pid().is_some());
        kernel.check_private_descriptors();
        kernel
    }

    fn check_private_descriptors(&self) {
        let pid = self.process.pid().unwrap();
        let status = fs::read_to_string(format!("/proc/{pid}/status")).unwrap();
        assert!(
            status
                .lines()
                .any(|s| s == "Uid:\t10000\t10000\t10000\t10000")
        );
        let helper = status
            .lines()
            .find_map(|s| s.strip_prefix("PPid:\t"))
            .unwrap()
            .trim();
        let privileged = fs::read_link(format!("/proc/{helper}/fd/9")).unwrap();
        for entry in fs::read_dir(format!("/proc/{pid}/fd")).unwrap() {
            // Node creates its own event loop descriptors: compare identities,
            // not descriptor numbers that may legitimately have been reused.
            if let Ok(target) = fs::read_link(entry.unwrap().path()) {
                assert_ne!(target, privileged);
                assert!(!target.to_string_lossy().contains("/run/osv-workloads"));
            }
        }
        for (fd, direction) in [(3, libc::O_RDONLY), (4, libc::O_WRONLY)] {
            let info = fs::read_to_string(format!("/proc/{pid}/fdinfo/{fd}")).unwrap();
            let flags = info
                .lines()
                .find_map(|s| s.strip_prefix("flags:\t"))
                .unwrap();
            assert_eq!(
                u32::from_str_radix(flags.trim(), 8).unwrap() as i32 & libc::O_ACCMODE,
                direction
            );
            assert!(
                fs::read_link(format!("/proc/{pid}/fd/{fd}"))
                    .unwrap()
                    .to_string_lossy()
                    .starts_with("pipe:[")
            );
        }
    }

    fn tick(&mut self) {
        self.ended = self.process.try_wait().unwrap().is_some();
        while self.sent < self.pending.len() {
            match self.io.input.write(&self.pending[self.sent..]) {
                Ok(0) => panic!("kernel input closed"),
                Ok(n) => self.sent += n,
                Err(e) if e.kind() == io::ErrorKind::WouldBlock => break,
                Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
                Err(e) => panic!("kernel input: {e}"),
            }
        }
        for (reader, target) in [
            (&mut self.io.output as &mut dyn Read, &mut self.buffer),
            (
                self.process.stdout.as_mut().unwrap() as &mut dyn Read,
                &mut self.stdout,
            ),
            (
                self.process.stderr.as_mut().unwrap() as &mut dyn Read,
                &mut self.stderr,
            ),
        ] {
            for _ in 0..16 {
                let mut bytes = [0u8; 8192];
                match reader.read(&mut bytes) {
                    Ok(0) => break,
                    Ok(n) => target.extend_from_slice(&bytes[..n]),
                    Err(e) if e.kind() == io::ErrorKind::WouldBlock => break,
                    Err(e) if e.kind() == io::ErrorKind::Interrupted => continue,
                    Err(e) => panic!("kernel output: {e}"),
                }
                assert!(target.len() <= 256 * 1024);
            }
        }
        while self.buffer.len() >= 4 {
            let size = u32::from_be_bytes(self.buffer[..4].try_into().unwrap()) as usize;
            assert!(size > 0 && size <= 96 * 1024);
            if self.buffer.len() < size + 4 {
                break;
            }
            self.events
                .push(serde_json::from_slice(&self.buffer[4..4 + size]).unwrap());
            self.buffer.drain(..4 + size);
            assert!(self.events.len() <= 32);
        }
        assert!(self.buffer.len() <= 96 * 1024 + 4);
    }

    fn until(&mut self, kind: &str) -> Vec<Value> {
        let deadline = Instant::now() + Duration::from_secs(90);
        loop {
            self.tick();
            if self.events.iter().any(|event| event["type"] == kind) {
                break;
            }
            assert!(
                !self.ended && Instant::now() < deadline,
                "kernel missing {kind}: events={:?} stderr={}",
                self.events,
                String::from_utf8_lossy(&self.stderr)
            );
            std::thread::sleep(Duration::from_millis(1));
        }
        for _ in 0..4 {
            self.tick();
        }
        std::mem::take(&mut self.events)
    }

    fn begin(&mut self, code: &str, env: Value) {
        assert_eq!(self.sent, self.pending.len());
        assert!(self.events.is_empty());
        self.stdout.clear();
        self.stderr.clear();
        let data = serde_json::to_vec(&json!({"code": code, "env": env})).unwrap();
        self.pending = (data.len() as u32).to_be_bytes().to_vec();
        self.pending.extend_from_slice(&data);
        self.sent = 0;
    }

    fn finish_cell(&mut self) -> Vec<Value> {
        let events = self.until("done");
        self.count += 1;
        assert_eq!(events.iter().filter(|e| e["type"] == "done").count(), 1);
        assert_eq!(events.last().unwrap()["execution_count"], self.count);
        events
    }

    fn execute(&mut self, code: &str) -> Vec<Value> {
        self.begin(code, json!({}));
        self.finish_cell()
    }

    fn interrupt(&mut self, code: &str) {
        println!(
            "KERNEL_INTERRUPT_BEGIN {}",
            if code.contains("while") {
                "cpu"
            } else {
                "await"
            }
        );
        self.begin(code, json!({}));
        let deadline = Instant::now() + Duration::from_secs(30);
        while !String::from_utf8_lossy(&self.stdout).contains("INTERRUPT_READY\n") {
            self.tick();
            assert!(!self.ended && Instant::now() < deadline);
            std::thread::sleep(Duration::from_millis(1));
        }
        if !code.contains("while") {
            // Prove cancellation wakes a real suspended selector, rather than
            // winning a race before the interpreter has reached await.
            let deadline = Instant::now() + Duration::from_secs(5);
            loop {
                let wait =
                    fs::read_to_string(format!("/proc/{}/wchan", self.process.pid().unwrap()))
                        .unwrap();
                if wait.contains("epoll") || wait.contains("ep_poll") {
                    break;
                }
                self.tick();
                assert!(
                    !self.ended && Instant::now() < deadline,
                    "await wchan: {wait}"
                );
                std::thread::sleep(Duration::from_millis(1));
            }
        }
        if self.framed_interrupts {
            assert_eq!(self.sent, self.pending.len());
            let data = serde_json::to_vec(&json!({"interrupt": self.count + 1})).unwrap();
            self.pending = (data.len() as u32).to_be_bytes().to_vec();
            self.pending.extend_from_slice(&data);
            self.sent = 0;
            let signal_deadline = Instant::now() + Duration::from_millis(100);
            let deadline = Instant::now() + Duration::from_secs(5);
            loop {
                self.tick();
                if self.events.iter().any(|event| {
                    event["execution_count"] == self.count + 1
                        && (event["type"] == "interrupt_ack" || event["type"] == "done")
                }) {
                    break;
                }
                let state = self
                    .events
                    .iter()
                    .rev()
                    .find(|event| {
                        event["type"] == "execution_state"
                            && event["execution_count"] == self.count + 1
                    })
                    .map(|event| &event["state"]);
                if state.is_some_and(|state| state == "evaluating")
                    && Instant::now() >= signal_deadline
                {
                    self.process.interrupt().unwrap();
                    break;
                }
                assert!(
                    !self.ended && Instant::now() < deadline,
                    "interrupt frame not acknowledged"
                );
                std::thread::sleep(Duration::from_millis(1));
            }
        } else {
            self.process.interrupt().unwrap();
        }
        println!(
            "KERNEL_INTERRUPT_QUEUED pid={}",
            self.process.pid().unwrap()
        );
        let events = self.finish_cell();
        println!("KERNEL_INTERRUPT_DONE");
        assert!(events.iter().any(|e| e["type"] == "error"), "{events:?}");
        if self.framed_interrupts && !code.contains("while") {
            assert!(
                events.iter().any(|event| event["type"] == "interrupt_ack"
                    && event["execution_count"] == self.count)
            );
        }
    }

    fn stop(&mut self) {
        self.process.stop();
        let deadline = Instant::now() + Duration::from_secs(5);
        while !self.ended {
            self.tick();
            assert!(Instant::now() < deadline);
            std::thread::sleep(Duration::from_millis(1));
        }
        assert!(self.process.clean() && !workload::unusable());
    }
}

fn result(events: &[Value]) -> &str {
    assert!(!events.iter().any(|e| e["type"] == "error"), "{events:?}");
    events
        .iter()
        .find(|e| e["type"] == "result" && e["is_main_result"] == true)
        .unwrap()["data"]["text/plain"]
        .as_str()
        .unwrap()
}

fn python() {
    let mut a = Kernel::launch("python");
    let mut b = Kernel::launch("python");
    a.execute("answer = 40\ndef add(value):\n    return answer + value");
    assert_eq!(result(&a.execute("add(2)")), "42");
    assert!(b.execute("answer").iter().any(|e| e["name"] == "NameError"));
    println!("PASS supervised-kernel-python-state-and-two-context-isolation");
    assert_eq!(result(&a.execute("import os,sys,subprocess\nprint('stdout',flush=True)\nprint('stderr',file=sys.stderr)\nsubprocess.run([sys.executable,'-c','print(123)'],check=True)\nanswer + 3")), "43");
    assert_eq!(a.stdout, b"stdout\n123\n");
    assert_eq!(a.stderr, b"stderr\n");
    let rich = a.execute("display({'text/html':'<b>offline</b>','application/json':{'value':42}},raw=True)\nimport pandas as pd\npd.DataFrame({'value':[42]})");
    let outputs: Vec<_> = rich.iter().filter(|e| e["type"] == "result").collect();
    assert_eq!(outputs.len(), 2);
    assert_eq!(outputs[0]["data"]["application/json"]["value"], 42);
    assert!(
        outputs[1]["data"]["text/html"]
            .as_str()
            .unwrap()
            .contains("<table")
    );
    println!("PASS supervised-kernel-python-stdio-subprocess-pandas-rich-results");
    a.begin("os.environ['CELL_ONLY']", json!({"CELL_ONLY":"temporary"}));
    assert_eq!(result(&a.finish_cell()), "'temporary'");
    assert_eq!(
        result(&a.execute("os.environ.get('CELL_ONLY','absent')")),
        "'absent'"
    );
    assert_eq!(
        result(&a.execute("import asyncio\nawait asyncio.sleep(0)\nanswer + 4")),
        "44"
    );
    for (code, name) in [
        ("1/0", "ZeroDivisionError"),
        ("def invalid(", "SyntaxError"),
        ("raise SystemExit(5)", "SystemExit"),
    ] {
        assert!(a.execute(code).iter().any(|e| e["name"] == name));
    }
    assert!(
        a.execute("display({'text/plain':'x'*40000},raw=True)")
            .iter()
            .any(|e| e["type"] == "error")
    );
    println!("PASS supervised-kernel-python-async-env-errors-and-result-budget");
    a.interrupt("print('INTERRUPT_READY',flush=True)\nwhile True:\n    pass");
    assert_eq!(result(&a.execute("answer + 5")), "45");
    a.interrupt("print('INTERRUPT_READY',flush=True)\nawait asyncio.sleep(600)");
    assert_eq!(result(&a.execute("answer + 6")), "46");
    assert_eq!(result(&b.execute("21*2")), "42");
    println!("PASS supervised-kernel-python-pidfd-cpu-await-interrupt-and-reuse");
    let child = a.execute("import time\nchild = subprocess.Popen([sys.executable,'-c',\"import os,time; os.setsid(); open('/workspace/detached-ready','w').write(str(os.getpid())); time.sleep(600)\"])\nwhile not os.path.exists('/workspace/detached-ready') or open('/workspace/detached-ready').read() != str(child.pid):\n    time.sleep(.001)\nchild.pid");
    let pid = result(&child).parse::<u32>().unwrap();
    assert_eq!(
        fs::read_to_string("/workspace/detached-ready").unwrap(),
        pid.to_string()
    );
    a.stop();
    assert!(!std::path::Path::new(&format!("/proc/{pid}")).exists());
    assert_eq!(result(&b.execute("6*7")), "42");
    b.stop();
    let mut restarted = Kernel::launch("python");
    assert!(
        restarted
            .execute("answer")
            .iter()
            .any(|e| e["name"] == "NameError")
    );
    restarted.stop();
    println!("PASS supervised-kernel-python-stop-reaps-descendant-preserves-other-and-restart");
}

fn node(language: &str) {
    let mut a = Kernel::launch(language);
    let mut b = Kernel::launch(language);
    a.execute(if language == "typescript" {
        "let answer: number = 40;"
    } else {
        "let answer = 40;"
    });
    assert_eq!(result(&a.execute("answer + 2")), "42");
    assert!(
        b.execute("answer")
            .iter()
            .any(|e| e["name"] == "ReferenceError")
    );
    assert_eq!(
        result(&a.execute("await Promise.resolve(answer + 3)")),
        "43"
    );
    println!("PASS supervised-kernel-{language}-state-isolation-and-await");
    assert_eq!(
        result(&a.execute("console.log('stdout'); console.error('stderr'); answer + 4")),
        "44"
    );
    assert_eq!(a.stdout, b"stdout\n");
    assert_eq!(a.stderr, b"stderr\n");
    let rich = a.execute(
        "display({'text/html':'<b>offline</b>','application/json':{value:42}}); answer + 5",
    );
    assert_eq!(rich.iter().filter(|e| e["type"] == "result").count(), 2);
    a.begin("process.env.CELL_ONLY", json!({"CELL_ONLY":"temporary"}));
    assert_eq!(result(&a.finish_cell()), "'temporary'");
    assert_eq!(
        result(&a.execute("process.env.CELL_ONLY === undefined")),
        "true"
    );
    println!("PASS supervised-kernel-{language}-stdio-rich-and-env");
    // With UV_THREADPOOL_SIZE=1 this deadlocks if idle request reads occupy fs workers.
    assert_eq!(result(&a.execute("await require('node:fs/promises').writeFile('/workspace/io-test','offline'); await require('node:fs/promises').readFile('/workspace/io-test','utf8')")), "'offline'");
    println!("PASS supervised-kernel-{language}-single-thread-pool-real-async-files");
    for (code, name) in [
        ("throw new Error('actual error')", "Error"),
        ("await Promise.reject(new Error('await failure'))", "Error"),
        ("let broken = ;", "SyntaxError"),
    ] {
        assert!(a.execute(code).iter().any(|e| e["name"] == name));
    }
    for _ in 0..3 {
        a.interrupt("console.log('INTERRUPT_READY'); while (true) {}");
        assert_eq!(result(&a.execute("answer + 6")), "46");
        a.interrupt("await new Promise(resolve => setTimeout(resolve,10)); console.log('INTERRUPT_READY'); await new Promise(() => {})");
        assert_eq!(result(&a.execute("answer + 7")), "47");
    }
    println!("PASS supervised-kernel-{language}-errors-repeated-cpu-await-interrupt-reuse");
    a.stop();
    assert_eq!(result(&b.execute("21*2")), "42");
    b.stop();
    let mut restarted = Kernel::launch(language);
    assert!(
        restarted
            .execute("answer")
            .iter()
            .any(|e| e["name"] == "ReferenceError")
    );
    restarted.stop();
    println!("PASS supervised-kernel-{language}-stop-preserves-other-and-restart");
}

fn run() {
    let mut missing = specification("python");
    missing.argv = vec!["/missing-kernel-entrypoint".into()];
    let mut missing = Kernel::start(missing);
    let deadline = Instant::now() + Duration::from_secs(5);
    while !missing.ended {
        missing.tick();
        assert!(Instant::now() < deadline);
        std::thread::sleep(Duration::from_millis(1));
    }
    assert!(missing.process.spawn_error().is_some());
    assert!(missing.process.clean() && !workload::unusable());
    println!("PASS supervised-kernel-missing-exec-preserves-private-error-pipe-and-cleanup");
    python();
    node("javascript");
    node("typescript");
    assert_eq!(
        fs::read_dir("/run/osv-workloads")
            .unwrap()
            .filter_map(Result::ok)
            .filter(|e| e.file_name().to_string_lossy().starts_with('w'))
            .count(),
        0
    );
    assert!(!workload::unusable());
    println!("PASS supervised-kernel-zero-owned-cgroups");
    println!("RUST_SUPERVISED_KERNEL_PASS");
}

fn main() {
    assert_eq!(unsafe { libc::getpid() }, 1);
    std::panic::set_hook(Box::new(|info| {
        eprintln!("SUPERVISED_KERNEL_FAIL: {info}");
        unsafe {
            libc::reboot(libc::RB_POWER_OFF);
        }
    }));
    setup();
    run();
    unsafe {
        libc::reboot(libc::RB_POWER_OFF);
    }
}
