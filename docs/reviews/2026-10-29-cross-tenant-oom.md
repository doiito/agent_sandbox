# 双租户并发 OOM 隔离自评审

日期：2026-10-29。依据 [ADR-0002](../adr/0002-host-enforced-isolation.md) 与 SEC-03。已有单任务 OOM 组杀及后续任务成功的[真机证据](../validation/2026-10-29-memory-limit-rc11.md)，但未在两个租户同时运行时观察故障边界。

| 风险 | 测试约束 |
|---|---|
| 两个任务实际上串行或使用同一身份，不能证明隔离。 | 新建独立 fixture，两个不同随机 token/租户，各自并发上限 1；全局并发 2、jailer 身份池 2。两个任务必须同时有真实 Firecracker PID，cgroup 叶子和 jail UID 不同。 |
| 故障注入触及另一个任务或宿主。 | 先将阻塞探针移入租户 A 的真实任务叶子，复核路径及 384 MiB 内存/零 swap/OOM 组杀配置；最多逐页触碰 512 MiB。租户 B 的真实 VM 与叶子在故障前后检查，额外宿主哨兵必须存活。 |
| 将单次调度运气当成广泛隔离保证。 | 只断言租户 B 在 A 触发 OOM 时仍在运行、最终成功，A 非成功；之后再启动一个新任务成功，两个叶子及目录全清空。结论仅覆盖此次并发内存故障，不扩展到长稳/所有资源组合。 |
| 测试凭据/进程残留。 | 用隔离 fixture 随机生成临时 token 和 TLS；无外网路由。结束后停止 unit、删除临时凭据/配置/cgroup，保留去敏报告。 |

实施：[`scripts/e2e-cross-tenant-oom.py`](../../scripts/e2e-cross-tenant-oom.py) 与 fixture 构造器的 `--tenant-pair` 选项。指定服务器的 `v21` 隔离 fixture 中，两个不同 token 的租户同时有真实 Firecracker 进程，分别属于 UID 230000/230001 和不同任务叶子；两叶子的内存、swap、OOM 组杀设置一致。A 的探针触碰 39 个 8 MiB 块后被 SIGKILL，A 的 `memory.events oom_kill` 增 3、`oom_group_kill` 增 1、任务 swap 峰值 0。B 的 VM 在 A 故障后仍在其叶子运行并最终成功；A 返回失败，后续新任务成功，宿主哨兵存活，无任务残留。原始报告和清理记录见[真机验收](../validation/2026-10-29-cross-tenant-oom-rc11.md)。此项不更改产品运行时或生产服务。
