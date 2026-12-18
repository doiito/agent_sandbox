# Guest 推理组件结果自评审

对应 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)及[验证记录](../validation/2026-11-07-guest-inference.md)。此处只关闭共享 guest SDK/外层策略组件段，不关闭 API-04 或签名/发布门禁。

- guest 无权限选择 URL、身份、凭据和价格。Linux 固定回环与 OSv 延迟检测 ABI 使用同一 reserved 路由；import 不产生 vsock/网络调用。OSv uname 报 Linux 已在当前上游实现核对，不作为平台选择器。
- 规范 JSON、金额、回执、账单与策略校验从主机 SDK 生成；主机策略解析只抽出独立文档校验，保留原 owner 能力检查。双 SDK 回归和实际 mTLS 链路通过。
- root 外层摘要与启动策略绑定。策略变化、错误摘要和内层伪造均有拒绝/不消费证据；旧 profile 的普通代理回归通过。ledger/intent 格式保持原合同，撤权关闭及历史仍可用。
- Python OSv C ABI 按实际原型处理负 errno 与部分读写；真实 ctypes/shared C shim 和 ARM ctypes 检查通过。shim 不是 OSv 驱动，不能证明 OSv VM 内动态符号、模块路径或签名镜像已接通。
- 输入闭包复核发现原 253 项列表未单列 shim include 的 `vsock.h`；已将头文件与补充驱动纳入 255 项绑定，再单独重跑实际 ctypes/TLS 链路 12 组。头文件副本、编译器版本与摘要均保留，未重复其它回归。
- 原始大 JSON 的实际 guest 帧没有发生 r1 假设的转义膨胀；已撤销预算变更，最终传输上限未扩大。最大正文、ID、调用数及持久账单仍有实际链路检查。
- r2 quota 断言与 deferred release 无先后约束；r3 改为严格有界 drain。native/ARM 同一 133 个推理用例通过，无产品配额变更。
- CI 已接入合约生成检查及两组 guest 单元项；这些命令及受影响定向 race、真实进程、ARM 检查已运行。完整 CI 与同包 E2E 留到 v7 实际镜像完成后集中执行。
- QEMU 内模型/账单服务器是夹具，宿主链路的 VM owner/桥接也为明确构造；不能升级成真实 Firecracker/OSv 签名能力或发布证明。库仍在 assets，验证副本归档核验并检查宿主引用后清理。

后续必须完成签名 v7 的实际 SDK 文件合同、Linux/OSv 镜像/来源/SBOM、双架构离线包、实际工作区脚本与任务账单、cold/warm owner 及同候选 x64 KVM。原性能、内存与长稳要求保持开放。
