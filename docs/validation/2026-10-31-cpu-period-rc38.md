# 2026-10-31：rc38 同版 CPU 周期诊断

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0035](../adr/0035-startup-measurement-evidence.md)与[实施前自评审](../reviews/2026-10-31-cpu-period-experiment.md)，在指定服务器上完成 CPU 周期干预。结果不支持通过将周期从 100ms 缩短到 10ms 来解决 readiness 长尾，发行默认值保持不变；通信与宿主调度原因仍待区分。

## 配置和完整结果

四格顺序为 A1→B1→B2→A2，每格独立安装、5 次 warmup、64 次正式请求、完全清理，再启动下一格。A 为 cpu.max=100000 100000，B 为 10000 10000；均为 128 MiB/1 vCPU、每 vCPU 一核配额、同一 Linux shell 最小任务。每个实际实例核对生效的 cpu.max。全程持同一全局 flock，测量子进程继承锁；没有修改宿主全局 swap、governor 或正式配置。

候选仍是 rc38 x64 离线包，SHA-256 为 `98861714674fd52646aa6d587ac1ca55c12d39891070e86280c037622829e152`。每格实际运行文件摘要一致；[源码复用核对]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/runtime-source-reuse.json`）确认 rc38 绑定的 123 个运行源码文件未变。仅改诊断工具与文档，没有新增运行依赖，不重建或重跑不变载荷的完整功能矩阵；原 [rc38 CI/双架构/QEMU/KVM 功能证据](2026-10-31-startup-phase-rc38.md)继续保留。

四格均通过；正式请求 256/256 成功，另有 20 次成功 warmup；276 个 job ID、VM ID 均唯一。零 cold miss、HTTP 拒绝和超时，观察线程无异常，每条七阶段之和等于总耗时；预启动 PID/start ticks/唯一 jail UID/GID/seccomp/cgroup 与领取审计逐条关联。[独立重算]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/cpu-period-summary.json`）包含原始报告、审计和压缩包摘要；[完整证据索引]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/acceptance-metadata.json`）保留源码与测试绑定。

| 策略（每组 128 正式样本） | 总启动 p50 / p95 / p99（ms） | readiness p50 / p95 / p99（ms） | readiness >10ms |
|---|---:|---:|---:|
| A：100ms 周期 | 5.234 / 20.856 / 38.318 | 1.368 / 15.606 / 34.493 | 7/128 |
| B：10ms 周期 | 5.127 / 20.194 / 37.852 | 1.338 / 15.138 / 33.670 | 7/128 |

各格原始报告：[A1]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/v2-a1/results/startup/report.json`）、[B1]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/v2-b1/results/startup/report.json`）、[B2]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/v2-b2/results/startup/report.json`）、[A2]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/v2-a2/results/startup/report.json`）。A 的单条最大 readiness=47.215ms，B=39.382ms。样本量和共享宿主条件不足以判断小幅分位数差异具有统计意义；这里记录的是长尾依然存在的干预结果。

## CPU 计数的解释边界

按 VM ID 保存请求前 cpu.stat 与每 20ms 的存活采样，固定最多 32 个 VM、每 VM 64 条；只用与 before 读取时间不重叠的后续采样。256 个正式样本的窗口都覆盖审计观察的 admission→pool.claimed 区间；UTC 对齐仅用于辅助核对，阶段耗时仍使用单调时钟。窗口也包括部分执行/收尾，不能精确归因为 readiness。

A 有 0/128、B 有 4/128 个窗口观察到 nr_throttled 或 throttled_usec 增长。两组共 14 个 readiness>10ms 的慢样本，其覆盖窗口内这两个增量均为 0。该证据不支持这些慢样本由实例 CPU 配额节流造成；它不能排除宿主调度、共享机器噪声、guest 或通信路径停顿。不会据此取消 CPU 限制或跳过领取检查。

## 首轮失败与工具修复

首轮 A1/B1 完成后，B2 的 64 个 guest 请求均成功，但采样线程记录 `OSError`；整批正确返回失败，编排器停止并清理，未执行 A2。首轮 [B2 报告]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/b2/results/startup/report.json`）、原始数据、源码和[窗口分析]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/first-attempt-cpu-audit-window-analysis.json`）保留，不合并进完整对照。

原错误未保留 errno，不能追认其确切原因。独立的[空 cgroup 复现]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/offline-cgroup-probe.json`）证实：删除空组后，读取已打开的 cpu.max/cpu.stat 返回 ENODEV。采样器据此仅在该 errno 且原 PID 代次已退出、被替换或是 zombie 时跳过；存活 VM、无法确认状态或其他 I/O 错误仍使批次失败。跳过不补零，异常保存 errno/阶段/路径/VM ID/时间。完整第二轮四格的该跳过计数均为 0，不能宣称自然复现了首轮故障。

[13 项定向测试]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/unit-tests-v2.log`）通过，覆盖统计/缺失窗口/计数逆序/缓存上限、成对配额、继承锁、退役判断、ENODEV 与 EIO/权限错误区分、线程异常留存和成功结果后的观察失败不能伪通过。语法检查、文档审计通过。新旧七份夹具的[最终核对]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/final-host-cleanup.json`）确认无 VM/cgroup/临时凭据/unit 残留，探针空组也已删除。

## 门禁与下一步

[强制启动门禁]（历史附件已缺失，原路径：`../../results/2026-10-31-cpu-period/startup-gates-v2.json`）仍为 target_met=false，命令退出 1。两种策略完整 warm 指标均未达到 2/5/10ms；128 个样本、非固定 CPU/NUMA、host swap 和诊断环境也不构成生产证据。没有登记新通过项，OSv 产品准入、cold/snapshot、安全与长稳要求继续开放；域名 TLS 按用户要求延后。

随后按 ADR 完成[串行 vsock 分段诊断](2026-10-31-vsock-timing-rc38.md)：256 个连续 ping 全成功，总传输 p99=1.347ms、最大 1.360ms，没有复现领取长尾。该条件与正常 API 领取不同，直连耗时不替代完整启动；下一步回到原领取路径跟踪。
