# Guest 远程推理实施前自评审

依据 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)，接续已通过的[双SDK/MCP组件结果](../validation/2026-11-07-inference-clients.md)。保留完整 API-04：两后端真实 guest、签名、离线部署和同候选 KVM 均未完成。

guest SDK 固定目标与通路，不接受 URL、token、task/tenant 或价格。root 的外层 grant 从已验证签名与租户策略生成，旧 profile 和未绑定 pristine VM 不得获得。策略摘要必须固定于 launcher，而非每次查询出口当前策略再授权，避免出口重启/轮换改变旧任务价格。与公开 HTTP 一致地在派发前检查，拒绝不产生账单消费。

Linux 原生回环代理和 OSv C ABI 采取相同有界 HTTP 语义；C ABI 允许负 errno、部分发送、超时和 EOF。Python 模块导入不能调用 C ABI 或网络，OSv 的隔离解释器须从固定 site-packages 加载。发送完请求不能 half-close；它会触发服务端 EOF 取消。模型请求不自动重试；结果丢失、超时和取消均保留调用 ID，bill 读取仍由 root 的不可变逻辑任务决定。

通用计量/JSON合约从主机 SDK 的规范实现生成并校验，实际生成文件保存在项目中；不通过运行时读源码、联网安装或从 /tmp 取依赖。先补模拟传输、真实本地代理、OSv C ABI 部分 I/O及换策略拒绝用例，再做实际 guest 镜像与签名。ARM 功能使用 QEMU，ARM KVM按用户范围免验；定向回归按输入变化扩大，完整候选前不重复全 CI/KVM。诊断完成和验收收尾继续回收已无用的展开产物。
