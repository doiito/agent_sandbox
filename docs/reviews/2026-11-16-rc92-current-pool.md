# rc92 当前包 VM pool 回归复核

在同包 21 个功能夹具、完整 CI、x64 非 root 安装和 ARM 无网卡 65 组通过后，重新绑定 Linux/OSv pool 基础回归及当前候选摘要。保留 rc90 的 29 项 Linux 检查、真实 pids 拒绝/补给恢复，以及 24 项 OSv 检查与新增只读输入检查；原签名轮转、空池策略、过期、补给可用性和四路正式启动另行跟踪，不由基础回归代替。

资源与测量方案保持：非 root API/root launcher、无 NIC、隔离网络命名空间、既有 UID/物理容量/cgroup 预算、CPU2–5/NUMA0 放置和普通 production doctor。Linux 基础回归采用既有四槽 headroom。配置差异只允许当前包镜像 SHA256、版本/私有路径与相应 manifest 身份；scratch、工作负载、超时和 warm 5/9/13 ms 门槛不因归档功能调整。96 MiB scratch 仅用于独立归档边界夹具。

故障操作只作用于测试组，必须在 finally 恢复控制项；任务一次提交、原 InvocationID 连续观察，失败不得重放。收集后独立验证服务 PID、cgroup、owner 锁、宿主引用和安装/凭据回收。基础回归本身不提供新的启动性能结论，不改变 40 项需求分母；K8s、ARM KVM 和过期域名证书继续按用户决定延期。

当前包修复了 Linux v8 的 HTTP 推理、端口和 preview 能力判定；签名与 HTTP 共用版本规则，OSv v8 仍拒绝。两类 pool 都使用同一 rc92 包，旧 rc90 验收只保留历史含义。
