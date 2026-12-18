# 2026-10-31：rc38 正常 API 领取的有限系统调用跟踪

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0035 跟踪扩展](../adr/0035-startup-measurement-evidence.md)与[实施前自评审](../reviews/2026-10-31-api-startup-trace.md)，在同一 rc38 x64 包、新隔离目录和正常 1s health 配置下跟踪 launcher。第二轮 8 个正式任务与 5 次 warmup 全成功且完整覆盖，确认每次领取包含两条完整 guest 控制连接。该结果验证现有 ping→prepare 顺序的成本结构，不证明无跟踪长尾的根因。

## 采集与边界

候选 SHA-256=`98861714674fd52646aa6d587ac1ca55c12d39891070e86280c037622829e152`。未改服务、guest、内核、VMM 或库闭包；[运行源码复用核对]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/runtime-source-reuse.json`）确认 rc38 的 123 个运行源码文件仍相同。只改变诊断工具/CI 测试与文档，复用 rc38 的完整本地 CI、双架构包、ARM64 无网卡 QEMU、Linux/OSv KVM 功能证据，不重复全矩阵。

服务器 strace 6.1 以 -f 跟随 launcher 线程，子进程 exec 时脱离；每个领取前的 VMM TracerPid 均为 0。所有读写、随机数及 exec 数据参数使用 raw 地址表示，没有开启缓冲区 dump。真实本地 strace 哨兵测试验证私有标记不进入 trace、子进程 exec 后不再持续跟踪；服务器归档前另通过允许列表/格式审计。[官方手册](https://github.com/strace/strace/blob/master/doc/strace.1.in)与服务器实际帮助核对选项含义。

跟踪器有 180s、48MiB 软停止和 64MiB 内核文件上限；只向 tracer 发送 SIGINT，随后核对 launcher 全部线程 TracerPid 回零。整批持全局 flock，API 使用 PrivateNetwork，原 mTLS、签名、唯一身份、准入/准备与用后销毁不变。跟踪会改变调度和系统调用成本，不与无跟踪分位数混算，不进入启动门禁。

## 首轮失败独立保留

首轮请求 64 个正式样本和 5 warmup，69 个任务全部成功、无 cold miss/拒绝/超时。但 trace 达到软上限后停止，只覆盖前段；CPU/RSS 观察线程又记录一次“CPU controller counters unavailable”，因此[任务批次]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/attempt1/results/startup-traced/report.json`）和[跟踪批次]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/attempt1/results/trace/report.json`）均正确失败，未追认合格。

首轮 trace 50428768 字节、318089 个完整系统调用；/proc 的 openat 为 27026/30074，fcntl/read 等调用量很大。[调用量摘要]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/attempt1-trace-profile.json`）保留；不把这些全进程计数当作单请求成本。原错误发生于 VM 已领取到任务完成之间，未保存当时完整进程状态，不能凭时间关系确认具体退役时刻或追认缺失计数为零。归档 SHA-256=`dc885e6d8ceb457edc996fbb7edcf6dff1a66226a16228f6a8a97722d66ef716`。

采样器现只在 ready/claiming/active 时读取 CPU 控制计数，RSS 仍包含启动中的 VM；缺控制计数与格式损坏使用不同异常。仅 ENODEV 或专属缺计数错误，且严格证明原 PID 代次已退出/替换/成为 zombie 时，允许保留未知覆盖并跳过。存活/未知状态、畸形数字、EIO/权限错误仍失败。新增故障注入验证这些边界，没有用放大日志上限或忽略任意异常来通过。

## 第二轮有限时间线

为使完整观察落在相同上限内，新夹具固定 8 个正式任务、5 warmup，未改变应用预算或行为。8/8 正式、5/5 warmup 全成功；零 cold miss、拒绝、超时、采样异常，阶段逐条总和等于总启动。跟踪完整覆盖、格式审计通过、launcher 已脱离；[报告]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/attempt2/results/trace/report.json`）和[任务数据]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/attempt2/results/startup-traced/report.json`）保留。

trace 32548160 字节、205913 个完整系统调用。按 TID 重组 unfinished/resumed，CLONE_THREAD 区分 launcher 线程与子进程；VM jail 目录→CONNECT 短路径→socket FD→close 关联，处理 FD 复用；再用准入/领取审计绑定 job ID/VM ID。所有 13 次领取窗口均观察到两条完整连接，依当前后端顺序推断为 ping、prepare，操作名称未从私有缓冲区解码。[独立重算]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/summary.json`）保存逐请求对应关系、调用量与摘要。

8 个正式样本中，第一条连接从 UDS connect 到末次成功 read 的观察跨度为 1.365～3.931ms，第二条为 1.544～3.866ms；相应整体 readiness 为 5.328～14.398ms。前者不包括全部 lease/PID/cgroup/策略检查、JSON 验证及调用前后的调度间隙，不能直接相减得到某一根因。ptrace 明显干扰宿主路径，本小样本也不能断言 30～40ms 长尾已消失。归档 SHA-256=`a51882543d508b431ab364fe4961b494d15937ee4ee07daed1357f487f687e9e`。

## 回归、门禁与后续实现

[26 项定向测试]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/unit-tests-v2.log`）通过，覆盖真实 strace 隐私/exec 脱离、线程交错与 FD 复用、原始帧解析、看门狗，以及 CPU 控制计数退役/存活/格式损坏/booting 区分。新测试已接入 verify.sh；CI 显式安装 strace 作为测试工具，不加入离线应用依赖。CI YAML、本轮语法、文档与空白检查通过，未声明云端 CI 已运行。

[最终核对]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/final-host-cleanup.json`）确认本轮与之前共十份夹具无 VM、cgroup、临时凭据或 systemd unit 残留。[证据索引]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/acceptance-metadata.json`）绑定两份原始归档、源码快照、测试、分析、失败原因和清理。[强制启动门禁]（历史附件已缺失，原路径：`../../results/2026-10-31-api-startup-trace/startup-gates.json`）仍为 target_met=false，退出 1；完整性能、生产基线、cold/snapshot、安全与长稳要求仍未完成。

代码检查证实 Linux/OSv 的既有 prepare 都能原子确认未使用状态并绑定新 ID/nonce/TTL。[ADR-0036](../adr/0036-atomic-warm-readiness-and-preparation.md)与[实施前自评审](../reviews/2026-10-31-atomic-warm-prepare.md)据此设计 warm 前台的一次准备事务：保留即时宿主归属/签名/寿命检查，精确 prepare ACK 作为当前 guest 就绪证明，成功后再复核并持久提交；启动、cold 和后台 ping 保留。尚未修改运行实现，不能宣称少一次往返已产生性能提升；下一候选须完整 L1、双架构/QEMU、两后端池与生命周期 KVM 回归及无跟踪测量。
