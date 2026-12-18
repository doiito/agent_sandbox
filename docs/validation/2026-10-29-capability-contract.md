# 2026-10-29：能力查询契约验收

依照 [ADR-0011](../adr/0011-capability-discovery.md)，新增需要 bearer 的 `GET /v1/capabilities`。报告由 manager 生成，生产路径经 root launcher 的 Unix RPC 返回，API 只按认证租户过滤入口。明确 backend、工作负载、诊断/生产阶段、guest 结果协议、已验签 manifest 的 SHA-256、实际支持方法与限制；未交付能力为 `false`。它不代替 `/readyz` 的动态健康判断。

单元测试验证 OSv 与 Linux 差异、租户入口过滤、匿名 401、manifest 摘要等于签名原始字节 SHA-256，及 launcher RPC 往返。完整 `bash scripts/verify.sh ci` 通过，包括 Go test/vet/race、Rust test/clippy/release build、文档和来源检查。

在指定 `validation-host` x64 服务器的无路由网络命名空间内，更新后的独立 root launcher 与非 root mTLS API 使用已签名 OSv v2 模板，真实 KVM 诊断验收 **14/14 通过**。能力响应中的 backend 为 `firecracker-osv`、工作负载为 `osv-native-module`、stage 为 `diagnostic`，manifest SHA-256 与签名原始文件一致；`input_files`、`network_egress`、`snapshots` 为 `false`，错误 token 查询返回 401。其余既有任务/拒绝/清理用例仍通过，fixture 目录和 cgroup 均清理。

| 证据 | SHA-256 |
|---|---|
| 验收二进制 | `df7643ce8cb94068ef0e80e1fad1be03fb19ed01eb7ecbd2315235c6fdcd50a2` |
| 签名 OSv manifest | `4a6dff7e0b621f13381c71b6cc427af923a392f631d09308ad27d4dc1e3a8d29` |
| `results/2026-10-29-osv-cross-process/capabilities-result.json` | `8971ec8bdecce75aaa44f63aeb3ae800629cef707624f47e6ab12ba4d4bf2b4a` |

这验证了 OSv 诊断链路的能力报告。随后[rc7 双架构离线包验收](2026-10-29-offline-release-r7.md)在指定服务器的 Linux 生产配置模式下通过能力契约与 28/28 项真实 KVM 测试，包含后续 [v2 显式模板选择](2026-10-29-v2-jobs.md)；宿主 doctor 仍未就绪，不能据此宣称正式生产激活。OSv 生产门禁、正式签名、域名 TLS 与其余模板矩阵仍按需求矩阵跟踪。
