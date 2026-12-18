# 推理离线候选实施前自评审

接续 [v7 实际镜像](../validation/2026-11-07-inference-v7-images.md)，执行 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md) 的完整离线包与真实 guest 门禁。

发行构建增加显式 `RELEASE_INFERENCE=1`，要求启用受控 guest proxy、Linux code 模板及明确选择的 v7 资产；附带 OSv 时同样明确选择其 v7 资产。基础 shell 模板保持其原签名合同。外层签名覆盖模板文件、去敏配置示例和 SDK/运维入口，主 BOM 绑定所有子 BOM；目标机无需安装构建或验证助手。

隔离 KVM 夹具使用真实非 root 出口服务、持久私有 ledger 和仅本地 TLS 模型。凭据只在该出口服务与模型夹具读取，不注入 guest 或 API。按模板分别验证 Linux Python/Node 工作区脚本、主机双 SDK/MCP、OSv Python C ABI、任务/会话账单、已知 ID 不重放、并发预算、取消保留、结束关闭与离线归档。cold/warm 分开观察实际启动模式和物理 VM/逻辑 task，不用构造 owner 或协议 shim 代替真实 VM。

价格或端点策略变化只重启出口后，旧 launcher grant 必须拒绝且不新增模型调用；已关闭历史仍可查询。tenant B 无消费授权且不能查询 A 账单。ARM 使用实际新包在无网卡 QEMU 验签/安装/运行，KVM 按用户决定不设 ARM 前置。

候选冻结后集中运行完整 CI 和相关 E2E；夹具脚本问题保留失败证据，未变产品和已经通过的同包项按摘要复用。新的实际 guest 失败需要修复产品并按影响扩大回归。性能、64 MiB、allocator A/B 和长稳保持原门禁。失败诊断后及候选替换后及时归档和清理展开副本，当前真实依赖与有效基线保留。
