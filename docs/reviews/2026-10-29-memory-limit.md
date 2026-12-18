# memory/swap cgroup 实效故障注入自评审

日期：2026-10-29。依据 [ADR-0002](../adr/0002-host-enforced-isolation.md) 与 SEC-03。已有 [CPU/pids 真机证据](../validation/2026-10-29-resource-limits-rc11.md)；当前仅读取过 `memory.max`、`memory.swap.max`、`memory.oom.group` 的配置值，尚未触发内核内存超限。

| 风险 | 测试约束 |
|---|---|
| 探针在宿主默认 cgroup 分配内存，影响其他服务。 | 新建独立 `osv-offline-validation-20261029-*` fixture；探针先阻塞，父进程验证 VM 的真实 cgroup 归属及 `memory.max=402653184`、`memory.swap.max=0`、`memory.oom.group=1` 后将探针 PID 移入叶子，复核 `/proc/<pid>/cgroup`，最后才放行分配。 |
| 配置错误时无限制占用宿主。 | 总分配上限 512 MiB，按 8 MiB 块逐页触碰；宿主先核实可用内存。若不发生 cgroup OOM 即测试失败并释放内存，不能继续加压。 |
| OOM 组杀波及无关进程或证据随叶子删除丢失。 | 启动叶子外的无关哨兵，OOM 后断言存活；提前打开并高频采样 `memory.events` 与 `memory.swap.current`，记录 `oom_kill` 增量和 swap 峰值；VM 结果须是非成功，后续新任务须成功，最终无残留。 |
| 测试脚本触碰生产服务或全局 swap。 | 只允许路径、配置、unit 均属于隔离 fixture；不运行 `swapoff`，不改宿主其他 cgroup；失败时保留诊断结果并安全清理子进程。 |

实施：[`scripts/e2e-memory-limit.py`](../../scripts/e2e-memory-limit.py)。在指定服务器的新 `v18` 隔离 fixture 中，对 rc11 x64 测试签名离线包执行了一次有界故障注入。探针进入任务叶子后触碰 39 个 8 MiB 块即被 SIGKILL；`memory.events` 中 `oom_kill` 增加 3、`oom_group_kill` 增加 1，`memory.swap.current` 峰值为 0。无关哨兵存活，原 VM 返回非成功，后续新 VM 成功，最终无工作目录或 cgroup 叶子残留。原始值、脚本摘要与清理记录见[真机验收](../validation/2026-10-29-memory-limit-rc11.md)。

结果判定：所测候选在该宿主上的 memory/swap 上限和 OOM 组杀实际生效。API 对这次宿主侧 VM 终止返回 HTTP 200、`state=failed`、`protocol_ok=false`；HTTP 200 表示任务结果已返回，`failed` 与现有宿主侧失败契约一致。未对该结果添加新的状态枚举，避免在缺乏完整错误契约与兼容回归时改变 API。该测试不替代长期压力、IO 或并发跨租户噪声验收。
