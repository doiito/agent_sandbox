# 2026-10-31：rc37 两后端 warm 启动诊断基线

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0035](../adr/0035-startup-measurement-evidence.md)和[实施前自评审及复核](../reviews/2026-10-31-startup-measurement.md)，使用原 [rc37 候选](2026-10-31-shared-warm-pool-rc37.md)在指定服务器串行采集。未修改服务、guest、内核或运行库；本批新增标准库测量工具和统计/拒绝/绑定负例，5 项定向测试已接入 CI。按变更影响策略，没有重跑不受影响的完整 KVM 功能或 ARM64 QEMU 套件。

## 结果

每后端先执行 5 次预热，再保留全部 1000 次正式请求，最近秩计算分位数。全部请求 HTTP/guest 成功，startup_mode=warm，没有 cold miss、拒绝、超时或 VM ID 重用；已用实例在响应完成时销毁。

| 后端/最小任务 | warm p50 | warm p95 | warm p99 | 最大值 | 完整 HTTP p50 |
|---|---:|---:|---:|---:|---:|
| Linux `/bin/sh` 输出固定标记 | 4.939 ms | 23.762 ms | 41.929 ms | 53.141 ms | 178.761 ms |
| OSv 签名 `/task-probe.so native-success` | 3.717 ms | 4.609 ms | 5.203 ms | 50.961 ms | 109.027 ms |

warm 目标仍为 p50≤2、p95≤5、p99≤10 ms。Linux 三项未达到；OSv p95/p99 在本次诊断中达到数值目标，但 p50 未达到。**两后端均不能标为生产性能通过。** 两个任务不包含 Python/JS 解释器，也不是完全相同的执行程序，不能推导通用 Agent 性能或作竞品排名。

[重算摘要]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/summary.json`）、[CDF 图]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/warm-start-cdf.svg`）、[Linux CSV]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/linux-samples.csv`）、[OSv CSV]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/osv-samples.csv`）均由原始样本生成。[汇总绑定]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/metadata.json`）核对原始文件、候选、宿主与实际测量源码摘要；测量源码另行保存在同目录 source/。

## 计时、观测和边界

warm_start_ms 来自 launcher 的 startup_duration_us，起点早于 run.admitted 的 fsync，终点在 prepare、active lease 和 pool.claimed 持久化之后，包含实际准入/领取/健康/准备成本。HTTP 计时直到收完完整任务响应；等待补池发生在发请求之前，单独记录，不混入 warm 分位数。每次先观察同 profile 的 ready VM、active/foreground=0，再用持久 pool.claimed 的 job ID/VM ID 与响应绑定，验证未用过的预启动 VM、实际 guest 输出和销毁。失败不重试、不筛除后冒充成功批次；warmup 失败也会保留并停止该批。

原始记录保存每次 job/VM ID、启动/HTTP/补池等待与 CPU/NUMA 亲和性。PID start ticks、UID/GID、seccomp、CapEff 和 cgroup 在现场由工具核验；首批未逐次持久化完整 `/proc` 快照，不能仅凭这些数据替代生产安全故障证据。采样观察的所有 VMM RSS 峰值为 Linux 185389056 字节、OSv 41177088 字节；20 ms 采样可能漏掉瞬时峰值，也不是 PSS/cgroup 总内存或宿主真实成本，不能据此宣称密度倍数。

本批为人为等待 ready 后串行请求，包含校验、补池等待、逐条样本 fsync 的观测吞吐约 Linux 1.872 次/秒、OSv 3.979 次/秒；它不是饱和容量测试。补池等待 p50 分别为 358.590/141.268 ms，说明快速领取不等于补池成本消失。

宿主 CPU 为双路 Xeon E5-2680 v3，共 48 个逻辑 CPU、2 个 NUMA node；VMM 允许 CPU=0-47、内存节点=0-1，未固定亲和性或 governor，宿主 swap 开启。Linux production doctor 未就绪；OSv 使用生产前 harness。两个报告都明确 diagnostic=true、release_eligible=false，不自动写入启动门禁证据索引。相同物理机不等于严格固定硬件/噪声条件。

## 持久化跟踪和下一步

千次 Linux 批次结束后，另以 strace 只记录 fsync/rename，执行一条独立请求；不计入分位数或 CSV。该请求四次租约 fsync 合计 1.342 ms，准入/领取审计 fsync 合计 0.819 ms，带跟踪的总 warm 为 10.868 ms。原始跟踪在 [diagnostic-sync.trace]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/linux-server/results/diagnostic-sync.trace`）。这些是单次、带额外观测开销的数据，不能将整体长尾归因于磁盘。

下一步先为 admission、选择/等待、健康 RPC、prepare RPC、归属提交和审计增加不重叠阶段计时，再据证据优化。保留原持久准入、健康/寿命、签名、一次准备和回收语义；不以跳过安全步骤换取目标。cold 的 VMM 启动→guest ready 与 snapshot 仍须独立测量，不能将 cold 总准入时长改名为 cold_boot_ms。

## 证据与复现

- [Linux 全部报告/JSONL/宿主/审计/配置归档]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/linux-results.tar.gz`），其中另有 8 次 pilot 与 1 次 trace 请求，分别标记，未混入 1000 样本。
- [OSv 全部报告/JSONL/宿主/审计/配置归档]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/osv-results.tar.gz`）。夹具 schema 为 osv-warm-start-benchmark-fixture/v1，cases=0 代表仅执行测量分支，不能当成又通过 23 项功能测试。
- [Linux 测量报告]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/linux-server/results/startup/report.json`）、[OSv 测量报告]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/osv-server/results/startup/report.json`）包含准确脚本/运行文件/模板/配置/宿主摘要，原始 JSONL SHA-256 已独立重算，全部 job/VM ID 唯一。
- [Linux 清理]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/linux-cleanup.log`）、[OSv 清理]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/osv-cleanup.log`）确认 VM/目录/cgroup 归零，临时 TLS/租户凭据删除，Linux units 删除。
- [定向测试]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/unit-tests-final.log`）、[文档审计]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/docs-check.log`）、[机器门禁]（历史附件已缺失，原路径：`../../results/2026-10-31-startup-benchmark/startup-gates.json`）分别保留。强制门禁继续失败，未将诊断数据登记为生产通过。

测量工具需要 Python 3.11+ 标准库和既有验证宿主工具，不增加发布应用的运行依赖。先用 rc37 离线包建立独立 `--isolate-network --tenant-pair --warm-pool` 夹具，确认准备命令成功后执行：

```sh
sudo python3 scripts/startup_benchmark.py --root /var/lib/osv-offline-validation-20261030-rc37perfnext \
  --package /path/to/osv-sandbox-2026.10.31-rc37-linux-amd64.test-signed.tar \
  --samples 1000 --warmup 5 --diagnostic
```

实际根名须符合工具的小写验证目录规则；结果目录拒绝覆盖。OSv 用 `scripts/e2e-osv-warm-pool.py --template TEMPLATE --harness HARNESS --root NEW_OSV_ROOT --benchmark-samples 1000 --benchmark-warmup 5`，外层 `sudo unshare -n`；脚本自身持有跨测试 flock 并负责最终清理。无 `--diagnostic` 的通用测量入口会在 production/doctor 不达标时拒绝发任务。原始候选与工具版本不同不得复用该批结果。
