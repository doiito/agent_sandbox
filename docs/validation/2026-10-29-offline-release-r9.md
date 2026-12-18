# 2026-10-29：rc9 离线切换门禁收紧

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

对 [rc8 完整包验收](2026-10-29-offline-release-r8.md)自评审后，切换器增加两项拒绝规则：已安装版本中的额外空目录不得存在；`-allow-test-candidate` 只能配合 `osv-offline-validation-*` 隔离部署根使用。实现和新增负向单元测试后，完整 `bash scripts/verify.sh ci` 通过。rc9 仍是未提交源码与临时密钥生成的 `.test-signed.tar`，不能当作正式发行。

| `dist/` 制品 | SHA-256 |
|---|---|
| `osv-sandbox-2026.10.29-rc9-linux-amd64.test-signed.tar` | `ae45fc03e5d0c8ffacf86406844e0822edee6edcb81af209d7b8d005a346469b` |
| `osv-sandbox-2026.10.29-rc9-linux-arm64.test-signed.tar` | `a8fdab7a10253f71eeb4c79c64dd343a1c2562886c622734f77bbb36c5b66a8c` |

独立静态验证器对两个包均验签通过，各包含 22 个文件。x64 本地真实包安装通过。ARM64 QEMU 用真实 rc9 包通过验签、离线安装、包内 mkfs、agent 协议与边界五项；日志 [`results/2026-10-29-offline-release/arm64-qemu-rc9.log`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/arm64-qemu-rc9.log`） SHA-256 `7617ab6962a5a5bb6aa43b71ae7bd1c1563979ce25f14a01627e859a252c3c93`。ARM64 KVM 真机按用户明确范围免验。

rc8 与 rc9 两个**已独立验签**包的逐文件对比见 [`results/2026-10-29-offline-release/rc8-rc9-payload-comparison.json`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/rc8-rc9-payload-comparison.json`），SHA-256 `f60590d41afc174c61962a0fa0cd9bc33a4f5d73e247dee8902eea0d5916fcd6`。仅 `bin/osv-offline-release`、artifact manifest/签名和 SBOM 改变；API、launcher、Firecracker、jailer、配置模板、systemd unit、库、guest kernel/rootfs 等运行 payload 字节全部相同。SBOM 的组件清单及 metadata.component 相同，顶层差异仅在 `metadata` 与 `serialNumber`；仍在服务器对 rc9 完整包做了无路由验签与安装。[rc8 28/28 KVM 功能验收](2026-10-29-offline-release-r8.md)仅作为未变执行通路的回归证据；按 [ADR-0003](../adr/0003-regression-and-release.md) 对变化的发布工具运行定向服务器回归，未重复完整 KVM 矩阵。对比脚本为 `scripts/compare-offline-releases.py`，SHA-256 `a253a25be65603de8b192574813c15b28ff446fff0946fd863be7fab6937d1b1`。

指定 x64 服务器 `validation-host` 上，压缩传输副本与解压后原始 tar 的 SHA-256 均与本地一致。独立验证器在 `sudo unshare -n` 空路由命名空间内验签 22 文件通过；新工具离线安装到已停用的 `v9` 隔离目录。**rc9 包内** `osv-offline-release switch` 在同一无路由环境中完成 **10/10**：默认拒绝测试候选、拒绝在非验证根放行、拒绝额外安装目录、拒绝持锁 launcher/残留任务、旧版切换/回滚、重复切换、生产服务 inactive。最终隔离 `current` 指向 `releases/2026.10.29-rc9-linux-amd64`。原始报告 [`results/2026-10-29-offline-switch/e2e-rc9.json`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-switch/e2e-rc9.json`） SHA-256 `580a00d3f4ccf02875d8abec5db229e0a91b04c121ee69c49cddadda528c62dd`，包内工具 SHA-256 `9c596269a607ad43a5b61e5e78ca3259b6058b121783de9f6c5695c9cf2aa527`。

真实运行依赖仍存于项目 [`assets/offline/`](../../assets/offline/README.md)；`/tmp` 只用于本轮压缩传输和验证。rc9 仍未使用正式签名或有效域名证书，宿主 swap 仍使 doctor 不就绪；这次隔离切换不是生产流量发布。
