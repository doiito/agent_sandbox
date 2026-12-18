# 单次持久领取实施前自评审

日期：2026-11-11；[ADR-0091](../adr/0091-single-durable-pristine-checkout.md)。结论：允许实现并定向验证；性能与最终验收尚未证明。

| 发现 | 处理与复核要求 |
| --- | --- |
| ADR-0036 明确要求 claiming 单独持久化 | 新 ADR 明确替代这一步，不能暗改旧文档或把阶段挪出计时。最终 active 文件/目录 fsync 及审计仍在交付前完成。 |
| 磁盘 ready 可能已接受 guest prepare | 启动恢复始终销毁所有孤儿，不按 phase 恢复。以准备后磁盘仍为 ready 的场景验证 cgroup 清理；缺失/清理失败继续拒绝启动。 |
| 内存 claim 替代了磁盘 request/tenant | 必须记录独占 claim 的 request/tenant 与完整旧 lease，并在准备前后精确比较；不能只检查 PID 或信任最近健康快照。 |
| ready 出队与 claim 创建存在状态边界 | controlMu 保持跨检查、prepare、提交；bootMu 协调 Destroy；claim 字段和状态用现有 mu 保护，不增加异步写入或全局锁。 |
| prepare 后 active 提交失败 | 真实文件创建失败注入，确认 ACK 不等于交付，销毁并回收预算，不重试已开始的准备。 |
| 取消、死亡或 PID 重用发生在提交附近 | 保留原代次、cgroup、context 与最终检查；在提交前再次核对旧 lease，不能通过重新读取无关 PID 生成新归属。 |
| 冷路线与热路线初始持久 phase 不同 | cold 只允许原 booting，warm 只允许原 ready，均要求旧 request/tenant 为空。最终都仅提交 active。 |
| 小样本或跟踪干扰被误称门禁通过 | 诊断与正式结果分开。正常目录上的持久提交、guest ACK、审计和完整路径起止保持；正式样本、宿主与性能门禁不放宽。 |
| 高成本测试与磁盘 | 定向故障/race 在前，收益验证后才冻结完整新包；真实依赖留在项目，已用完的验证副本按引用检查清理。 |

已检查 `lease.go` 的独占恢复顺序、`vmInstance` 的 owner/清理锁、prepare 前后检查与精确 ACK、代理绑定及最后持久审计顺序。本轮先补充定向检查并记录旧行为，然后实现；不把尚未运行的测试或性能视为完成。
