# 2026-10-30：rc23 离线手册与配置示例定向验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

[rc22 双语言 KVM 验收](2026-10-30-e2b-facade-rc22.md)后发现，生产手册的项目内 ADR/历史证据链接未随签名包发布。依据[实施前自评审](../reviews/2026-10-30-e2b-facade.md)，rc23 在打包时复制无秘密的 `auth.production.json`、`config.production.json`，仅对包内 Markdown 副本去除指向未打包文件的链接；可解析的本地链接和外部 URL 保留。打包 allowlist 仅放行这两个具体示例路径，未知 `examples/*` 仍拒绝。项目源码文档保持链接。

| 架构 | rc23 测试签名包 SHA-256 | 验收 |
|---|---|---|
| x86_64 | `2e5a7f7af07eeac46cdf09b948bc5016384c170ee762243153e65145994a63f0` | 指定服务器 `validation-host` 上传后与本地 SHA-256 一致，独立验证器 SHA-256 `af419cda32db4214f6e8c31cfc0aaac0184be5a139f85d832f85e7742ae88d68`，验签 30 文件并安装至 `/var/lib/osv-offline-validation-20261030-v41/releases/2026.10.30-rc23-linux-amd64`；未创建测试服务或凭据 |
| aarch64 | `ede05736e03400469e67354ca559e1eea21a4da80a5815fefd05356e1fbdb9e2` | 本地验签、包内双 SDK 与项目源码摘要相等，无网卡 QEMU 真包安装及功能 15/15；按用户确认免 ARM64 KVM 部署 |

[x64 逐文件验签比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc22-rc23-amd64-comparison.json`） SHA-256 `b16c07e3c9dac8156c04d8086b475317fb329d5501f310a3604644456c22f8a9`，[ARM64 比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc22-rc23-arm64-comparison.json`） SHA-256 `7b2491bf5f427fea381f904019fca00feab418a8e69ebac6019645f0c5afa6f6`：两架构 `running_payload_identical=true`，Python/Node SDK 字节也与 rc22 相同。变化为包内手册、安装器 allowlist、两个新增示例及相应 manifest/SBOM；不把 rc22 KVM 用例写成 rc23 重跑。两包的 `docs/*.md` 所有剩余相对链接均解析到包内文件，两个示例位于签名清单。已安装手册 SHA-256 `c2d1f1fbf1f353b9cfdd2e3bdedcb8e3287d6b38bb35509efaf2dbcbb5b4822c`，两个示例分别为 `6516a261f0fbacb76b0999a0806e47ec70d4c8464fd0cebf7e1f9b74b8f14e6b` 和 `472bf103a34a9128bbe302a94d57aeaa80e001f71acde31c52353aee87d06289`。[ARM64 QEMU 原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc23.log`） SHA-256 `d2e09137de2264ee23c643a5617c29ba40a11faa965cc837c78779cd50228888`。

`./scripts/verify.sh ci` 退出 0，覆盖文档链接、固定 E2B 证据索引、双语言 SDK、Go/Rust 测试及 release allowlist。`v41` 未启用生产或测试单元；服务器检查两个单元均为 inactive。rc23 仍是临时测试密钥的 `-dirty-test` 候选，正式发布需干净提交与受控私钥。宿主 swap 仍使生产 doctor 不就绪，域名证书已过期；E2B 兼容为 rc22 同一 SDK 证据支持的 5/34，低于 28 项门槛。
