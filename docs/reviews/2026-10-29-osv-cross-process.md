# 2026-10-29：OSv 跨进程验收自评审

顺序：先形成 [ADR-0010](../adr/0010-osv-cross-process-preproduction.md)，检查配置、launcher、审计、mTLS 与既有真机 fixture；再实现诊断配置和验收入口；最后执行本地 CI 和指定服务器 E2E。验收数据见[本轮记录](../validation/2026-10-29-osv-cross-process.md)。

| 发现 | 级别 | 处理与复核 |
|---|---|---|
| OSv 生产门禁尚未满足压力、模板矩阵和独立评审，若为测试改动产品 CLI 会误开放。 | 高 | 仅在 `tests/` 新增验收二进制，显式拒绝 `production=true`；配置层继续拒绝生产 OSv。服务器拒启用例通过。 |
| 允许非生产签名模板时，缺少任一声明字段可能让验收降级。 | 中 | 非生产仅允许 OSv 后端声明完整 manifest/signature/public key/SBOM；缺字段单元测试拒绝。manager 验签与运行时有效期逻辑复用现有实现。 |
| 同机 root 用户可越过 socket 文件权限，必须依赖 peer UID 再校验。 | 中 | launcher 使用 `SO_PEERCRED` 限制 UID；真机 root peer 被拒，持久审计有 `peer.rejected`。 |
| 首轮脚本把拒绝连接的 `ECONNRESET` 当作测试错误。 | 低 | 将 EOF 和连接重置都判作拒绝，并同时要求审计事件出现；12/12 重跑通过。 |

剩余风险：验收入口与产品 CLI 的启动包装不同；诊断配置不执行生产目录信任及 orphan 恢复；未做多租户并发和持续压力；临时测试 CA、测试签名均不能代表正式生产凭据。继续保持 OSv 生产门禁关闭。
