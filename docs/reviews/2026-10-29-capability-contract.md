# 2026-10-29：能力契约自评审

先定 [ADR-0011](../adr/0011-capability-discovery.md)，再实现 manager→launcher RPC→租户 API；验收见[本轮记录](../validation/2026-10-29-capability-contract.md)。

| 发现 | 级别 | 处理与复核 |
|---|---|---|
| API 直接用本地配置生成报告可能与 root launcher 当前签名模板不一致。 | 高 | manager 从已验签 manifest 的原始字节保存摘要，launcher RPC 返回权威报告；进程集成和指定服务器查询均通过。 |
| 所有租户看到完整模块列表会暴露其他租户可用入口。 | 中 | API 在认证后与租户 allowlist 求交集；匿名请求 401，单元测试确认隐藏其他入口。 |
| 把 OSv 当作通用 Linux、把未交付功能默认为可用。 | 中 | 明确 `workload=osv-native-module` 与 `linux-process`，未实现能力返回 false；双 backend 单元测试、OSv 真机查询通过。 |
| 报告可能在模板过期后仍显示签名已认证。 | 低 | `artifact_authenticated` 只描述启动时已验签的静态来源；实时准入由现有有效期门禁和 `/readyz`、doctor 判定。文档明确区分。 |

后续 [ADR-0012](../adr/0012-explicit-template-selection.md) 已加入单模板 `/v2/jobs` 显式选择；多模板路由和 SDK/MCP 版本契约仍待实现。本轮未开放 OSv 生产门禁。
