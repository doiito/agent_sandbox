# 2026-10-29：rc11 真机 memory/swap 限额故障注入

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

在指定服务器 `validation-host` 的独立 `v18` fixture，用 `2026.10.29-rc11` x64 测试签名离线包执行有界故障注入。先确认真实 Firecracker 进程处于专用任务 cgroup，再检查 `memory.max=402653184`、`memory.swap.max=0`、`memory.oom.group=1`。分配探针被阻塞并移入同一叶子，复核其 cgroup 归属后才逐页触碰内存；上限为 512 MiB。测试未关闭宿主全局 swap，也未修改生产服务。

| 动态检查 | 观测 |
|---|---|
| 内存和 OOM 组杀 | 探针触碰 39 个 8 MiB 块后被 SIGKILL；`memory.events oom` 从 0 增至 1、`oom_kill` 从 0 增至 3、`oom_group_kill` 从 0 增至 1。 |
| Swap | 任务叶子的 `memory.swap.current` 采样峰值为 0，符合 `memory.swap.max=0`。宿主全局 swap 仍启用。 |
| 故障隔离和恢复 | 叶子外哨兵存活。原 VM 任务返回 HTTP 200、`state=failed`、`protocol_ok=false`；后续 VM 任务返回 HTTP 200、`state=succeeded`、`protocol_ok=true`。两个任务结束后工作目录和 cgroup 叶子均为空。 |

[原始报告]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/memory-limit-v18-rc11.json`） SHA-256 `16507495c7e433234ffd63a38220c96021b54dea14a02c662b3a757af342e9ac`；[故障脚本](../../scripts/e2e-memory-limit.py) SHA-256 `9e07faa5c927fe3315b0ca5eade66c04f397da846dfbc166391ecfbb0228f16f`。`v18` 临时 unit 已停止，临时 TLS 私钥、token、配置与 cgroup 父目录已清理；生产 unit 未启用。

此证据证明所测宿主上的任务内存超限由内核执行 OOM 组杀，且任务 swap 未被使用。`failed` 是现有宿主侧失败状态，并未细分 OOM 原因。该次有界注入不证明 IO 限额、并发租户噪声隔离或长稳；宿主全局 swap、正式签名和有效域名证书仍阻止生产 ready。
