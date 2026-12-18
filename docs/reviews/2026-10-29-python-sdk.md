# Python 客户端实施前自评审

日期：2026-10-29 开始、2026-10-30 复核。依据 [ADR-0015](../adr/0015-python-client-contract.md)，目标是零第三方运行依赖的原生客户端。实现位于 [`sdk/python/`](../../sdk/python/README.md)，真机与双架构结果见[rc12 验收](../validation/2026-10-30-python-sdk-rc12.md)。

| 风险 | 约束与验收 |
|---|---|
| TLS 验证被关闭、凭据进入错误或日志。 | 构造时只接受 HTTPS、加载 CA 和客户端证书/私钥；不提供 insecure 参数；异常只含状态、code 与服务端有界错误，不含 Authorization 或本地私钥。真机用短期测试 CA 完成 mTLS。 |
| 模板切换时请求执行在错误制品上。 | 默认能力查询后绑定 v2 的 backend/manifest 摘要；构造错误摘要应返回 409 类型化异常，无 VM 启动，不自动重试或回退 v1。 |
| HTTP 200 被当作 guest 成功。 | 返回包含 `state` 和 `protocol_ok` 的结构化任务结果；OOM/guest_error 等状态不折叠为成功。 |
| 无界错误体、非法 JSON 或输入文件造成客户端内存问题。 | 限制请求体和响应体；输入文件 bytes 明确 base64，限制数量/总字节/干净相对路径；异常响应亦有大小上限，非法 JSON/协议结构返回类型化协议错误。 |
| 单元 mock 掩盖实际 API/launcher/VM 路径。 | 除定向解析/拒绝测试外，在指定服务器独立无路由 fixture 通过真实 mTLS API→launcher→KVM VM 验证能力、成功任务、过期模板 409 和非 ready doctor；不重复完整 rc11 KVM 矩阵。 |
| 客户端源码未被离线包签名，或新增目录在原子安装时未同步。 | 扩充 release allowlist，仅允许固定 SDK 源码/说明路径；release manifest 逐文件签名，Linux SBOM 记录源码 SHA-256；安装同步新增目录。用本地打包/篡改测试和双架构候选验证。 |

复核：8 项本地契约测试、完整 CI 同等检查通过。真机用安装后的 rc12 SDK 通过 mTLS、输入文件、错误模板 409、错误 bearer 401；ARM64 QEMU 安装后 SDK 摘要核对通过。发现客户端最初尚未加入 release allowlist/SBOM，已将其纳入签名文件清单和 Linux SBOM，并检查双架构摘要。`production=true` 的 OSv 门禁、E2B 兼容和 TypeScript SDK 不在本项验收范围，需求矩阵保持未完成。
