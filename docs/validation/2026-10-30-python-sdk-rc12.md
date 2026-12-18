# 2026-10-30：零第三方依赖 Python 客户端与 rc12 双架构离线包

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0015](../adr/0015-python-client-contract.md) 和[实施前自评审](../reviews/2026-10-29-python-sdk.md)，新增 [Python 3.10+ 标准库客户端](../../sdk/python/README.md)。默认通过已认证的能力查询选择当前签名模板，使用 `/v2/jobs` 显式绑定 backend 和 manifest 摘要；409 模板冲突不重试或降级。HTTPS 校验、mTLS 客户端证书和 bearer 均为必需，禁用环境代理与跨源重定向；旧 v1 只由调用方显式调用。

## 本地与发布验收

`bash scripts/verify.sh ci` 退出 0，包含 Go test/vet/race、Rust test/clippy/release build、8 项 Python 客户端契约测试和文档/发布门禁。测试签名候选：

| 架构 | rc12 tar SHA-256 | 验收 |
|---|---|---|
| x86_64 | `44759dcffe8cbb3512e8f5fbc413304fe93baa7cb0c24cc60f1c7847cdc2b8af` | 签名验签、原子安装、包内 SDK 加载与真机任务通过 |
| aarch64 | `e9882ccbc954b500a2e8c7ae2fcdc5502197696d6df4921ed95e36ed98b43f76` | QEMU `-nic none` 下验签、安装、SDK 摘要、mkfs、agent 协议及边界 6 项通过；本轮按用户要求不做 ARM64 KVM |

两个包的 release manifest 均列出 `sdk/python/osv_sandbox_client.py` 和使用说明，Linux SBOM 的 `osv-python-client` SHA-256 与项目源文件及安装后源码一致，为 `ed66a947e4981190c2d84a1151373e05972b8824009abf93f9cc50359dfc6a6e`。双架构[签名/SBOM 交叉检查](../../scripts/check-python-sdk-release.py)结果分别见[x64]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/sdk-release-amd64.json`）（SHA-256 `36c644afeb44f36d17b0756f99d81886c12f239ce17f7cfbbc54f866a8749ad3`）与[ARM64]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/sdk-release-arm64.json`）（SHA-256 `a28617375d2d9d857731aa18fd4f76c5469ebefaabfff55f641874092ce0e1b9`）。[QEMU 原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc12.log`） SHA-256 `2b2f17a1e594e0bb288a3a0ab7b7b7614d92faaf59ce5a9059f007d4b91f1679`。

已验签的 [x64 rc11→rc12 逐文件比较]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/compare-rc11-rc12-amd64.json`）和[ARM64 比较]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/compare-rc11-rc12-arm64.json`）显示，API、launcher、Firecracker、jailer、kernel、rootfs、mkfs、库闭包、systemd 与配置模板的运行载荷摘要均相同；新增 SDK/文档，变化的是包内离线验证器、SBOM 与签名 manifest。因此复用 rc11 的完整 KVM 矩阵，仅对 rc12 运行受影响的离线安装和 SDK 真机 E2E。

## 指定服务器真机验收

在 `validation-host` 的 `v23` 独立 fixture，独立静态验证器与 tar 传输摘要与本地一致；API/launcher 设 `PrivateNetwork=yes`，客户端从**已安装 rc12 包**的 `sdk/python/` 导入，经短期测试 CA 的 mTLS 与租户 bearer 访问真实 API→launcher→Firecracker KVM VM。能力查询返回已签名 v2 模板；携带只读输入文件的 `/bin/sh` 任务成功并返回 `stdout=sdk-e2e`；错误摘要返回 `409 template_mismatch` 且未创建任务目录，错误 bearer 返回 401；doctor 因宿主基线不 ready。结果见[原始报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-v23-rc12.json`），SHA-256 `274e1826400819ec5dba3bd38ce354d8825dc82da25db4bbd75c3f7983e0e7b6`。

`v23` 临时 unit 已停止，临时 TLS 私钥、token、配置及 cgroup 父目录已清理，生产 unit 未启用。包使用测试签名；正式发布签名、有效域名证书和宿主生产基线仍待满足。该客户端只覆盖本项目同步任务契约，TypeScript SDK、E2B 指定版本兼容矩阵、流式/文件工作区等 API 仍未完成。
