# rc90 Linux warm pool 功能验收方案

在 validation-host 上，对 SHA256 `779822912e5b78c79ae45c19539241c411f33d440dadf5b75aa57007a67766ff` 的 rc90 x64 离线包执行一次原有 Linux pool 29 项检查及真实补池失败恢复。只使用当前生产 API、launcher、jailer 和 guest；不作为正式延迟样本。

继承 rc88 已验证的四个物理槽位配置，同时配套四个 jail 身份及 256 PID 预算；单 VM 64 PID、两个活跃名额、每租户一个活跃名额、CPU 2–5 / NUMA 0、CPU 配额和原工作负载保持。配置与原规范逐字段对比，仅更新当前包内附带的 OSv science 模板 kernel/image 摘要；这两个变更在独立 delta 文件中记录，Linux kernel/rootfs 摘要保持原值。

保留原 29 个具名检查及其判断，覆盖真实预启动、独占身份和 owner、只读输入、状态隔离、死 VM、取消、超时、API/launcher 崩溃、正常维护及关机清理。补池故障只对私有夹具 cgroup 设置有界 `pids.max=0`，使用 pidfd 确认原 ready VM 退出，按本次 boot ID、VM ID 和时间窗口关联内核拒绝日志，确认失败计数与退避后恢复原 PID 限制，再执行实际 warm 恢复任务。

远端任务绑定当前 17 个基础夹具所属的五个已完成任务、包摘要、工具及全部夹具源文件；单次提交，禁止重放。保存原始结果、审计、不可变任务 plan 和 invocation，独立核验后检查服务退出、无 VM/子 cgroup/引用、重复安装和临时凭据已清理。
