# 原子 warm 领取实施前自评审

日期：2026-10-31；依据 [ADR-0036](../adr/0036-atomic-warm-readiness-and-preparation.md)。此评审为实现前约束，尚无新候选功能或性能通过声明。

| 风险 | 级别 | 已检查依据与实现复核要求 |
|---|---|---|
| 把后台健康缓存当成当前 guest 就绪证明 | 高 | Rust Pristine 分支只接受一次 prepare，C osp_control 在 prepared!=0 时拒绝；前台必须拿到精确新绑定的 prepared ACK。host-only 验证不能交出 VM，测试必须证明 prepare 失败即销毁 |
| cached deadline 乐观、丢失单调时钟或缺省值被当有效 | 高 | 现有 fillOne/checkOne 使用 sent+remaining 并在 controlMu 下更新；领取在同一锁下读，取 owner deadline 最小值。零/过期/TTL+5s 边界需故障注入，禁止墙钟换算 |
| host/guest 已变更身份而仍沿旧 ready 领取 | 高 | 不删除当前 lease/PID/start ticks/cgroup/profile/签名校验；prepare 后再验证归属与 context。失配在发送租户输入前拒绝，准备后失配销毁 |
| ACK 丢失造成重复准备、跨 VM 重复执行或回池 | 高 | 仅 prepare 成功才提交 active；未知 ACK 直接终结本领取并销毁，不重发/不换 VM 继续。Linux exact nonce 与 OSv ACK/EOF 规则保留 |
| 准备或 fsync 期间取消导致迟到交付 | 高 | leaseStart 在 prepare 前；原独立 owner context、最终取消/死亡检查和用后销毁保留；测试覆盖取消与 ACK/active 提交竞争 |
| 为追求 2ms 减少 durable 准入或先释放资源 | 高 | 原 claiming/active lease 与 audit fsync 均不删除，清理确认后才释放预算，失败仍阻止准入 |
| 阶段定义变化被当成时延优化 | 高 | v2 显式区分 warm readiness/prepare 职责，总起止不变；对比总启动而非单段；v1 归档与原工具源码不覆盖 |
| 只做 Linux 轻量通过，破坏 OSv 或 session | 高 | 共用池变更必须一次完整 L1、同版两架构包与 ARM64 QEMU、Linux job/session、OSv 诊断池及所有权/崩溃回归；ARM64 KVM 按用户范围免验 |

源代码检查未发现需要修改 guest 协议的前置缺口；实施时需把 host 即时验证与完整 probe 明确拆分，避免 cold/boot/background 路径也被误改。测试未通过前保持实现未完成；实际性能结果不足时继续优化，不修改目标。

实现自检发现并修复一处租期边界：原先在 prepare 或 pool.claimed 持久化耗时超过用户 TTL 时，最终取消检查不足以独立阻止已过期句柄交付。现在在 prepare 后和最终交付前都按 leaseStart+TTL 检查，分别用真实延迟到 1s 租期之外的故障用例验证，未放宽 checkout timeout。另把 claiming lease 的 phase/request/tenant 与实例代次一并验证，并在 prepare 后复核；保留原 cgroup 检查与全部持久化。定向测试及一次完整本地 L1（含 Go race）已通过；同候选实机验收待执行。

rc39 指定服务器前 18 条功能断言通过，已杀 VM 领取随后返回 503，整批失败并完成清理；未继续性能批次或其他回归，旧候选/源码/结果保留。检查发现原 processMatchesLease 只比 start ticks，不能单独证明仍活着；同时 prepare 连接前失败与 payload 之后未知结果没有分类。修复前约束：单次 /proc stat 快照检查代次及 Z/X 状态，closed exited 拒绝；只有 backend 在 payload 写入尝试之前产生的专属未发送标记，才允许 warm 销毁成功后重选。请求取消、冷路径失败、任意写入尝试后的错误均不换 VM。真实 socket 测试区分 CONNECT 阻塞与 payload 后 ACK/EOF 丢失；未回收成功仍保留预算、不重选。修复后用新候选重新跑一次受影响 L1/双架构及 L2，不覆盖 rc39 失败。

修订自检：新增真实 zombie 子进程、已关闭 owner 通道、发送前 warm 重选/请求取消/拒绝策略/cold 不重试测试；Linux 和 OSv 的真实 Unix socket 分别验证 CONNECT 未完成时可标记未发送，而 payload 之后的结果/EOF 丢失不能带标记。一次完整 rc40 本地 L1（含 race）已通过。保留原死亡 VM KVM 场景不变，以新签名候选验证修复；rc39 失败不能被后续通过覆盖。

最终复核：[rc40](../validation/2026-10-31-atomic-warm-prepare-rc40.md) ARM64 QEMU 27/27、Linux KVM 池 29/29（原死亡 VM 场景不变）、OSv 池 25/25/冷路径 33/33、同包 SDK/job/session/隔离/停止和崩溃回归通过。两个后端各 128 次无跟踪任务全成功，总启动 p50=4.145/3.511ms；Linux readiness 仍有约 31ms 长尾，完整目标未达到。13 次跟踪领取经独立审计确认各一条前台控制连接；原停止尾行解析失败保留，补充审计不伪造耗时。四份夹具清理、149 个运行相关源码与制品绑定已核对，正式门禁继续失败，不把局部优化写成发布完成。
