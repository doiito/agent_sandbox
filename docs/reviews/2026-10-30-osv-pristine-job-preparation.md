# OSv pristine 准备实施前自评审

日期：2026-10-30；依据 [ADR-0033](../adr/0033-osv-pristine-job-preparation.md)。

| 风险 | 严重性 | 控制与验证 |
|---|---|---|
| 健康检查消耗唯一任务/误调用租户模块 | 高 | 独立 OSP1 magic，pristine 仅控制操作；执行必须经过不可变 prepare；大于 100 次 ping 后仍可执行的真机证据 |
| 旧 guest 被误判为支持预热 | 高 | 显式 boot flag、签名 pristine-v1 feature、revision/state/remaining 运行时证明；旧模板拒绝 |
| prepare ACK 丢失后换租户/重复准备 | 高 | 先固定绑定与租期，再应答；无 prepare 重试；任何后续控制帧或错误绑定终止 |
| prepared 后接收旧 OSJ1 绕过绑定 | 高 | 完整解析前校验 magic、ID/128 位 nonce；校验后仍按既有大小/参数/env/stdin规则解析 |
| 模块无限执行、慢连接延长预热寿命 | 高 | 单调硬截止与独立整机 watchdog，accept/读写有界；宿主 owner 另有独立截止 |
| 将 guest watchdog 当成恶意 OSv 模块的安全边界 | 高 | OSv 模块共享内核地址空间，可能修改 guest 状态；宿主固定 owner deadline 和强杀/cgroup 清理始终为权威，guest watchdog 只提供额外故障收尾 |
| 时钟失败、剩余时间下溢或 deadline 被放大 | 高 | 时间计算用有界无符号差值，时钟不可用拒绝，prepare 截止只缩短原始 boot deadline |
| OSv 提前关闭丢失 prepared 响应 | 高 | response→0xa5→shutdown/EOF，超时销毁；宿主验证 EOF，不重发 prepare |
| 不同 codec 的长度/保留位或 revision 漂移 | 高 | 固定布局、共享字节向量、Go 负例与 C sanitizer；真实 KVM 双向验证 |
| 复制调度器形成双重资源账本 | 高 | 本批只增加后端协议；后续接入共用 warm pool 和 vmInstance，不单独另建 manager |

实机发现并修复：Firecracker 固定追加的 Linux 尾参被 OSv 传入应用，r1 严格 argc 校验导致 agent 拒绝启动；r2 只识别完整、顺序一致的固定尾参，未知参数继续拒绝，增加 C sanitizer 正反例。r1 全套测试因启动失败超时，随后通过只运行 Manager 父测试初始化/清理（跳过 VM 子测试）确认启动对账回收残留；r2 使用 failfast，17 项真实 KVM 协议验收通过。

协议通过仍不开放 OSv pool；须接入共用调度并验收完整故障集。生产性能和快照门禁保持未通过。
