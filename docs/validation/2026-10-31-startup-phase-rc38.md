# 2026-10-31：rc38 启动阶段计时与诊断定位

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

依据 [ADR-0035 阶段扩展](../adr/0035-startup-measurement-evidence.md)与[实施前自评审](../reviews/2026-10-31-startup-phase-timing.md)，公开 pristine job/session 增加定长、可选的 startup_timing；不改变 guest 协议、签名、持久化、取消或回收。七阶段使用同一宿主单调时钟，重试/淘汰/等待累加保留，微秒舍入余量归 finalize，各段之和严格等于 total_us 和原 startup_duration_us。异常计时省略细分，不改变执行结果。

cold miss 另报 vm_boot_duration_us：VMM command.Start 前到第一次完整 guest readiness/PID/lease/cgroup 验证成功。它排除 staging，包含启动后的主机检查开销，后续 health 不覆盖；与七阶段重叠，不能相加。warm 不报原预启动成本，未测量的 legacy cold 保持缺省。session 查询对计时对象返回独立副本。

## 候选与验证

| 制品 | SHA-256 |
|---|---|
| [x64 离线包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.31-rc38-linux-amd64.test-signed.tar.gz`） | `98861714674fd52646aa6d587ac1ca55c12d39891070e86280c037622829e152` |
| [aarch64 离线包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.31-rc38-linux-arm64.test-signed.tar.gz`） | `391744c61ccf73c841cba46a654976d8f1075f0055534804aaa030dc1399a91b` |
| OSv manifest | `ac8585c0c0555b139ec69b1a9a2e425ab04d7f53375c5c76e4c7676caa7529d7` |
| OSv 诊断 harness | `3777408cd0a9b2122bd96589fe132cf510457a5f5cce88bfa0bb2f68b74605bf` |

[完整本地 CI]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/ci-rc38.log`）退出 0，包括新增 6 项 Go 计时/隔离测试与 6 项 Python 测量测试、原有 Go test/vet/race、Rust test/clippy、C 协议 sanitizer、双语言契约及发布安全负例。[ARM64 无网卡 QEMU]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/arm64-qemu-rc38.log`） 25 项通过；ARM64 KVM 按用户范围免验，host helper 不证明嵌套 KVM。

[汇总绑定]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/acceptance-metadata-rc38.json`）核对构建源码、两架构包、实际运行文件、CI/QEMU、每项功能报告、原始数据与脚本摘要；[最终宿主核对]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/final-host-cleanup.json`）确认四组夹具和相关 jail 身份无残留。

指定服务器 `validation-host` 上按全局 flock 串行执行：

- [Linux warm pool]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-warm-server/results/warm-pool.json`） **29/29**，包含 session/job 阶段、cold 独立就绪及原有一次领取、身份/租户隔离、取消/TTL/死亡、API/launcher crash、独占 owner 与对账。
- 同包 [Python]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-base-server/results/python-sdk.json`）/[Node]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-base-server/results/node-sdk.json`） SDK、[job API]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-base-server/results/api-e2e.json`） **28/28**、[session API]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-base-server/results/session-api.json`） **26/26**、[宿主 14 VM 检查]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-base-server/results/host-inspection.json`）、[双 VM 停止]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-base-server/results/vm-owner-shutdown.json`）及[launcher 崩溃]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-base-server/results/launcher-crash.json`）通过。
- [OSv 池]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/osv-warm-server/results/osv-warm-pool.json`） **25/25**，新增阶段/cold 计时与原有生命周期检查通过；[原有非池路径]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/osv-cross-process-rc38.json`） **33/33**，均为生产前诊断。

与 rc37 的已验签逐文件比较见 [x64]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/rc37-rc38-amd64-comparison.json`）、[ARM64]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/rc37-rc38-arm64-comparison.json`）：只更新宿主程序、运行手册与签名元数据；guest、内核、VMM、SDK 与库闭包不变。实际运行资产继续位于项目 assets/，无新增第三方运行库。

## 每后端 128 次阶段定位

功能验收后用新阶段格式分别采集 5 次 warmup 与 128 次正式最小任务。全部成功、无 cold miss/拒绝/超时；逐条重算阶段之和、JSONL 摘要、job/VM ID 唯一性以及预启动 PID/start ticks/UID/GID/seccomp/cgroup 观察。此批补齐首批未逐次保存的实例观察；带 --require-phase-timing 防止旧程序被误当成新候选。[Linux 原始报告]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-warm-server/results/phases/report.json`）、[OSv 原始报告]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/osv-phases-server/results/startup/report.json`）、[独立重算]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/phase-summary.json`）及 [Linux]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/linux-phases.csv`）/[OSv]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/osv-phases.csv`） CSV 保留。

| 阶段（毫秒） | Linux p50 / p99 | OSv p50 / p99 |
|---|---:|---:|
| admission：原起点至 acquire，包括持久准入 | 0.394 / 0.870 | 0.380 / 0.915 |
| selection：选择、等待、淘汰和 claiming 提交 | 0.954 / 1.269 | 0.951 / 1.388 |
| readiness：lease/PID、guest 探测、cgroup/规格验证 | 1.313 / 45.062 | 0.980 / 1.575 |
| preparation：一次准备 RPC | 1.126 / 1.783 | 0.619 / 1.472 |
| ownership：prepare 后检查与 active lease 提交 | 0.850 / 1.606 | 0.791 / 1.251 |
| audit：pool.claimed 持久化 | 0.203 / 0.470 | 0.200 / 0.440 |
| finalize：最终检查/计数/舍入 | 0.004 / 0.005 | 0.004 / 0.009 |
| 总启动 | 4.967 / 48.869 | 4.018 / 5.821 |

单条记录各段之和等于总耗时；各阶段分位数不能相加来得到总体分位数。Linux 有 7/128 次 readiness 超过 10 ms，最慢两条请求的 readiness 占总耗时 91.8%/92.2%；OSv 有 1/128 次，最慢请求 32.904 ms 中 readiness 占 30.178 ms（91.7%）。这将长尾定位到 readiness 包围的路径，尚不能区分 guest 通信、host 调度/限额或该段其他操作。

下一步核对 CPU 节流与通信分段。现有 jailer 已支持 CPU 周期/配额，策略进入 immutable pool key；只在新隔离夹具做同 CPU 份额的周期比较，不热改已有池或取消限额。Linux 官方 [cgroup v2 CPU 接口](https://docs.kernel.org/admin-guide/cgroup-v2.html#cpu-interface-files)说明 cpu.max 按周期限制带宽，cpu.stat 提供节流统计；本阶段批次没有采集请求期间的节流增量，不能宣称已经找到根因。随后[同版 CPU 周期 A-B-B-A](2026-10-31-cpu-period-rc38.md)完成 256 个正式任务：缩短周期未消除长尾，14 个慢样本覆盖窗口内无节流增量；保留默认值，继续区分通信与宿主调度。

## cold 指标的独立性

功能用例的 384 MiB 不匹配规格回退记录为：

| 后端 | VMM 启动→首次验证就绪 | 完整准入→可执行 |
|---|---:|---:|
| Linux | 735.828 ms | 987.556 ms |
| OSv | 30.615 ms | 108.548 ms |

来源分别是两份 warm pool 功能报告的 cold-vmm-ready-duration。每后端仅一条功能样本，内存规格与 128 MiB warm 定位不同，工作负载也不同，不构成 cold 分位数、同口径语言性能或发布门禁证据。它证明新的两个指标确实分离，不能将完整准入时间冒充 VMM boot。

## 保持未通过的范围

128 次定位不替代每路径 1000 个合格样本；[rc37 千次诊断](2026-10-31-warm-start-baseline.md)继续保留。固定 CPU/NUMA、host swap、OSv 产品生产准入、完整冷启动/快照/安全和长稳门禁仍未通过。[机器门禁]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/startup-gates-rc38.json`）为 target_met=false，强制检查退出 1，未登记诊断数据为生产通过。固定 E2B 显式适配层仍为 [10/34]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/e2b-matrix-rc38.json`），索引绑定 rc38，旧 rc37 证据保留。

测试 CA 不替代用户过期域名证书，域名验收按用户要求延后。两架构仍为临时签名、dirty-test 候选，不能作正式发行。Linux warm/base 及两份 OSv 夹具的临时凭据、VM、目录和 cgroup 已清理；保留去凭据报告与审计。源码快照和摘要见 [rc38 源码绑定]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-phases/rc38-source-binding.json`）。
