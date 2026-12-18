# 2026-10-29：OSv 跨进程故障与并发真机验收

按[设计及预实施评审](../reviews/2026-10-29-osv-fault-concurrency-plan.md)，在指定 `validation-host` x64 服务器上手动运行 `scripts/test-osv-cross-process.py --stress-jobs 128 --stress-concurrency 4`。沿用测试签名 OSv v2 模板、临时 mTLS、非 root API/root launcher、独立目录与 cgroup，并在路由表为空的网络命名空间中启动真实 Firecracker/jailer/KVM。此脚本的批量选项默认关闭，不进入每次 CI。

首次扩展运行验证了 API 强杀回收、重启恢复和 4 个 jail 身份并发，但脚本汇总短任务延迟时将 4 元组误写成 3 元组，退出 1；该次不能算完整通过。修正后重新执行同一候选，**16/16 用例通过**。强杀非 root API 时已观察到运行中 VM；launcher 保持存活，VMM PID 与任务目录在 5 秒窗口内消失，API 重启后的任务成功。4 个同时运行的 VM 在 `/proc` 中分别使用 UID/GID `220210`、`220211`、`220212`、`220213`，四个宿主期限任务均以 `timed_out` 收尾并释放资源。

之后 128 个真实 OSv 模块任务在并发 4 下完成，失败 0，批次墙钟 7992 ms。客户端观测延迟 p50 249 ms、p95 289 ms、p99 354 ms。这些是功能压力样本，不代表正式冷启动、容量或 10k+ 长稳基准。最终 `cleanup.fixture_absent=true`、`cleanup.cgroup_absent=true`，任务目录无残留。

原始结果 `results/2026-10-29-osv-cross-process/stress-result.json` 的 SHA-256 为 `4f5b0ba79120452c161d53113e06e48bd84f0f8d0c6dfbb371c19f563818d49e`。测试二进制 SHA-256 仍为 `82d0ea74c64794baef39e73e59e6919dad49165de3fd0974c221fa5efc970c39`，签名 manifest SHA-256 为 `4a6dff7e0b621f13381c71b6cc427af923a392f631d09308ad27d4dc1e3a8d29`。测试证书与 token 在 fixture 清理时删除；域名 TLS、正式签名、生产 OSv 门禁仍未验收。
