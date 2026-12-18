# 2026-10-29：rc11 真机 CPU 与 pids 限额实效

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

接续 [pids 单项真机测试](2026-10-29-pids-limit-rc11.md)，在指定服务器 `validation-host` 的新 `v17` 隔离 fixture，使用同一 `2026.10.29-rc11` x64 测试签名包完成两项有界故障注入。故障脚本先确认真实 Firecracker 进程处于专用任务 cgroup，验证 `pids.max=64`、`cpu.max=100000 100000`；两种探针都在阻塞状态下由 root 移入叶子，确认实际 cgroup 归属后才放行。不调整生产 unit 或宿主全局资源设置。

| 动态检查 | 观测 |
|---|---|
| pids | 最多尝试创建 70 个子进程；成功 60 个后获 `EAGAIN`；`pids.current` 峰值 64，`pids.events max` 由 0 增至 2。 |
| CPU | 四个各运行约两秒的有界忙循环在该叶子内执行；`cpu.stat nr_throttled` 从 4 增至 32，`throttled_usec` 从 458465 增至 10845950。 |
| 生命周期 | 注入期间原 VM 任务仍在途，之后原任务和新任务均为 `200 succeeded`，协议检查通过；任务工作目录和 cgroup 叶子最终均为空。 |

[原始报告]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/resource-limits-v17-rc11.json`） SHA-256 `d33ae8f8b3259b39397b856441870596f4bda8ef390c44edb454febd1b030dc7`；[`scripts/e2e-resource-limits.py`](../../scripts/e2e-resource-limits.py) SHA-256 `973a1f844c951a31d827f421399e1fb6015d925185fe8c61b891f9a0d89b091c`。v16 单项脚本保留在 [`scripts/e2e-pids-limit.py`](../../scripts/e2e-pids-limit.py)，其摘要仍与 v16 记录一致。`v17` 临时 unit、TLS 私钥、token 和配置已清理，生产服务未启用。

本结果证明所测宿主上 **pids 拒绝**与 **CPU 配额节流**真实发生，并且本次故障后任务链路继续可用。它不证明 memory/swap/io 的动态超限行为、精确吞吐或并发跨租户噪声隔离；宿主 swap、正式签名和有效域名证书仍阻止生产 ready。
