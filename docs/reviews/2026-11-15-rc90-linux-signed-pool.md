# rc90 Linux pool 签名与空池场景

使用当前 rc90 x64 包，对 Linux 验证同 profile 真正耗尽后 cold 回退、签名代际 A/B 切换、真实 UTC 签名到期。每个场景独立绑定不可变输入、任务 ID 和私有 cgroup，只提交一次；保留全部原始结果，独立检查清理。

A/B ext4 来自已验证的只增加 `/etc/osv-pool-generation` 标记的磁盘。使用前确认其原 kernel/rootfs 与 rc90 对应字节摘要完全相同，再使用 rc90 SBOM 更新派生 rootfs 和标记、重新签名并通过实际 Go artifact verifier 与 CycloneDX schema。复用磁盘字节不会复用旧候选功能结果；实际 API、launcher、guest 和验收均重新执行。测试密钥留在项目目录，不向服务器传输。

保留四物理槽位、配套四身份/256 PID 与单 VM 64 PID、CPU 2–5 / NUMA 0。空池使用两个实际活跃 session 消耗原 ready VM，在初始 refill token 窗口内验证第三请求真正走 empty cold；原 session 应继续工作。

代际切换采用支持的 stop/config-replace/start，先通过 A session 读取 A，再验证原 active/idle VM 均退出、旧 session 404、旧 digest 409 且无新 claim，随后在已知新的预启动 VM 读取 B。到期签名在交付前现签 180 秒，加载与准入时检查有效窗口；已经准入的真实任务跨到期完成，新任务 503，idle 以 template_invalid 清理，active owner 存活且最终所有预算归零。测试不更改系统时钟，不声称热重载，不纳入正式性能样本。
