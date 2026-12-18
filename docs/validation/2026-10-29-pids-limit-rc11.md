# 2026-10-29：rc11 真机 pids 限额实效

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0002](../adr/0002-host-enforced-isolation.md) 和[实施前自评审](../reviews/2026-10-29-pids-limit.md)，在指定服务器 `validation-host` 的新 `v16` 隔离 fixture 测试**同一 rc11 x64 测试签名包**。API 和 launcher 使用 `PrivateNetwork=yes`；故障脚本先确认真实 Firecracker 已进入专用任务 cgroup、`pids.max=64`，再将受控探针移入该叶子。探针进入叶子前阻塞，放行后最多尝试创建 70 个 `sleep` 子进程，结束时全部回收。它不触碰生产 unit 或宿主全局 pids 设置。

结果：成功创建 60 个子进程后，下一次创建返回 `EAGAIN`（errno 11）；`pids.current` 观察峰值 **64**，`pids.events max` 从 **0 增至 2**。注入期间原 VM 长任务仍在途，随后返回 `200 succeeded` 且协议有效；新任务也返回 `200 succeeded`。结束后任务目录与 cgroup 叶子均为空。原始报告 [`results/2026-10-29-offline-release/pids-limit-v16-rc11.json`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/pids-limit-v16-rc11.json`） SHA-256 `187141cfe67bb648003e8568107242be0307d243563f51ac8194c168898d8748`，故障脚本 `scripts/e2e-pids-limit.py` SHA-256 `a9c5b6987aaccada2e57d8451423fdc9c1eec28866dc84104b5645418a7f9996`。临时服务和测试 TLS/token/配置已清理，生产服务仍 inactive。

本结果证明所测候选和宿主上的 **pids** 限额实际生效，且本次故障后可以继续执行任务；它不证明 memory、CPU、IO、swap 的动态超限行为，也不证明并发跨租户噪声隔离。宿主 swap、正式签名和有效域名证书仍阻止生产 ready。
