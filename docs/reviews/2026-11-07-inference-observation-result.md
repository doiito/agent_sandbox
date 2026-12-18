# guest 推理观察通道组件结果自评审

对应 [ADR-0082](../adr/0082-guest-inference-observation-admission.md)及[验证记录](../validation/2026-11-07-inference-observation.md)。真实 KVM 的配额竞态已有稳定失败回归和组件修复，新包 KVM 尚未通过。

- 只有完整核对 root 身份、v7 grant 和策略摘要的连接进入新 transport 分流，旧 proxy 保留原准入。guest 无法凭内层字段取得观察权限。
- bill/policy 不消耗工作并发，但受全局/租户连接上限、速率和期限约束。普通 v7 egress 与模型 POST 仍取得同一工作配额；真实 UDS 满载下均拒绝新增出站和消费。
- 工作与 transport 分开释放，shutdown 仍在 audit/slot 释放后注销跟踪连接。慢头入口的租户/全局饱和、断开释放及再用已经测试。
- model busy 沿原 inference 错误通路生成规范 JSON；不创建 invocation、不预留预算。已发送模型超时的 unknown 预算继续保持，root close 仍取消/加入后持久关闭。
- 546 输入定向 race、真实客户端进程链路、vet、ARM 静态编译和同集合189项 QEMU 通过。没有放宽 SDK 帧检查、增加模型配额或自动重试 POST。
- 修改仅在宿主出口逻辑及测试，当前真实 guest 资产可复用；新候选必须重编宿主程序并重验完整离线与实际 KVM。当前结果不能关闭 API-04 或发布门禁。
