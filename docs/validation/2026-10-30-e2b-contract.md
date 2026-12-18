# 2026-10-30：E2B 2.51.0 固定兼容分母与门槛

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0017](../adr/0017-e2b-pinned-compatibility.md) 和[自评审](../reviews/2026-10-30-e2b-contract.md)，以官方 [`e2b@2.51.0`](https://github.com/e2b-dev/E2B/releases/tag/e2b%402.51.0) 的完整提交 `ccaf9fc0ffe6ac39c7ec786af7608ab1de19467b` 固定 Python、JS/TS 和 Code Interpreter 版本。对 17 个官方源码/包清单重新下载验 SHA-256、版本及公开方法名，检查通过。

[矩阵](../contracts/e2b-2.51.0-matrix.json)固定 34 个逻辑操作，生命周期 9、命令 7、文件 10、代码解释器 5、端口/URL 3；≥80% 需至少 28 项。rc22 的显式 `Sandbox` 适配层在同一签名包的 Python、TypeScript 双语言真实 KVM 用例中取得 **5/34**：`sandbox.create`、`sandbox.is_running`、`sandbox.kill`、`files.read`、`files.exists`。它要求额外传入原生 mTLS `Client`，并非未经修改的官方 E2B 包；这项调用差异见[ADR-0023](../adr/0023-e2b-compatible-facade.md)。源码、方法名、mock 或仅原生 SDK 的真实任务成功均不计入分子。

[`check-e2b-matrix.py`](../../scripts/check-e2b-matrix.py)的离线完整性检查已加入 `scripts/verify.sh ci`；rc22 完整 L1 CI 退出 0。加 `--verify-upstream` 的[原始审计报告]（历史附件已缺失，原路径：`../../results/2026-10-30-e2b-contract/matrix-audit.json`） SHA-256 `ba13b9cc324f56f119158be3461821c4bd4701cf90d26e6d4fc3e05cce662c3b`记录当时 17 个上游源文件已核对、分母 34、分子 0；该报告是 rc22 之前的历史审计。[rc22 验收](2026-10-30-e2b-facade-rc22.md)记录现时的双语言真机证据与 5/34。`--require-target` 仍退出 1，正确拒绝声明达成目标。

rc22 的 `connect` 仅支持运行态，尚不支持 E2B paused/resumed 语义，因此未计入。后续[rc25](2026-10-30-e2b-writes-rc25.md)完成目录与写入三项；[rc26](2026-10-30-confined-session-file-info-rc26.md)验证单层列表与文件信息的普通文件/目录子集，但上游符号链接语义未覆盖，不计分。[rc27](2026-10-30-symlink-xattr-rc27.md)补齐并真实验证链接与 xattr 信息后，两项正式计分。当前固定矩阵为 **10/34**，距 28 项仍差 18 项；命令流、代码上下文和端口能力待实现，API-02 保持未完成。

最新状态见 [rc55](2026-11-03-bash-e2b-commands-rc55.md)：文件整理两项与 Bash 命令五项已补齐同候选双语言真机证据，当前17/34，距离28项仍差11项；上文保留历史阶段结果。

[rc56](2026-11-03-interactive-stdin-rc56.md)补齐交互stdin/EOF两项后当前为19/34，命令组7项均有同候选双语言真机证据；距离28项仍差9项。
