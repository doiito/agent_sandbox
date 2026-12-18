# 2026-10-29：rc11 双租户并发 OOM 隔离

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

在指定服务器 `validation-host` 的独立 `v21` fixture 中，使用 SHA-256 为 `2bedd3c69bdd18c299e79d815f25e09d315b553a1998e7e44dd86ca46ca1f1cb` 的 rc11 x64 测试签名离线包。两个随机临时 token 对应不同租户，各自并发上限 1；全局并发与 jail 身份池均为 2。两台真实 Firecracker VM 同时运行，位于不同任务 cgroup，UID 分别为 230000、230001。两叶子均显示 `memory.max=402653184`、`memory.swap.max=0`、`memory.oom.group=1`。

将阻塞的 512 MiB 上限探针移入租户 A 的任务叶子，复核归属后才逐页分配。探针触碰 39 个 8 MiB 块后被 SIGKILL；A 的 `memory.events oom` 增 1、`oom_kill` 增 3、`oom_group_kill` 增 1，swap 采样峰值为 0。租户 A 的任务返回 HTTP 200、`state=failed`、`protocol_ok=false`。故障后租户 B 的 VM 仍在自身叶子运行，并最终返回 HTTP 200、`state=succeeded`、`protocol_ok=true`；后续新任务也成功。叶子外的宿主哨兵存活，最终无任务工作目录或 cgroup 叶子残留。

[原始报告]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/cross-tenant-oom-v21-rc11.json`） SHA-256 `98803068aea12cf589b387c9f8ce2ef3d81729dde8e2d35b9e2607c8128d6fb4`；[故障脚本](../../scripts/e2e-cross-tenant-oom.py) SHA-256 `9db8899a4ea690b4b1875c725681cf943c19b01e7177a3aaad3fbfe21b1c40f4`。`v21` 临时 unit 已停止，临时 TLS 私钥、双 token、配置与 cgroup 父目录已清理；生产 unit 未启用。

该结果证明**此次并发内存超限没有终止另一个租户的 VM**。它不证明所有资源组合、恶意跨租户攻击、长期噪声隔离或生产 ready。宿主全局 swap、正式签名和有效域名证书仍未满足生产门槛。
