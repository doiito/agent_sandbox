//! Exercise the actual permanent worker and production helper as guest PID1.
use base64::{Engine as _, engine::general_purpose::STANDARD};
use firecracker_linux_agent::{code_context::*, workload};
use std::collections::BTreeMap;
use std::fs;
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
    fs::create_dir("/workspace/custom").unwrap();
}
fn ctx(response: Response) -> Context {
    if let Response::Context(c) = response {
        c
    } else {
        panic!("context response expected: {response:?}")
    }
}
fn info(client: &Client, id: &str) -> Context {
    ctx(client
        .request(Request::Info {
            context_id: id.into(),
        })
        .unwrap())
}
fn ready(client: &Client, id: &str, generation: u64) -> Context {
    let deadline = Instant::now() + Duration::from_secs(40);
    loop {
        let context = info(client, id);
        assert_ne!(context.state, State::Failed, "{context:?}");
        if context.generation == generation && context.state == State::Idle {
            return context;
        }
        assert!(Instant::now() < deadline, "context not ready: {context:?}");
        std::thread::sleep(Duration::from_millis(2));
    }
}
fn page(client: &Client, id: &str, after: u64) -> ExecutionPage {
    if let Response::Execution(page) = client
        .request(Request::Execution {
            execution_id: id.into(),
            after,
        })
        .unwrap()
    {
        page
    } else {
        panic!("execution page expected")
    }
}
fn submit(client: &Client, context: &Context, id: u64, code: &str, timeout_ms: u64) -> String {
    let id = format!("{id:024x}");
    let code = code.replace("'RUNNING'", &format!("'RUNNING-{id}'"));
    let reply = client
        .request(Request::Execute {
            context_id: context.id.clone(),
            generation: context.generation,
            execution_id: id.clone(),
            code,
            environment: BTreeMap::new(),
            timeout_ms,
        })
        .unwrap();
    assert!(matches!(reply, Response::Accepted));
    id
}
fn finished(client: &Client, id: &str) -> ExecutionPage {
    let deadline = Instant::now() + Duration::from_secs(200);
    let mut all = Vec::new();
    let mut after = 0;
    loop {
        let mut next = page(client, id, after);
        assert!(!next.events_evicted);
        for event in &next.events {
            assert_eq!(event.sequence, after + 1);
            after = event.sequence;
        }
        all.append(&mut next.events);
        if next.status != ExecutionStatus::Running && after == next.last_sequence {
            assert_eq!(
                all.iter()
                    .filter(|e| matches!(e.event, Event::Finished { .. }))
                    .count(),
                1
            );
            assert!(matches!(all.first().unwrap().event, Event::Started));
            assert!(matches!(all.last().unwrap().event, Event::Finished { .. }));
            next.events = all;
            return next;
        }
        assert!(Instant::now() < deadline, "execution did not finish: {id}");
        std::thread::sleep(Duration::from_millis(2));
    }
}
fn execute(client: &Client, context: &Context, id: u64, code: &str) -> ExecutionPage {
    finished(client, &submit(client, context, id, code, 60_000))
}
fn result(page: &ExecutionPage) -> &str {
    assert_eq!(page.status, ExecutionStatus::Completed, "{page:?}");
    assert!(
        !page
            .events
            .iter()
            .any(|e| matches!(e.event, Event::Error { .. })),
        "{page:?}"
    );
    page.events
        .iter()
        .find_map(|e| match &e.event {
            Event::Result {
                data,
                is_main_result: true,
            } => data["text/plain"].as_str(),
            _ => None,
        })
        .unwrap()
}
fn stdout(page: &ExecutionPage) -> Vec<u8> {
    page.events
        .iter()
        .flat_map(|e| match &e.event {
            Event::Stdout { data } => STANDARD.decode(data).unwrap(),
            _ => Vec::new(),
        })
        .collect()
}
fn entered(client: &Client, id: &str) {
    let deadline = Instant::now() + Duration::from_secs(20);
    loop {
        let p = page(client, id, 0);
        if String::from_utf8_lossy(&stdout(&p)).contains(&format!("RUNNING-{id}\n")) {
            return;
        }
        assert_eq!(p.status, ExecutionStatus::Running, "{p:?}");
        assert!(Instant::now() < deadline, "execution not entered");
        std::thread::sleep(Duration::from_millis(2));
    }
}
fn cancel(client: &Client, context: &Context, id: &str) {
    client
        .request(Request::Cancel {
            context_id: context.id.clone(),
            generation: context.generation,
            execution_id: id.into(),
        })
        .unwrap();
}
fn restart(client: &Client, context: &Context) -> Context {
    client
        .request(Request::Restart {
            context_id: context.id.clone(),
            generation: context.generation,
        })
        .unwrap();
    ready(client, &context.id, context.generation + 1)
}
fn failed(client: &Client, id: &str) -> Context {
    failed_for(client, id, Duration::from_secs(10))
}
fn failed_for(client: &Client, id: &str, timeout: Duration) -> Context {
    let deadline = Instant::now() + timeout;
    loop {
        let context = info(client, id);
        if context.state == State::Failed {
            return context;
        }
        assert!(Instant::now() < deadline, "{context:?}");
        std::thread::sleep(Duration::from_millis(2));
    }
}
fn zero_groups() {
    assert_eq!(
        fs::read_dir("/run/osv-workloads")
            .unwrap()
            .filter_map(std::result::Result::ok)
            .filter(|e| e.file_name().to_string_lossy().starts_with('w'))
            .count(),
        0
    );
    assert!(!workload::unusable());
}

fn wait_file(path: &str) {
    let deadline = Instant::now() + Duration::from_secs(10);
    while fs::read_to_string(path).ok().as_deref() != Some("done") {
        assert!(
            Instant::now() < deadline,
            "background task did not write {path}"
        );
        std::thread::sleep(Duration::from_millis(2));
    }
}
fn wait_discarded(client: &Client, context: &Context, events: usize) {
    let deadline = Instant::now() + Duration::from_secs(10);
    loop {
        let state = info(client, &context.id);
        assert_ne!(state.state, State::Failed, "{state:?}");
        if state.discarded_late_events == events {
            assert!(state.discarded_late_bytes > 0);
            return;
        }
        assert!(
            Instant::now() < deadline,
            "late output was not accounted: {state:?}"
        );
        std::thread::sleep(Duration::from_millis(2));
    }
}
fn background(language: Language, gate: &str, marker: &str, output: &str) -> String {
    if language == Language::Python {
        let output = output.replace('\n', "\n    ");
        format!(
            "import asyncio,os\nasync def later():\n    while not os.path.exists('{gate}'):\n        await asyncio.sleep(.01)\n    {output}\n    with open('{marker}','w') as marker:\n        marker.write('done')\nbackground=asyncio.create_task(later())\nNone"
        )
    } else {
        format!(
            "var fs=require('node:fs'); var background=(async()=>{{while(!fs.existsSync('{gate}')) await new Promise(r=>setTimeout(r,10)); {output}; fs.writeFileSync('{marker}','done');}})(); undefined"
        )
    }
}
fn rich_alias(client: &Client, context: &Context, id: u64) {
    let python = context.language == Language::Python;
    execute(
        client,
        context,
        id,
        if python {
            "saved_display=display"
        } else {
            "var savedDisplay=display;"
        },
    );
    let result = execute(
        client,
        context,
        id + 1,
        if python {
            "saved_display({'text/plain':'current-alias'},raw=True)"
        } else {
            "savedDisplay({'text/plain':'current-alias'});"
        },
    );
    assert_eq!(result.status, ExecutionStatus::Completed, "{result:?}");
    assert_eq!(result.events.iter().filter(|event| matches!(&event.event, Event::Result { data, is_main_result: false } if data["text/plain"]=="current-alias")).count(), 1);
    assert_eq!(info(client, &context.id).state, State::Idle);
}
fn async_semantics(client: &Client, context: &Context, base: u64) -> Context {
    let language = context.language;
    let python = language == Language::Python;
    rich_alias(client, context, base);
    if python {
        execute(
            client,
            context,
            base + 14,
            "import contextvars\nuser_value=contextvars.ContextVar('user-value')\nuser_value.set(42)\nNone",
        );
        assert_eq!(
            result(&execute(client, context, base + 15, "user_value.get()")),
            "42"
        );
    }
    let output = if python {
        "display({'text/plain':'old-background'},raw=True)"
    } else {
        "display({'text/plain':'old-background'})"
    };
    let gate = format!("/workspace/idle-gate-{base}");
    let marker = format!("/workspace/idle-marker-{base}");
    let old = execute(
        client,
        context,
        base + 2,
        &background(language, &gate, &marker, output),
    );
    assert_eq!(old.status, ExecutionStatus::Completed, "{old:?}");
    fs::write(&gate, "go").unwrap();
    // No further cell is submitted until the background task has really run.
    wait_file(&marker);
    wait_discarded(client, context, 1);
    assert!(page(client, &old.id, old.last_sequence).events.is_empty());
    println!(
        "PASS code-worker-{}-idle-background-and-current-display-alias",
        language.name()
    );

    let gate = format!("/workspace/interleave-gate-{base}");
    let marker = format!("/workspace/interleave-marker-{base}");
    execute(
        client,
        context,
        base + 3,
        &background(language, &gate, &marker, output),
    );
    let code = if python {
        "print('RUNNING')\nimport sys\nsys.stdout.write('partial')\nawait asyncio.sleep(30)"
    } else {
        "console.log('RUNNING'); await new Promise(r=>setTimeout(r,30000));"
    };
    let busy = submit(client, context, base + 4, code, 0);
    entered(client, &busy);
    if python {
        let deadline = Instant::now() + Duration::from_secs(10);
        while !stdout(&page(client, &busy, 0)).ends_with(b"partial") {
            assert!(
                Instant::now() < deadline,
                "unflushed partial output missing"
            );
            std::thread::sleep(Duration::from_millis(2));
        }
    }
    fs::write(&gate, "go").unwrap();
    wait_file(&marker);
    wait_discarded(client, context, 2);
    assert!(
        !page(client, &busy, 0)
            .events
            .iter()
            .any(|event| matches!(event.event, Event::Result { .. }))
    );
    cancel(client, context, &busy);
    assert_eq!(finished(client, &busy).status, ExecutionStatus::Cancelled);
    assert_eq!(info(client, &context.id).state, State::Idle);
    println!(
        "PASS code-worker-{}-interleaved-old-rich-output-isolated-and-live-stdio",
        language.name()
    );

    for (offset, cpu) in [(5, false), (7, true)] {
        let gate = format!("/workspace/cancel-gate-{base}-{offset}");
        let marker = format!("/workspace/cancel-marker-{base}-{offset}");
        execute(
            client,
            context,
            base + offset,
            &background(
                language,
                &gate,
                &marker,
                if python { "pass" } else { "void 0" },
            ),
        );
        let code = match (python, cpu) {
            (true, false) => "print('RUNNING')\nawait asyncio.sleep(30)",
            (true, true) => "print('RUNNING')\nwhile True:\n    pass",
            (false, false) => "console.log('RUNNING'); await new Promise(r=>setTimeout(r,30000));",
            (false, true) => "console.log('RUNNING'); while(true){}",
        };
        let busy = submit(client, context, base + offset + 1, code, 0);
        entered(client, &busy);
        cancel(client, context, &busy);
        assert_eq!(finished(client, &busy).status, ExecutionStatus::Cancelled);
        assert_eq!(info(client, &context.id).state, State::Idle);
        fs::write(&gate, "go").unwrap();
        wait_file(&marker);
    }
    println!(
        "PASS code-worker-{}-cpu-and-await-cancel-preserve-unrelated-background-task",
        language.name()
    );

    let gate = format!("/workspace/restart-gate-{base}");
    let marker = format!("/workspace/restart-marker-{base}");
    execute(
        client,
        context,
        base + 9,
        &background(
            language,
            &gate,
            &marker,
            if python { "pass" } else { "void 0" },
        ),
    );
    let mut context = restart(client, context);
    fs::write(&gate, "go").unwrap();
    execute(
        client,
        &context,
        base + 10,
        if python {
            "import asyncio\nawait asyncio.sleep(.1)"
        } else {
            "await new Promise(r=>setTimeout(r,100));"
        },
    );
    assert!(
        !std::path::Path::new(&marker).exists(),
        "restart left old tasks alive"
    );
    assert_eq!(info(client, &context.id).discarded_late_events, 0);
    println!(
        "PASS code-worker-{}-restart-stops-old-tasks-and-resets-output-accounting",
        language.name()
    );

    for (offset, repetitions, bytes) in [(11, 257, 1), (12, 3, 24_000)] {
        context = restart(client, &context);
        let gate = format!("/workspace/late-limit-gate-{base}-{offset}");
        let marker = format!("/workspace/late-limit-marker-{base}-{offset}");
        let output = if python {
            let mut output = format!(
                "packet=__import__('json').dumps({{'type':'result','data':{{'text/plain':'x'*{bytes}}},'is_main_result':False,'execution_count':1}}).encode(); packet=__import__('struct').pack('!I',len(packet))+packet\nfor index in range({repetitions}):\n"
            );
            if repetitions > 3 {
                output.push_str(&format!("    while not os.path.exists('{gate}-'+str(index)):\n        await asyncio.sleep(.001)\n"));
            }
            output.push_str("    os.write(4,packet)");
            output
        } else {
            let wait = if repetitions > 3 {
                format!("while(!fs.existsSync('{gate}-'+i)) await new Promise(r=>setTimeout(r,1));")
            } else {
                String::new()
            };
            format!(
                "const data=Buffer.from(JSON.stringify({{type:'result',data:{{'text/plain':'x'.repeat({bytes})}},is_main_result:false,execution_count:1}})); const header=Buffer.alloc(4);header.writeUInt32BE(data.length);const packet=Buffer.concat([header,data]);for(let i=0;i<{repetitions};i++){{{wait} fs.writeSync(4,packet);}}"
            )
        };
        assert_eq!(
            execute(
                client,
                &context,
                base + offset,
                &background(language, &gate, &marker, &output)
            )
            .status,
            ExecutionStatus::Completed
        );
        fs::write(&gate, "go").unwrap();
        if repetitions > 3 {
            // Acknowledgement separates the lifetime event budget from the
            // independent 32-frame per-IO-turn flood guard.
            for index in 0..repetitions {
                fs::write(format!("{gate}-{index}"), "go").unwrap();
                if index + 1 < repetitions {
                    wait_discarded(client, &context, index + 1);
                }
            }
        }
        let failed = failed(client, &context.id);
        assert_eq!(
            failed.failure.as_deref(),
            Some("late_output_limit"),
            "{failed:?}"
        );
    }
    context = restart(client, &context);
    assert_eq!(result(&execute(client, &context, base + 13, "6*7")), "42");
    println!(
        "PASS code-worker-{}-late-event-and-byte-limits-clean-restart",
        language.name()
    );
    if !python {
        let gate = format!("/workspace/background-error-gate-{base}");
        let code = format!(
            "var errorTimer=setInterval(()=>{{if(require('node:fs').existsSync('{gate}')){{clearInterval(errorTimer);throw new Error('old-background-error')}}}},10); undefined"
        );
        execute(client, &context, base + 16, &code);
        let current = submit(
            client,
            &context,
            base + 17,
            "console.log('RUNNING');await new Promise(r=>setTimeout(r,30000));42",
            0,
        );
        entered(client, &current);
        fs::write(&gate, "go").unwrap();
        let terminal = finished(client, &current);
        assert_eq!(terminal.status, ExecutionStatus::Failed, "{terminal:?}");
        assert!(!terminal.events.iter().any(|e| matches!(&e.event, Event::Error {value, ..} if value.contains("old-background-error"))));
        assert_eq!(
            failed(client, &context.id).failure.as_deref(),
            Some("kernel_exited")
        );
        context = restart(client, &context);
        assert_eq!(result(&execute(client, &context, base + 18, "6*7")), "42");
        println!(
            "PASS code-worker-{}-old-background-exception-fails-context-without-current-cell-user-error",
            language.name()
        );
    }
    context
}

fn rejected_ready_protocols() {
    for missing in [false, true] {
        let directory = format!("/validation/rejected-ready-{missing}");
        fs::create_dir(&directory).unwrap();
        for name in ["python.py", "node.cjs"] {
            let source = fs::read_to_string(format!("/validation/kernels/{name}")).unwrap();
            let source = if missing {
                source
                    .replace("'protocol': 'osv-code-kernel/v2',", "")
                    .replace("protocol: 'osv-code-kernel/v2',", "")
            } else {
                source.replace("osv-code-kernel/v2", "osv-code-kernel/v1")
            };
            fs::write(format!("{directory}/{name}"), source).unwrap();
        }
        let manager = Manager::start(Options {
            kernel_directory: directory.into(),
            hard_deadline: Instant::now() + Duration::from_secs(90),
        })
        .unwrap();
        let client = manager.client();
        for language in [Language::Python, Language::Javascript, Language::Typescript] {
            let context = ctx(client.request(Request::Default { language }).unwrap());
            assert_eq!(
                failed_for(&client, &context.id, Duration::from_secs(45))
                    .failure
                    .as_deref(),
                Some("kernel_protocol")
            );
        }
        manager.shutdown();
        zero_groups();
    }
    println!("PASS code-worker-three-languages-legacy-and-missing-ready-protocol-cleanly-rejected");
}

fn run() {
    let manager = Manager::start(Options {
        kernel_directory: "/validation/kernels".into(),
        hard_deadline: Instant::now() + Duration::from_secs(900),
    })
    .unwrap();
    let client = manager.client();
    let python = ctx(client
        .request(Request::Default {
            language: Language::Python,
        })
        .unwrap());
    let python = ready(&client, &python.id, 1);
    assert_eq!(
        ctx(client
            .request(Request::Default {
                language: Language::Python
            })
            .unwrap())
        .id,
        python.id
    );
    execute(
        &client,
        &python,
        1,
        "answer=40\ndef add(value):\n    return answer+value",
    );
    assert_eq!(result(&execute(&client, &python, 2, "add(2)")), "42");
    println!("PASS code-worker-default-persistent-python-and-ready");
    let custom = ctx(client
        .request(Request::Create {
            context_id: format!("{:024x}", 9_001),
            language: Language::Python,
            cwd: "/workspace/custom".into(),
        })
        .unwrap());
    let mut custom = ready(&client, &custom.id, 1);
    assert!(
        execute(&client, &custom, 3, "answer")
            .events
            .iter()
            .any(|e| matches!(&e.event,Event::Error{name,..} if name=="NameError"))
    );
    let code = "import os\n(os.getcwd(),os.environ.get('CELL_ONLY'))";
    client
        .request(Request::Execute {
            context_id: custom.id.clone(),
            generation: 1,
            execution_id: format!("{:024x}", 4),
            code: code.into(),
            environment: BTreeMap::from([("CELL_ONLY".into(), "temporary".into())]),
            timeout_ms: 10_000,
        })
        .unwrap();
    assert_eq!(
        result(&finished(&client, &format!("{:024x}", 4))),
        "('/workspace/custom', 'temporary')"
    );
    assert_eq!(
        result(&execute(
            &client,
            &custom,
            5,
            "os.environ.get('CELL_ONLY','absent')"
        )),
        "'absent'"
    );
    println!("PASS code-worker-two-context-isolation-cwd-and-environment");
    let js = ctx(client
        .request(Request::Default {
            language: Language::Javascript,
        })
        .unwrap());
    let js = ready(&client, &js.id, 1);
    let ts = ctx(client
        .request(Request::Default {
            language: Language::Typescript,
        })
        .unwrap());
    let ts = ready(&client, &ts.id, 1);
    let list = client.request(Request::List {}).unwrap();
    assert!(matches!(list,Response::Contexts(ref list) if list.len()==4));
    assert_eq!(
        client
            .request(Request::Create {
                context_id: format!("{:024x}", 9_002),
                language: Language::Python,
                cwd: "/workspace".into()
            })
            .unwrap_err()
            .code,
        "quota"
    );
    assert!(
        serde_json::from_str::<Request>(r#"{"operation":"default","language":"ruby"}"#).is_err()
    );
    println!("PASS code-worker-four-context-quota-and-unsupported-language");
    for (context, base) in [(&js, 10), (&ts, 20)] {
        execute(
            &client,
            context,
            base,
            if context.language == Language::Typescript {
                "let value: number = 40;"
            } else {
                "let value = 40;"
            },
        );
        assert_eq!(
            result(&execute(
                &client,
                context,
                base + 1,
                "await Promise.resolve(value+2)"
            )),
            "42"
        );
        let rich = execute(
            &client,
            context,
            base + 2,
            "display({'text/html':'<b>offline</b>','application/json':{value:42}}); console.log('stdout'); console.error('stderr'); value+3",
        );
        assert_eq!(
            rich.events
                .iter()
                .filter(|e| matches!(e.event, Event::Result { .. }))
                .count(),
            2
        );
        assert_eq!(stdout(&rich), b"stdout\n");
        assert!(rich.events.iter().any(|e|matches!(&e.event,Event::Stderr{data} if STANDARD.decode(data).unwrap()==b"stderr\n")));
        let bad = execute(
            &client,
            context,
            base + 3,
            "await Promise.reject(new Error('expected error'))",
        );
        assert!(
            bad.events
                .iter()
                .any(|e| matches!(&e.event,Event::Error{name,..} if name=="Error"))
        );
        let fs = execute(
            &client,
            context,
            base + 4,
            "await require('node:fs/promises').writeFile('/workspace/worker-io','offline'); await require('node:fs/promises').readFile('/workspace/worker-io','utf8')",
        );
        assert_eq!(result(&fs), "'offline'");
        println!(
            "PASS code-worker-{}-state-async-errors-rich-stdio-files",
            context.language.name()
        );
    }
    let busy = submit(
        &client,
        &python,
        30,
        "print('RUNNING',flush=True)\nwhile True:\n    pass",
        0,
    );
    entered(&client, &busy);
    assert_eq!(
        client
            .request(Request::Execute {
                context_id: python.id.clone(),
                generation: 1,
                execution_id: format!("{:024x}", 31),
                code: "42".into(),
                environment: BTreeMap::new(),
                timeout_ms: 1000
            })
            .unwrap_err()
            .code,
        "context_busy"
    );
    assert_eq!(result(&execute(&client, &custom, 32, "21*2")), "42");
    assert!(
        matches!(client.request(Request::List {}).unwrap(),Response::Contexts(ref c) if c.len()==4)
    );
    assert_eq!(
        client
            .request(Request::Cancel {
                context_id: custom.id.clone(),
                generation: 1,
                execution_id: busy.clone()
            })
            .unwrap_err()
            .code,
        "invalid_binding"
    );
    cancel(&client, &python, &busy);
    let stopped = finished(&client, &busy);
    assert_eq!(stopped.status, ExecutionStatus::Cancelled);
    assert_eq!(info(&client, &python.id).state, State::Idle);
    assert_eq!(result(&execute(&client, &python, 33, "answer+4")), "44");
    println!("PASS code-worker-busy-controls-parallel-execution-and-cpu-cancel-preserves-state");
    let timeout = submit(
        &client,
        &python,
        34,
        "import asyncio\nprint('RUNNING',flush=True)\nawait asyncio.sleep(600)",
        1000,
    );
    entered(&client, &timeout);
    assert_eq!(
        finished(&client, &timeout).status,
        ExecutionStatus::TimedOut
    );
    assert_eq!(info(&client, &python.id).state, State::Idle);
    assert_eq!(result(&execute(&client, &python, 35, "answer+5")), "45");
    println!("PASS code-worker-await-timeout-preserves-python-state");
    for (context, base) in [(&js, 200), (&ts, 300)] {
        for round in 0..3 {
            for (offset, code) in [
                (0, "console.log('RUNNING'); while(true) {}"),
                (1, "console.log('RUNNING'); await new Promise(() => {})"),
                (2, "console.log('RUNNING'); new Promise(() => {})"),
            ] {
                let id = submit(&client, context, base + round * 3 + offset, code, 0);
                entered(&client, &id);
                cancel(&client, context, &id);
                let record = finished(&client, &id);
                let current = info(&client, &context.id);
                println!(
                    "NODE_CANCEL_DIAGNOSTIC language={} offset={} record={record:?} context={current:?}",
                    context.language.name(),
                    offset
                );
                assert_eq!(record.status, ExecutionStatus::Cancelled);
                assert_eq!(current.state, State::Idle, "{record:?} {current:?}");
            }
        }
        assert_eq!(
            result(&execute(&client, context, base + 10, "value+4")),
            "44"
        );
        println!(
            "PASS code-worker-{}-cpu-await-cancel-and-reuse",
            context.language.name()
        );
    }
    let detach = submit(
        &client,
        &custom,
        60,
        "import os,sys,subprocess,time\nchild=subprocess.Popen([sys.executable,'-c',\"import os,time;os.setsid();open('/workspace/worker-child','w').write(str(os.getpid()));time.sleep(600)\"])\nwhile not os.path.exists('/workspace/worker-child') or open('/workspace/worker-child').read()!=str(child.pid):\n    time.sleep(.001)\nprint('RUNNING',flush=True)\nwhile True:\n    pass",
        0,
    );
    entered(&client, &detach);
    let child = fs::read_to_string("/workspace/worker-child")
        .unwrap()
        .parse::<u32>()
        .unwrap();
    custom = restart(&client, &custom);
    assert_eq!(
        finished(&client, &detach).status,
        ExecutionStatus::Cancelled
    );
    assert!(!std::path::Path::new(&format!("/proc/{child}")).exists());
    assert_eq!(
        client
            .request(Request::Execute {
                context_id: custom.id.clone(),
                generation: 1,
                execution_id: format!("{:024x}", 61),
                code: "42".into(),
                environment: BTreeMap::new(),
                timeout_ms: 1000
            })
            .unwrap_err()
            .code,
        "stale_context"
    );
    assert_eq!(result(&execute(&client, &python, 62, "answer")), "40");
    println!("PASS code-worker-busy-restart-generation-reaps-setsid-child-keeps-other-context");
    let remove = submit(
        &client,
        &custom,
        63,
        "import asyncio\nprint('RUNNING',flush=True)\nawait asyncio.sleep(600)",
        0,
    );
    entered(&client, &remove);
    client
        .request(Request::Remove {
            context_id: custom.id.clone(),
            generation: custom.generation,
        })
        .unwrap();
    let deadline = Instant::now() + Duration::from_secs(10);
    while client
        .request(Request::Info {
            context_id: custom.id.clone(),
        })
        .is_ok()
    {
        assert!(Instant::now() < deadline);
        std::thread::sleep(Duration::from_millis(2));
    }
    assert_eq!(
        finished(&client, &remove).status,
        ExecutionStatus::Cancelled
    );
    assert_eq!(
        client
            .request(Request::Create {
                context_id: custom.id.clone(),
                language: Language::Python,
                cwd: custom.cwd
            })
            .unwrap_err()
            .code,
        "gone"
    );
    let fresh = ctx(client
        .request(Request::Create {
            context_id: format!("{:024x}", 9_003),
            language: Language::Python,
            cwd: "/workspace".into(),
        })
        .unwrap());
    let mut fresh = ready(&client, &fresh.id, 1);
    println!("PASS code-worker-busy-remove-prevents-id-reuse-and-releases-capacity");
    let flood = execute(&client, &fresh, 64, "import os\nos.write(1,b'x'*200000)");
    assert_eq!(flood.status, ExecutionStatus::Failed);
    assert_eq!(
        failed(&client, &fresh.id).failure.as_deref(),
        Some("output_limit")
    );
    assert_eq!(result(&execute(&client, &python, 65, "answer+2")), "42");
    fresh = restart(&client, &fresh);
    let ignored = submit(
        &client,
        &fresh,
        66,
        "import signal\nsignal.signal(signal.SIGINT,signal.SIG_IGN)\nprint('RUNNING',flush=True)\nwhile True:\n    pass",
        0,
    );
    entered(&client, &ignored);
    cancel(&client, &fresh, &ignored);
    assert_eq!(
        finished(&client, &ignored).status,
        ExecutionStatus::Cancelled
    );
    assert_eq!(
        failed(&client, &fresh.id).failure.as_deref(),
        Some("interrupt_timeout")
    );
    fresh = restart(&client, &fresh);
    assert_eq!(result(&execute(&client, &fresh, 67, "6*7")), "42");
    println!("PASS code-worker-output-flood-and-ignored-interrupt-fail-context-explicit-restart");
    for (id, code) in [
        (68, "import os,struct\nos.write(4,struct.pack('!I',0))"),
        (
            69,
            "import os,struct,json\npacket=json.dumps({'type':'done','execution_count':1}).encode()\nos.write(4,(struct.pack('!I',len(packet))+packet)*2)\nwhile True:\n    pass",
        ),
    ] {
        assert_eq!(
            execute(&client, &fresh, id, code).status,
            ExecutionStatus::Failed
        );
        assert_eq!(
            failed(&client, &fresh.id).failure.as_deref(),
            Some("kernel_protocol")
        );
        fresh = restart(&client, &fresh);
    }
    execute(&client, &fresh, 70, "old_display=display");
    let alias = execute(
        &client,
        &fresh,
        71,
        "old_display({'text/plain':'late'},raw=True)",
    );
    assert_eq!(alias.status, ExecutionStatus::Completed);
    assert!(alias.events.iter().any(
        |event| matches!(&event.event, Event::Result { data, .. } if data["text/plain"]=="late")
    ));
    println!("PASS code-worker-malformed-duplicate-done-rejected-and-display-alias-reusable");
    let binary = execute(
        &client,
        &python,
        72,
        "import os,sys\nos.write(1,b'\\x00\\xff');print('stderr',file=sys.stderr)\nanswer+2",
    );
    assert_eq!(stdout(&binary), b"\0\xff");
    assert_eq!(result(&binary), "42");
    let rich_id = submit(
        &client,
        &python,
        73,
        "import pandas as pd\ndisplay({'text/html':'<b>offline</b>'},raw=True)\npd.DataFrame({'value':[42]})",
        180_000,
    );
    let rich = finished(&client, &rich_id);
    println!(
        "SCIENCE_DIAGNOSTIC status={:?} failure={:?} events={:?}",
        rich.status, rich.failure, rich.events
    );
    assert_eq!(
        rich.events
            .iter()
            .filter(|e| matches!(e.event, Event::Result { .. }))
            .count(),
        2
    );
    for id in 100..118 {
        let code = format!("print('cell-{id}',flush=True)\n6*7");
        let cell = execute(&client, &python, id, &code);
        assert_eq!(result(&cell), "42");
        assert_eq!(stdout(&cell), format!("cell-{id}\n").as_bytes());
    }
    assert!(page(&client, &format!("{:024x}", 72), 0).events_evicted);
    assert_eq!(
        client
            .request(Request::Execute {
                context_id: python.id.clone(),
                generation: 1,
                execution_id: format!("{:024x}", 72),
                code: "raise Exception('must not replay')".into(),
                environment: BTreeMap::new(),
                timeout_ms: 1000
            })
            .unwrap_err()
            .code,
        "conflict"
    );
    assert_eq!(
        client
            .request(Request::Execution {
                execution_id: format!("{:024x}", 117),
                after: u64::MAX
            })
            .unwrap_err()
            .code,
        "invalid_cursor"
    );
    println!("PASS code-worker-binary-stdio-pandas-rich-event-order-eviction-and-no-replay");
    fresh = async_semantics(&client, &fresh, 600);
    async_semantics(&client, &js, 700);
    async_semantics(&client, &ts, 800);
    assert_eq!(result(&execute(&client, &python, 500, "answer+2")), "42");
    println!("PASS code-worker-other-context-state-survives-async-restarts");
    let blocked = submit(
        &client,
        &fresh,
        118,
        "import signal\nsignal.signal(signal.SIGINT,signal.SIG_IGN)\nprint('RUNNING',flush=True)\nwhile True:\n    pass",
        0,
    );
    entered(&client, &blocked);
    let mut quota = false;
    for id in 1_000..1_300 {
        let request = Request::Execute {
            context_id: python.id.clone(),
            generation: 1,
            execution_id: format!("{id:024x}"),
            code: "42".into(),
            environment: BTreeMap::new(),
            timeout_ms: 10_000,
        };
        match client.request(request) {
            Ok(Response::Accepted) => {
                assert_eq!(result(&finished(&client, &format!("{id:024x}"))), "42");
            }
            Err(e) if e.code == "quota" => {
                quota = true;
                break;
            }
            other => panic!("{other:?}"),
        }
    }
    assert!(quota);
    manager.shutdown();
    zero_groups();
    assert!(client.request(Request::List {}).is_err());
    println!("PASS code-worker-total-execution-quota-and-shutdown-joins-all-owned-processes");
    rejected_ready_protocols();
    let lease = Manager::start(Options {
        kernel_directory: "/validation/kernels".into(),
        hard_deadline: Instant::now() + Duration::from_secs(15),
    })
    .unwrap();
    let lc = lease.client();
    let c = ctx(lc
        .request(Request::Default {
            language: Language::Python,
        })
        .unwrap());
    let c = ready(&lc, &c.id, 1);
    let id = submit(
        &lc,
        &c,
        1,
        "import signal\nsignal.signal(signal.SIGINT,signal.SIG_IGN)\nprint('RUNNING',flush=True)\nwhile True:\n    pass",
        0,
    );
    entered(&lc, &id);
    let deadline = Instant::now() + Duration::from_secs(20);
    while lc.request(Request::List {}).is_ok() {
        assert!(Instant::now() < deadline);
        std::thread::sleep(Duration::from_millis(10));
    }
    // Prove expiry cleans up without shutdown() initiating the stop itself.
    let cleanup_deadline = Instant::now() + Duration::from_secs(5);
    while fs::read_dir("/run/osv-workloads")
        .unwrap()
        .filter_map(std::result::Result::ok)
        .any(|e| e.file_name().to_string_lossy().starts_with('w'))
    {
        assert!(
            Instant::now() < cleanup_deadline,
            "hard expiry left owned cgroups"
        );
        std::thread::sleep(Duration::from_millis(2));
    }
    assert!(!std::path::Path::new(&format!("/proc/{}", c.pid.unwrap())).exists());
    lease.shutdown();
    zero_groups();
    println!("PASS code-worker-hard-lifetime-stops-uncapped-execution-and-zero-cgroups");
    println!("RUST_CODE_WORKER_PASS");
}
fn main() {
    assert_eq!(unsafe { libc::getpid() }, 1);
    std::panic::set_hook(Box::new(|info| {
        eprintln!("CODE_WORKER_FAIL: {info}");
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
