# 2026-10-30：rc21 包内生产手册修订及定向回归

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

[rc20 真机功能验收](2026-10-30-session-file-metadata-rc20.md)后发现，打包时复制的 `docs/PRODUCTION.zh-CN.md` 仍称 `list/stat/delete` 未实现。修订手册后重新生成同一执行代码的双架构 rc21 测试签名包，按 [ADR-0003](../adr/0003-regression-and-release.md)做逐文件比较和定向包验收。此项是发布文档一致性修复；rc20 的真实 KVM 功能证据仍绑定 rc20，不写成 rc21 重跑 KVM。

| rc21 测试签名包 | SHA-256 | 验收 |
| --- | --- | --- |
| [x64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc21-linux-amd64.test-signed.tar.gz`） | `3e3a1f6b1e015e59ca47e7878a5b10eae69a16a569ad3b5af4ef8a18a3d681d2` | Ed25519/架构/28 文件验签，validation-host 复核 tar 摘要并隔离安装 |
| [ARM64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc21-linux-arm64.test-signed.tar.gz`） | `7e4f579c4208321637a2aaf5342b4b512c26e50e5e20f808e97302b5a347fab4` | 同上；`-nic none` QEMU 真包安装与 15/15 功能检查 |

[x64 已签名逐文件比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc20-rc21-amd64-diff.json`） SHA-256 `0d455ac1ef63bca129b77b9255d44b9c2490ee5af9cf067a4f37b80a5b5ead1b`、[ARM64 比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc20-rc21-arm64-diff.json`） SHA-256 `55ab2d1fc8e4799b068b64462c3339c70d1a8004c0c5997fd0df6624c3b8d246`：两架构均 `running_payload_identical=true`；变更文件只有 `docs/PRODUCTION.zh-CN.md`、重新生成的 artifact manifest/签名和 SBOM。双架构 Python/Node SDK 摘要及 SBOM 检查再次通过。rc21 [ARM64 QEMU 日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc21.log`） SHA-256 `89d963efb7747acaabf3880541e5ad5fe75253af6c23fa7bfb8b9b1127ccd669`，15/15 通过。

validation-host 上压缩传输文件及解压后的 rc21 tar 均与本地 SHA-256 一致；独立验证器验签后安装至新的 `v39` 隔离目录，未创建或启动测试/生产 unit。已安装手册 SHA-256 `317974d41c9a096ecaefa0022cb238a2ee1a7b2c0778523a9bd6d4fdf4b3e809` 与当前项目文档一致；已安装 `osv-sandboxd` SHA-256 `de9c6dbd52944bfa6184bccf07eed506ea4f55da87356f6a0727b753879f8710` 与通过 rc20 KVM 的 `v38` 相同。rc21 的 x64 运行链路未重复启动，结论依赖已验签的逐文件载荷等同与 rc20 KVM 证据。

rc21 仍为 `-dirty-test` 临时密钥签名候选，正式签名/干净提交/生产切换未完成；宿主 swap 导致 production doctor 未就绪，域名证书过期。ARM64 KVM 部署按用户范围免验，E2B 固定矩阵仍为 0/34，产物导出等 FILE-02 剩余范围未完成。
