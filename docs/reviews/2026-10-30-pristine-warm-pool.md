# pristine VM warm pool 实施前自评审

日期：2026-10-30；依据 [ADR-0029](../adr/0029-pristine-warm-pool-and-startup-gates.md)。

| 风险 | 严重性 | 控制和验收 |
|---|---|---|
| 用后 VM 回池泄漏租户状态 | 高 | pristine 只领取一次，任务/session 结束销毁；跨租户内存、文件、环境标记及快照污染攻击 |
| 领取取消或并发关闭导致无主 VM/重复分配 | 高 | 所有权状态机、原子转移、单一 cleanup、lease/cgroup 对账；故障注入和 race 测试 |
| 预热挤占生产任务或隐瞒资源使用 | 高 | 所有 pool/booting/checked-out 资源计入真实预算；补池限速、内存压力退让和容量报告 |
| 前台回收 idle 后被 refill 抢走槽位 | 高 | 统一调度器先登记 demand，再回收和预留；有等待 demand 时抑制 refill，测试高竞争下前台可取得槽位 |
| 模板过期/切换或规格不符时误发旧 VM | 高 | 完整池键与签名窗口二次检查，过期隔离销毁；分 backend/template 不静默替换 |
| 预热后无法安全注入 input 或重置 workspace | 高 | 新的有界准备握手并冻结 input，禁止宿主直接修改已挂载 block；真实只读与残留用例 |
| 快照复制随机状态和 vsock 身份 | 高 | pristine-only、恢复重注入熵/身份/时钟及通道校验，独立恢复门禁 |
| 把领取队列耗时包装成首次可执行耗时 | 高 | launcher 准入后到 guest 确认可执行的区间；队列、解释器、mTLS/API 与执行分别记录；原始样本审计 |
| 健康 ping 与 prepare 并发破坏一次领取 | 高 | 实例共用唯一操作归属；移出 ready 后在锁外检查/准备，失败不可重新入队 |

先完成设计、状态机与资源预算实现，再做定向测试和真实 KVM；性能测量按候选批次执行，不放进每次快速 CI。

## 实现批次一：资源账本

先将现有 cold job/session 接入同一账本，分别限制 active 数、真实实例数、guest+VMM 内存预留、vCPU 和 pids，并原子分配 jail identity。`vm_capacity` 为管理员配置，默认保持现有最大并发可容纳的容量；定义独立物理预算后不能再阻塞等待 identity channel。清理失败保留物理/active 预留并封闭后续准入，不能在 cgroup 或 VMM 尚存活时归还身份。重点复核并发预留、池式物理预留后领取 active 不重复计费、内存/CPU/pids 各自超额拒绝、幂等释放及失败后的记账。

批次一结果：cold job/session 已接入账本，修正旧 job 清理失败后仍归还身份/并发槽的问题；并发/race、ARM64 QEMU 和指定服务器共享预算 KVM 用例通过，证据见 [rc28 验收](../validation/2026-10-30-vm-capacity-rc28.md)。此结果只验证资源基础；pristine VM 的状态机、补池、健康、准备与领取流程仍待实现和独立验收。


## 实现批次二：guest 准备协议

[ADR-0030](../adr/0030-pristine-guest-preparation.md) 与独立[自评审](2026-10-30-pristine-guest-preparation.md)完成后实现 v3 协议；[rc29](../validation/2026-10-30-pristine-preparation-rc29.md) 已通过 x64 KVM 7 组协议用例、ARM64 QEMU 21 项和同候选 API/SDK 回归。后续仍需 VMInstance 单一所有权、受控补池、健康/模板淘汰和领取事务，并将协议失败/ACK 丢失接入同一销毁路径。启动性能门禁继续失败。
