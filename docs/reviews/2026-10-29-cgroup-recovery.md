# 2026-10-29：cgroup 权威恢复实施前自评审

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0014](../adr/0014-cgroup-owned-recovery.md)，先审查危险路径，再修改清理代码。

| 发现 | 严重性 | 实施/测试约束 |
|---|---|---|
| 历史 PID 与进程组 ID 可能在检查后复用。 | 高 | 恢复期不得调用 `kill(pid)` 或 `kill(-pid)`；用专用 cgroup.kill，验证无关进程存活。 |
| 缺失 lease 时仍可能有 VM；只扫目录会漏 cgroup-only 残留。 | 高 | 分别扫描目录和合法叶子，注入缺 lease、独立叶子、无效名称。 |
| 清理失败被忽略，成功响应与实际残留不一致。 | 高 | 故障锁存，返回错误，doctor 不就绪；下一任务不能进入 backend。 |
| 对账过程中 cgroup.kill 不支持或失败。 | 高 | 保留现场并拒绝启动，不退回 PID 猜测性击杀。 |
| 断电使 lease 仅有 rename 而未落盘。 | 中 | 文件与目录 fsync；真机崩溃测试覆盖缺失 lease 的路径。 |

复核结果：定向 Go 测试与完整 CI 通过；指定服务器的真实 `cgroup.kill` 孤儿恢复测试通过，无关进程存活，cgroup/目录零残留；同一 rc10 x64 包完整 KVM API 28/28、14 台 VM、零残留。原始证据及签名包摘要见 [rc10 验收](../validation/2026-10-29-cgroup-recovery-rc10.md)。本轮未模拟真实 launcher 进程在每一个启动微时刻崩溃，也未完成长稳；LIFE-02 仍按局部完成记录。

## 真实 launcher 崩溃回归自评审

在上述直接对账测试后补充服务级故障注入。只允许以 `osv-offline-validation-20261029-*` 独立 fixture 为目标，先检查配置中的 `run_root` 与 cgroup 父目录与 fixture 一致、两 unit 均 active、无历史任务；等真实 VM 的 lease 和专用 cgroup 成员出现后，才向该 launcher 主 PID 发送 SIGKILL。重启前须观察到目录与叶子残留，重启后要求它们消失、无关宿主进程存活，并能从隔离 API 网络命名空间完成新任务。不能仅凭新任务成功判断恢复；如未观察到故障现场，则测试失败。该脚本不得操作生产 unit。

rc10 `v12` 首次执行确实留下了目录和 cgroup，重启清理成功，后续 VM 任务成功，但在途 API 请求返回 **400**。根因是 `LauncherClient.Run` 将 Unix RPC 的 EOF 原样返回，HTTP 层将未知错误归为请求无效。已将 RPC 传输/协议异常和缺失结果标为 `ErrUnavailable`，目标 HTTP 503；取消原因仍通过错误链保留。新增 launcher 连接断开回归，并要求下一轮真机故障 E2E 显式断言 503。首次原始结果见 [rc10 崩溃记录]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/launcher-crash-rc10.json`）。

rc11 复核：完整 CI、ARM64 QEMU 五项、指定服务器 28/28 KVM 与真实 launcher 崩溃回归均通过。在途请求为 **503**，重启后孤儿目录和 cgroup 清零，后续 VM 任务成功；[原始结果](../validation/2026-10-29-launcher-crash-rc11.md)记录摘要与生产门禁限制。其他启动微时刻的崩溃、长期压力仍需单独验证。

加强观察点后，相同 rc11 包在 `v14` 独立 fixture 再次通过故障注入；该次明确记录被清理成员为 `firecracker`，故障发生时 API 长任务仍在途，结果见上述 rc11 验收记录。
