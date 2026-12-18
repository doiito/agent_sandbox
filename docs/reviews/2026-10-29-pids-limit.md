# pids cgroup 实效故障注入自评审

日期：2026-10-29。设计依据 [ADR-0002](../adr/0002-host-enforced-isolation.md)，需求 SEC-03、LIFE-02、QA-02。现有真机 E2E 读取了 `pids.max=64`，但尚未证明内核会在超限时拒绝创建进程。

| 风险 | 处理约束 |
|---|---|
| 探针在进入 cgroup 前创建大量进程，影响共享宿主。 | 探针先等待父进程通知；父进程验证独立 fixture 的配置及运行中 VM，再将探针 PID 写入该任务的 `cgroup.procs`，确认实际归属后才放行。最多尝试 70 个 `sleep` 子进程。 |
| 超限后子进程遗留或 VM 被误伤。 | 探针总是终止并回收所有子进程；检查 `pids.events max` 增量和 `pids.current` 峰值不超过 64；原 VM 任务应成功完成，随后新任务也应成功，最后目录/cgroup/进程零残留。 |
| 故障测试触碰生产服务。 | 仅允许新建的 `osv-offline-validation-20261029-*` fixture，核对 `run_root` 和 cgroup 父目录均在该 fixture 内；不调整生产 unit 或共享宿主的全局设置。 |

复核：`scripts/e2e-pids-limit.py` 先本地语法检查，再用 rc11 x64 包在指定服务器独立 `v16` fixture 执行。探针进入正确的任务 cgroup 后，70 次上限内创建 60 个子进程即收到 `EAGAIN`；`pids.events max` 增 2，`pids.current` 峰值为 64；原任务和后续任务均成功，最后目录/cgroup 零残留。原始摘要及范围见[真机记录](../validation/2026-10-29-pids-limit-rc11.md)。该测试只证明 pids 限额在所测宿主和候选上生效，不替代 memory、CPU、IO、swap 限额的动态故障验证或并发跨租户噪声测试。

## CPU 配额测试设计与自评审

在下一独立 fixture 用同一包补充 CPU 实效，不修改运行时。先核对运行中 VM 所在叶子的 `cpu.max=100000 100000`，再将等待通知的探针移入该叶子；探针只创建四个定时两秒的 CPU 忙循环进程。读取执行前后的 `cpu.stat`，要求 `nr_throttled` 和 `throttled_usec` 均增加，同时要求原 VM 任务与后续任务成功、最终无残留。探针进 cgroup 前不得启动工作进程；避免把宿主其他负载的节流或配置文本误算为本任务实际限速。该测试不会证明跨租户并发性能或长期噪声隔离。执行结果如下。

复核：同一 rc11 包在指定服务器独立 `v17` fixture 运行，pids 再次于 64 的峰值处拒绝；四个 CPU worker 使 `nr_throttled` 增 28、`throttled_usec` 增 10387485。原任务和后续任务均成功，最终零任务资源残留。原始报告与脚本摘要见[资源限额真机记录](../validation/2026-10-29-resource-limits-rc11.md)。保留独立 v16 pids 脚本的原始字节，避免历史证据中的脚本摘要失效。
