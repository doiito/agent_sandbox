# 2026-10-29：签名 OSv 模板候选验收

基线：[ADR-0009](../adr/0009-signed-osv-template.md)及[实施前自评审](../reviews/2026-10-29-signed-osv-template.md)。本轮建立 `osv-sandbox-artifacts/v2`：签名绑定 `firecracker-osv`、规范化模块清单和固定 OSv 上游提交；Linux v1 行为保留。此处使用临时测试密钥，验证的是**签名模板候选**，不是 OSv 生产激活。

## 项目内制品与本地门禁

`scripts/build-osv-native-agent.sh` 构建成功后将真正运行的 kernel/rootfs 和用于 SBOM 的模块构建产物放入项目 [`assets/osv-native/linux-amd64/`](../../assets/osv-native/README.md)，`SHA256SUMS` 四项核对通过。kernel SHA-256 为 `78e4993ce81d93f06fa4f692e18a28f5a2840cd200f64a2f426287fed3db38d8`，rootfs 为 `ccca9ce56451a6e112c516350e7a3db08c9b6a79b2f0721feb0bf5b01058ac55`；agent 模块为 `3e129b19bc2df00d37e3d3a3f75a1af43f4ad644d8ba29f0dd`，测试模块为 `fe6331a8a89e4f81463ffe7d7cc36842c589b5c869122ed063dd0f232acdbb76`。

`scripts/build-osv-template-candidate.sh` 从项目资产建立 `dist/osv-native-template-r2-linux-amd64-test/`：静态 API/launcher、Firecracker/jailer、OSv kernel/rootfs/agent/模块、OSv 专用 CycloneDX SBOM 和测试签名 v2 manifest。SBOM 的模块输入同时标明 guest 路径与构建文件；验证器核对 SBOM 的上游提交、模块全集和 kernel/rootfs/VMM 哈希同 manifest 一致。测试私钥只在构建侧临时目录。候选关键摘要：

| 项目 `dist/` 文件 | SHA-256 |
|---|---|
| `osv-native-template-r2-linux-amd64-test/artifacts/manifest.test.json` | `4a6dff7e0b621f13381c71b6cc427af923a392f631d09308ad27d4dc1e3a8d29` |
| `osv-native-template-r2-linux-amd64-test/artifacts/manifest.test.json.sig` | `7a4f2cb710d95e135c4ca68f380c1d03d5a50b7ab8c6af7b4f3f8b886809b5c3` |
| `osv-native-template-r2-linux-amd64-test/artifacts/sbom.cdx.json` | `dfe7a3c17aa191ad63b8baa000cbc0bf5692cfff9b3fccdeb74034083fc0d991` |
| `osv-artifact-verify-linux-amd64`（独立静态验证器） | `414d21aebab3e59724ece4e3622ab6570ad5aaf6b98e9cab678a4288ab53aeef` |

本地定向测试覆盖 v1 Linux 兼容、v1 对 OSv 拒绝、v2 正向签名、后端不符、未签名/重复/非规范模块、过期、签名/SBOM 篡改及 SBOM 与签名提交/模块不一致。`scripts/test-osv-sbom.sh` 证明 OSv profile 只有 OSv 组件且含正确 rootfs 哈希，没有 Linux guest、BusyBox 或 Cargo 条目；独立验证器对真实 r2 候选通过。

全套 `scripts/verify.sh ci` 退出 0，覆盖 Go test/vet/race、Rust test/clippy、构建及文档检查。首轮 CI 曾发现离线归档确定性测试在两次打包间分别调用 `time.Now()`，跨秒时误报；测试现复用同一期限值，定向 race 连跑三次及全套 CI 复核通过。该修复没有改变归档实现。

## 指定服务器无路由验证

在 `validation-host`，先比对独立验证器、公钥、manifest、签名、SBOM 和实际 kernel/rootfs/Firecracker/jailer 的 SHA-256；与本地一致。`sudo -n unshare -n` 创建无路由网络命名空间，使用**带外传入**的公钥、预期 kernel/rootfs 摘要及 `/task-probe.so` 入口策略，运行服务器上独立取得的静态验证器。r2 最终 6/6：有效签名通过；未签名入口、错误 backend、错误 kernel 摘要、SBOM 篡改、重复入口均拒绝，错误信息与对应门禁一致。原始结果 `results/2026-10-29-osv-template-r1/template-verify-result-r2.json`，SHA-256 `f74e48bc7fa42bb916e95e12c8cd5483fe3f0ba0431f461ca9d0257f4794dc91`。没有修改既有业务服务。

本轮只验证签名制品及验证器。OSv 的独立 launcher、mTLS/租户策略、签名模板接入的真实 KVM 全链路、正式私钥与发布包、更多语言模板、长稳和独立安全评审仍未完成；`production=true` 继续拒绝 `firecracker-osv`。有效域名证书尚未取得，域名 TLS 验收待续证。
