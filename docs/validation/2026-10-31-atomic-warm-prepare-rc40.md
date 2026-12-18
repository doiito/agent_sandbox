# 2026-10-31：rc40 原子 warm 领取与双架构验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

依据 [ADR-0036](../adr/0036-atomic-warm-readiness-and-preparation.md)和[实施前自评审](../reviews/2026-10-31-atomic-warm-prepare.md)，共用池把 warm 前台 ping→prepare 两次往返改为即时宿主归属检查→一次原子 prepare ACK。启动、cold 首次就绪和后台 health 仍完整探测。guest、内核、VMM、SDK 与运行库未变；claiming/active lease、审计及目录 fsync 保持原有持久化顺序。

prepare 前检查 PID/单次 stat 代次与非 zombie 状态、owner exited、lease/claim/tenant、cgroup、签名、profile 及保守剩余寿命；精确 ACK 后再次复核。准备或持久提交超过租期时不能交出过期句柄。只有 payload 写入尝试之前的确定未发送错误，才允许在 warm 实例销毁确认后按原 miss 策略重选并生成新 nonce；任何 payload 写入尝试后错误、未知 ACK、取消或 cold 失败均不重试。

## 候选与功能验收

| 制品 | SHA-256 |
|---|---|
| [x64 离线包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.31-rc40-linux-amd64.test-signed.tar.gz`） | `06d3dd0580ebdadff9312a46193cba361e4dfa5fd615c6e2f336bc2166dd8534` |
| [aarch64 离线包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.31-rc40-linux-arm64.test-signed.tar.gz`） | `7a83e4c7b53f26454ee620e41649a7d1c1ad854553682aa7bdf0d2644aced567` |
| OSv manifest | `b17613e5bf1c4e909471c64e6e068d4fe2e43351ec1641f839d5c1523e213c30` |
| OSv 诊断 harness | `5b253a9c97237447e03baa4ce83a19841a1e72231a7d708da7727fea8f76ffba` |

[完整本地 CI]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/ci-rc40.log`）退出 0，包括 Go test/vet/race、Rust test/clippy、C 协议 sanitizer、SDK 契约和发布安全负例。新增真实 zombie/closed owner、宿主归属失配、迟到租期、发送前错误分类与 ACK/EOF 未知结果测试。Linux/OSv 真实 Unix socket 测试验证准备 payload 的边界。

[ARM64 无网卡 QEMU]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/arm64-qemu-rc40-final.log`） **27/27**，包含真实包验签、安装、库闭包/mkfs、双 SDK 摘要、guest 功能与两个新增宿主原子领取/传输测试组。初次 QEMU 因测试镜像缺原有 OSP wire vector 失败，原[完整失败日志]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/arm64-qemu-rc40-first-failed-full.log`）保留；补齐测试夹具后通过，没有改变运行资产。ARM64 KVM 按用户范围免验。

服务器 `validation-host` 使用全局 flock 串行、无外网路由夹具验收：

- [Linux warm pool]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-linux-warm/results/warm-pool.json`） **29/29**，包含 job/session、cold 首次就绪、一次领取、隔离、输入冻结、死亡、取消/TTL、补池故障、独占 owner、API/launcher crash 与对账。rc39 的已杀 VM 场景原样保留，rc40 通过。
- [OSv 共用池]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-osv-functional/results/osv-warm-pool.json`） **25/25**，原[冷路径]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/osv-cross-process-rc40.json`） **33/33**；仍属于 OSv 产品生产准入前诊断。
- 同安装包 [Python]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-base/results/python-sdk.json`）/[Node]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-base/results/node-sdk.json`） SDK、[job API]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-base/results/api-e2e.json`） **28/28**、[session API]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-base/results/session-api.json`） **26/26**、[14 VM 宿主检查]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-base/results/host-inspection.json`）、[owner 停止]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-base/results/vm-owner-shutdown.json`）与[launcher 崩溃]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-base/results/launcher-crash.json`）通过。

[独立绑定核对]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/acceptance-metadata-rc40.json`）确认 149 个运行相关源码/资产摘要与构建快照一致，并关联候选、运行文件、安装 SDK、配置、脚本、CI/QEMU 与结果。源码快照见 [rc40 绑定]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-source-binding.json`）；[x64]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc39-rc40-amd64-comparison.json`）/[ARM64]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc39-rc40-arm64-comparison.json`）已验签比较确认 guest/VMM/库未变化。真实依赖继续保存在项目 `assets/`，验证缓存使用 `/tmp` 不成为运行前提。

## 无跟踪阶段诊断

每个后端 5 次 warmup + 128 次正式任务全部成功，无 cold miss/拒绝/超时。逐条核对 job/VM 唯一性、预启动 PID/start ticks/UID/GID/seccomp/cgroup、VMM TracerPid=0、JSONL 摘要与七阶段精确总和。[Linux 原始报告]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-linux-warm/results/phases/report.json`）、[OSv 原始报告]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-osv-phases/results/startup/report.json`）、[独立重算]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/phase-summary.json`）及 [Linux]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/linux-phases.csv`）/[OSv]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/osv-phases.csv`） CSV 保留。

| 毫秒 | Linux p50 / p95 / p99 / max | OSv p50 / p95 / p99 / max |
|---|---:|---:|
| 完整启动 | 4.145 / 5.485 / 37.494 / 39.511 | 3.511 / 4.329 / 4.970 / 37.963 |
| readiness：宿主即时归属/寿命/profile 检查 | 0.215 / 0.291 / 31.229 / 32.609 | 0.202 / 0.242 / 0.900 / 34.087 |
| preparation：原子准备及精确 ACK | 1.311 / 1.663 / 1.728 / 1.855 | 0.736 / 0.941 / 1.064 / 1.219 |

新格式为 `osv-startup-timing/v2`：guest 当前未用状态/租期确认随 prepare 计入，warm readiness 仅含宿主路径；cold 仍含首次完整探测。总启动口径不变，不能把阶段重新分配当作性能提升，各段分位数也不能相加。相较 rc38 同样 128 样本的总启动 p50（4.967/4.018ms），本批数值较低，但不是交错受控对照或生产 SLO 证明。

Linux 仍有 5 次 readiness>10ms、6 次完整启动>10ms；另有一次 ownership 达 36.342ms。OSv 有一次宿主 readiness 34.087ms。两后端 preparation 均无 >10ms 样本。由此下一步应定位宿主检查、持久化与调度/祖先资源限制；当前数据没有证明具体 syscall 或 GC/调度根因，不能声称长尾已消失。

对已采跟踪的[宿主文件 FD 分析]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/traced-host-metadata.json`）另发现一个诊断线索：readiness=17.031ms 的 warmup 中，归属到 `/proc/<VM PID>/cgroup` 的一次 read 为13.723ms。与宿主主版本对应的 Linux stable [v6.1.159 proc_cgroup_show](https://github.com/gregkh/linux/blob/v6.1.159/kernel/cgroup/cgroup.c#L5902)读取进程归属时获取 cgroup_lock；因此补池/清理的层级变更与该检查竞争是待验证假设。该源码不是 Debian 所有补丁的证明，ptrace 数据也不能解释原无跟踪的31ms长尾；尚未观测具体锁持有者，不据此删除归属检查或改默认策略。

## 一次前台控制往返的独立证明

同候选另采 8 正式+5 warmup 的 launcher syscall 跟踪。13 次任务均成功、VMM 未持续被跟踪、tracer 无错误且正常脱离，但原[采集报告]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-linux-warm/results/trace/report.json`）因最后一行缺时长保持失败，原文件先隔离，未随原归档分发。

检查发现末行是正常停止时写到一半的 fcntl，无换行、返回值或耗时。[补充设计自评审](../reviews/2026-10-31-api-startup-trace.md)后，解析器仅在显式核实正常脱离时把无换行的最后一条允许列表 syscall 记为 pending；不计完整调用、不补零，默认和中间缺时长仍拒绝，raw 明文仍拒绝。新增 2 项边界负例后，诊断工具共 **28 项**通过；沙箱 ptrace/socket 禁止导致的两份失败日志保留，获准在沙箱外重跑的 [22 项]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/startup-tools-rc40-post-review-escalated.log`）和 [6 项]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/vsock-tools-rc40-post-review-escalated.log`）均通过。

[补充审计]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc40-trace-re-audit/report.json`）绑定原失败报告、原 trace 和新解析器摘要。原 trace 35,792,453 字节、222,705 条完整 syscall，32 条退出边界未完成调用保持未知；末行 fcntl 在全部目标领取之后。[独立分析]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/trace-summary.json`）按 launcher 线程闭包、VM jail 目录/FD/连接、审计 job/VM ID 关联，并以持有 controlMu 后首次 claiming lease rename 至 pool.claimed 为窗口，13 次均恰好一条完整控制连接。prepare 的角色从冻结源码顺序推断，未解码秘密 payload。该跟踪用于功能路径证明，受 ptrace 扰动的时延不能替代无跟踪性能；应用二进制和基准任务没有为解析器修复而重跑。

## 仍开放的门禁

[强制启动门禁]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/startup-gates-rc40.json`）继续退出 1、target_met=false：完整 warm 2/5/10ms、每条必要路径≥1000 合格样本、生产宿主基线、cold、快照、安全及长稳验收仍未完成。没有把 128/8 次诊断登记为正式通过。固定 E2B 显式适配层 [10/34]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/e2b-matrix-rc40.json`），新索引绑定 rc40，旧 rc38 索引与 20 份报告独立备份，28/34 目标仍未达到。

rc39 已杀 VM 失败的[归档]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/rc39-warm-failed-results.tar.gz`）和源码保持原状。rc40 四份夹具[最终核对]（历史附件已缺失，原路径：`../../results/2026-10-31-atomic-warm-prepare/final-cleanup.log`）确认 VM、相关 jail 进程、job 目录、cgroup、临时 TLS/认证及 units 零残留。服务器 swap/CPU/NUMA 基线仍不满足生产要求，未擅改宿主全局设置。OSv 产品准入、正式签名和生产流量切换继续开放；测试 CA 不替代已过期域名证书，域名 TLS 按用户要求延期。两架构为测试签名 dirty-test 候选，不是正式发行。
