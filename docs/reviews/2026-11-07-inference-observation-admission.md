# guest 推理观察准入实施前自评审

依据 [ADR-0082](../adr/0082-guest-inference-observation-admission.md)处理真实 KVM 的查账失败。拒绝通过增加租户配额、放宽 SDK HTTP 帧检查或自动重放模型请求掩盖问题。

- root upgrade 的身份、签名能力和策略摘要仍在任何分流前校验；guest 内层字段不能声明观察权限。
- 观察入口保持全局/租户连接上限、速率、期限、审计和 shutdown 加入；模型满载时有独立余量，不能变成无限读头或普通 egress 绕过。
- bill/policy 不取得模型工作槽；invoke 与普通 fetch/CONNECT 继续使用原全局/租户配额，工作 token 只计算一次。预算和持久化仍先于出站，busy 不创建调用记录。
- 失败响应保持规范 inference JSON 与确定长度； SDK 保持严格边界、已知 ID 和单次 POST。
- 新增真实 UDS 并发回归先证明旧实现失败，再修复与测试。旧 proxy、取消/关闭和断线回归按影响扩大；不因宿主出口修复重建字节未变的 guest SDK 镜像。
- rc76 的 CI/ARM 结果仅属于原包，KVM 未通过；修复后的新候选必须重验，不能冒充同包通过。诊断完成后继续清理验证副本并保留必要程序/日志。
