# 推理 SDK/MCP 实施后自评审

[实施前评审](2026-11-07-inference-sdk-mcp.md)的 ID、计量、取消和历史要求已通过[冻结组件验收](../validation/2026-11-07-inference-clients.md)。结果和异常保留发送前的 ID；POST 不自动重发，root/launcher/MCP 接收方共用绑定与计量验证。实际 mTLS 检查确认 Python 超时、Node AbortSignal、MCP 取消后预留不会被错误释放；模型满工作槽时 MCP 可通过观察通道查账。

JavaScript 不把金额转为 Number，跨语言测试使用超过安全整数上界的金额并核对总额。JSON 在能力查询前复制，禁止会静默改变请求的非有限数、自定义编码和遗漏值。SDK 的 payload 限定普通、安全数值 JSON；Go MCP 保留 RawMessage，不把模型 payload 解析为浮点金额。模型提供方凭据只由出口注入，SDK/MCP 不接收 URL 或凭据字段。

本段修复的计量不变量是“超限成功”不合法；原私有记录可在预留边界下允许多一个字节却标为成功，现 Go/双 SDK 均拒绝，正常响应与失败响应的计价规则不变。新共享接收校验器被实际 root/launcher/mTLS 路径调用，并覆盖错误 nonce、owner、调用 ID、金额和结果丢失。

对验证问题按依赖复验：受限环境的 shutdown 阻断只补 Python 宿主回归；socket 就绪窗口只改 sandbox 测试夹具，重新检查受影响层。未修改产品以绕过权限检查，未减少用例或更改限额，也未重复整套 CI/KVM。失败日志与两个输入快照留存，完成的展开验证文件已及时回收。

API-04 仍开放。下一段必须接 Linux/OSv guest `remote_infer`、guest 外层策略摘要及签名 v7、运行时清单/双架构离线包，再完成真实 ARM 包 QEMU 与 x64 同候选冷/暖 KVM。当前旧签名模板仍不能获得推理能力。本次没有生产 API main daemon 或真实 VM 证据，不据此宣称正式发布；原性能、内存与长稳门禁继续执行。
