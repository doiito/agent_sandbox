# 2026-10-30：rc20 会话文件列表、元数据和删除验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

依据 [ADR-0022](../adr/0022-bounded-session-file-metadata.md)和[实施前自评审](../reviews/2026-10-30-bounded-session-file-metadata.md)，Linux session 的 `/v2/sessions/{id}/files` 在 rc19 读写基础上增加 `list`、`stat`、`delete`。列表仅含直接子项、排序且最多 256 个名称；`stat` 返回普通文件/目录类型及长度；删除仅接受工作区中的普通文件。guest 使用受限目录 fd，host 与双语言 SDK 检查响应身份、路径、类型、长度和列表边界。原生方法不计入 E2B 兼容分子。

| 测试签名候选 | SHA-256 | 检查 |
| --- | --- | --- |
| [x64 包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc20-linux-amd64.test-signed.tar.gz`） | `d9f83c18cd000adcf7dd0e75706e6f2dc4fa0dc33c5dcd91e0dc684827079d9d` | Ed25519、架构、28 文件清单、SDK 摘要和 SBOM 通过 |
| [ARM64 包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc20-linux-arm64.test-signed.tar.gz`） | `4bd2c3eae5626f3c2ac1fdad43c055d75553c9943a4fc8d887dd2a5660412f8e` | 同上；无网卡 QEMU 15/15 |

`bash scripts/verify.sh ci` 通过，含 22 份 ADR、37 个需求 ID、Python SDK 14 项、Node SDK 9 项、Go 测试与 race、Rust guest 15 项和 Clippy；TypeScript 6.0.3 严格类型检查通过。两架构 rootfs 用项目 `assets/offline/` 内静态 BusyBox 重建，agent 和 rootfs 新摘要收入各自 `SHA256SUMS`，所有资产校验通过。[ARM64 QEMU 原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc20.log`） SHA-256 `eda1feacb2faa43590e3da4d7c22a480433191fb4ce4153d6bd1229230e877d9`；以 rc20 真包在 `-nic none` 下验签、安装并通过 15/15，新增目录/类型/删除和超 256 项拒绝用例。QEMU 测试内核只用于验证，实际发布运行资产仍保存在项目目录。

validation-host 上，压缩传输文件与解压后的 tar 均复核 SHA-256，后者与 x64 包摘要一致；再用独立测试验证器验签、安装到新的隔离 `v38` 夹具，API unit 设置 `PrivateNetwork=yes`。从安装包内导入的 [Python SDK KVM 证据]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-v38-rc20.json`） SHA-256 `197e4f6dce934a16c99fc5d0da0c5d9d2684e13f3910b4e6ffead3455c6784f3`；[Node SDK KVM 证据]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/node-sdk-v38-rc20.json`） SHA-256 `c09b4d725f5686e13b366de294fcf34fa569afc09ff5c5ebc23205db7d14b5c7`。两份结果均 `passed=true`，绑定包及已安装 SDK 摘要，验证 512 KiB 二进制读写、列表发现、普通文件大小与根目录类型、删除后 404、符号链接 stat/delete 403、路径遍历和跨租户拒绝，并记录任务目录与 cgroup 均为空。服务器原始证据与取回文件摘要一致。

首次 `v37` 准备时缺少测试脚本，在服务启动前失败，随即清理了该夹具的 unit 与临时凭据；完整验收在 `v38` 重建执行。`v38` 测试后 unit 均为 `inactive/dead`，TLS 私钥、token 和配置已由清理脚本删除。rc20 仍是临时测试密钥签名的 `-dirty-test` 候选，正式签名、干净提交及生产流量切换未完成；宿主 swap 使 doctor `ready=false`，域名证书已过期且用户要求先推进其他项。ARM64 KVM 部署按用户范围免验。FILE-02 仍缺批量/产物导出与归档攻击验收，E2B 2.51.0 真实兼容仍为 **0/34**，至少 28 项门槛未达成。
