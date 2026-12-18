# 2026-10-29：rc11 真机 IO 读取限额实效

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

在指定服务器 `validation-host` 的独立 `v20` fixture 中，使用 SHA-256 为 `2bedd3c69bdd18c299e79d815f25e09d315b553a1998e7e44dd86ca46ca1f1cb` 的 `2026.10.29-rc11` x64 测试签名离线包。fixture 仅将自身配置的 `io_read_bps` 设为 1 MiB/s，原有写入配额为 50 MiB/s；`/var/lib` ext4 分区 `8:2` 的父块设备为 `8:0`。

任务开始前在叶子外向 fixture 自有文件实际写入并同步 8 MiB。真实 Firecracker 进程进入任务叶子后，确认 `io.max` 为 `8:0 rbps=1048576 wbps=52428800 riops=max wiops=max`。阻塞的探针移入同一叶子并复核归属后，以页对齐缓冲区 O_DIRECT 读取这 8 MiB。读取耗时 8.002 秒，叶子 `io.stat 8:0 rbytes` 从 16,384 增至 8,404,992，增量 8,388,608 字节。原任务和后续新任务都返回 HTTP 200、`state=succeeded`、`protocol_ok=true`；最终工作目录和 cgroup 叶子均为空。

[原始报告]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/io-read-limit-v20-rc11.json`） SHA-256 `d1c8c488507b76a66d7d222a13997386002b4086ada7d13a8ac46cfa6ce05881`；[故障脚本](../../scripts/e2e-io-read-limit.py) SHA-256 `7273afb36887e7d10d197ce5001fe7151caf569da6c850732643e462bb744643`。`v20` 临时 unit 已停止，临时 TLS 私钥、token、配置和 cgroup 父目录已清理；生产 unit 未启用。

这次测试证明所测宿主上的单任务 IO **读取**节流。结合[写入验收](2026-10-29-io-limit-rc11.md)，rc11 在该宿主上的双向 IO 限额均有动态证据；并发跨租户噪声、长稳、全局 swap 基线、正式签名和有效域名证书仍未通过生产门槛。
