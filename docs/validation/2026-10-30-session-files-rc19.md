# 2026-10-30：rc19 会话文件读写与双架构离线候选验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

依据 [ADR-0021](../adr/0021-confined-session-files.md)，Linux session 增加认证后的 `POST /v2/sessions/{id}/files`，仅实现 `/workspace` 内的 `read`/`write`。guest 用 `openat2` 限制路径解析，写入同目录临时文件后原子替换；单次数据上限 512 KiB。Python 和 Node/TypeScript 原生 SDK 分别提供 `read_file`/`write_file` 与 `readFile`/`writeFile`。能力响应只在支持该操作的 Linux 签名模板声明文件能力。此接口不是 E2B SDK 适配层。

| 测试签名候选 | SHA-256 | 离线验证 |
| --- | --- | --- |
| [x64 包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc19-linux-amd64.test-signed.tar.gz`） | `4cfbd917e8fe7979315854095d480261cd9a3687368a8f7304e0f282ddd25838` | Ed25519、目标架构、28 文件清单、SDK 摘要与 SBOM 通过 |
| [ARM64 包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc19-linux-arm64.test-signed.tar.gz`） | `c6e8c98b4741385a997909d0ca6d26602ed9644bb27ee1649542d0d37cdef3c0` | 同上；无网卡 QEMU 13/13 |

`bash scripts/verify.sh ci` 通过：Python SDK 12 项、Node SDK 8 项、Go 测试与 race、Rust guest 13 项及 Clippy。TypeScript 6.0.3 严格类型检查通过。[ARM64 QEMU 原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc19.log`） SHA-256 为 `8b864dde391dbf8f1b7ea7c27add359f68f07b490933ed10add8133740fab814`；从真包验签并安装，在 `-nic none` 下完成 13/13，新增二进制原子读写和 traversal/symlink 拒绝。QEMU 使用从 Debian 包提取的测试内核；该内核只存于验证临时目录。两个架构实际需要的静态 BusyBox、agent 与 rootfs 位于项目 [`assets/offline/`](../../assets/offline/README.md)，由项目内文件重建 rootfs 并核对 BusyBox 字节一致。

validation-host 上对 x64 真包复核 SHA-256 后，在隔离的 `v36` 安装夹具运行 mTLS→API→launcher→KVM→guest；API unit 设置 `PrivateNetwork=yes`。从已安装包导入的 [Python SDK 证据]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-v36-rc19.json`） 与 [Node SDK 证据]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/node-sdk-v36-rc19.json`） 均 `passed=true`，分别以该包摘要及已安装 SDK 摘要绑定。两者均验证 524288 字节二进制写读、命令可见性、524289 字节返回 413、缺失 404、路径遍历 400、符号链接读写 403、跨租户 404、session 关闭后 404，并复核一次性任务和签名模板约束。Python 证据 SHA-256 `858bb2afaf2acd907a72018faf1d2413e9ea5e439dcb86887eaabf684af74886`；Node 证据 SHA-256 `a6b89deb5610413d536ab9ece1477afc718308ae27ad5d510ec29dcd8ebcd6c8`。两份结果的 `remaining_workdirs`、`remaining_cgroups` 均为空；测试 unit、TLS 私钥与 token 已清理，两个 unit 均为 inactive。

rc19 是临时测试密钥签名的 `-dirty-test` 候选，不是正式发行。正式签名、干净提交与生产流量切换未完成；宿主 swap 使 production doctor `ready=false`，域名证书已过期且用户确认暂不续期。ARM64 KVM 部署按用户范围免验，ARM64 编译和 QEMU 功能已验。FILE-02 仍缺 list/stat/delete、产物导出及相应攻击测试；E2B 2.51.0 固定矩阵真实兼容仍为 **0/34**，至少 28 项的门槛未达成。
