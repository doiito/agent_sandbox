# 2026-10-30：rc13 `network=none` 真机隔离验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0002](../adr/0002-host-enforced-isolation.md) 和[实施前自评审及复核](../reviews/2026-10-30-network-none.md)，在 `validation-host` 的独立 `v25` fixture 安装已验签 x64 rc13 离线包（SHA-256 `a299db04841cfd3eac095272b0c6ee3a7905e5cefdec2dfa9bb27f9df872932b`）。API 与 launcher 使用 `PrivateNetwork=yes`，客户端从安装后的 Python SDK 加载，经 mTLS 与 bearer 提交真实 API→launcher→Firecracker KVM 任务。

真实 guest 回报只有 `lo` 接口、空 IPv4 与 IPv6 主路由；BusyBox `nc` applet 已在根盘和任务中确认存在。限时 TCP 连接分别对元数据地址 `169.254.169.254`、宿主 `validation-host` 和宿主同网段网关 `validation-gateway` 均失败。认证 API 的 `network=proxy` 与 `network=all` 请求均返回 `400 invalid_request`，拒绝前后没有任务目录或 cgroup。能力查询明确 `network_egress=false`，doctor 因宿主生产基线未就绪。

[原始报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/network-none-v25-rc13.json`） SHA-256 `f043beb5abb7507e2bcf872a3ef2440cda0d17c7ca97249db525727eb64e1b67`，与服务器报告一致；[测试脚本](../../scripts/e2e-network-none.py) SHA-256 `72c16b2c9f95de53ca08f9eba9ff7820eb4d10f5430b8844b0a5749923396c59`。`v25` 临时 unit、TLS 私钥、token 和配置均已清理，生产 unit 未启用。

这证明当前 Linux release 的无 NIC 默认模式和 API 拒绝策略；它不验收尚未实现的认证 egress proxy、OSv 生产模式或其他网络模式。
