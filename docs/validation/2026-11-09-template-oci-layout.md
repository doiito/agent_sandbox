# 签名模板 OCI layout 首阶段验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本轮推进原 OPS-02，先于实现保存了 [ADR-0083](../adr/0083-signed-template-oci-distribution.md)、[自评审](../reviews/2026-11-09-signed-template-oci.md)和[实施前摘要]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/design-before-implementation.json`）。registry push/pull、独立互操作、完整发行与指定服务器同候选 KVM 仍待完成，未关闭 OPS-02，也未发布新候选。

实现位于 `internal/templateoci`、`cmd/osv-template-oci`；[操作说明](../OCI-TEMPLATES.zh-CN.md)给出当前命令和信任输入。共用生产验签只提取原 Ed25519/严格 JSON/profile/有效期/digest 逻辑并增加 1 MiB/4 KiB 元数据上限；实际镜像、SBOM、Firecracker/jailer 和 v7/OSv 校验仍走原验证器。旧文件与源码快照均保留，可与当前差异逐项核对。

| 检查 | 实际证据 |
| --- | --- |
| 冻结输入 | [242 项及快照]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/r1/inputs.json`），各检查期间无变化 |
| Native race | [110 pass、0 fail、0 skip]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/r1/native.json`），含 OCI 篡改/并发/取消及原 artifact/profile/catalog、v7 签名/SBOM、过期准入等定向回归 |
| vet | [相关包通过]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/r1/vet.json`） |
| ARM 编译 | [测试 ELF 与 CLI 静态编译通过]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/r1/arm.json`），两者无 interpreter；测试 ELF SHA256 `25b8178f86b7ecd888712e74c11074662aaf22338a7e5e4753259c599396518c` |
| ARM 运行 | [1024 MiB、无网卡 TCG QEMU]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/r1/qemu.json`）完成 30 个 pass，包含实际文件复制中取消、并发同目标仅一方成功及全部负向输入；[串口日志]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/r1/arm64-root.log`）保留，不作为 ARM KVM 或生产任务内存证据 |
| 真实候选 CLI | [五套模板全部通过]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/actual-candidates-r2/receipt.json`），77.122 秒；x64 静态 CLI 读取实际 amd64/arm64 模板，并核对对应架构的受信 ELF；不是 ARM CLI 进程或实际 guest 启动证据 |

真实样本来自保留的 rc77 两个完整离线包：amd64 的默认 v6、linux-code v7、OSv python-science v7，以及 arm64 的默认 v6、linux-code v7。测试逐份从原包取出签名数据和对应 Firecracker/jailer，导出 OCI、使用官方 schema 校验、按外部 digest 导入，再独立计算五份导入文件 SHA256，与原包受信载荷表逐项比较。原包在测试前后重新核对完整摘要；已有目录和错误 digest 的实际 CLI 拒绝不改变原目录。每套的原签名/SBOM、OCI manifest/config、命令日志及独立文件摘要保留在上述收据同目录。

官方 OCI Image 1.1.0 schema 与许可证固定在项目 `assets/build/schemas/oci-image-1.1.0`，来自上游提交 `e7f7c0ca69b21688c3cea7c87a04e4503e6099e2`。[固定来源](../../assets/build/schemas/oci-image-1.1.0/source-lock.json)记录原始字节摘要。`scripts/validate-oci-schema.py` 使用现有项目内固定 Python 验证依赖，拒绝网络资源检索；每套完成 layout、index、manifest 和七份 descriptor 的十项格式检查。格式验证不替代签名准入。

首轮失败是独立验证器未给没有 `$schema`/`id` 的上游定义片段显式指定 Draft 4，发生在导出成功之后。保留[失败收据]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/actual-candidates/receipt.json`）、原驱动和[修订记录]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/actual-candidates/validation-driver-fix.json`）；没有修改上游 schema 或产品 Go 字节。原已导出的 layout 在修订后直接通过，随后新输入绑定下五套完整流程通过。不因校验驱动修正重复原 native/ARM 编译与函数矩阵。

五套真实模板按顺序测试，结束后逐套做宿主引用检查并回收本轮新生成的重复镜像，未累计保留约 5.59 GiB 临时副本。另对已诊断失败夹具、结束的 QEMU、重复测试 ELF 和未使用的开发 CLI 做独立回收：25 个文件，保留压缩实际 ELF/元数据并核验后净移除 219,189,248 字节；272 个宿主进程无引用、无权限遗漏，真实依赖、原包和两个当前静态 CLI 保留。见[回收收据]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/cleanup/receipt.json`）及[保留索引]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci/cleanup/retained-metadata.json`）。这些主要是本轮新建的验证副本，不把它们算成对先前磁盘基线的额外净收益。

本轮是本地 OCI 布局和准入的组件证据；rc77 只作为真实签名样本，新工具与验签重构须进入后续完整候选。完整 CI、ARM 新包、registry 互操作、生产模板 cold/warm 和推理同包回归尚未验收。原 warm 启动性能、64 MiB、真实任务 mimalloc A/B、容量和长稳门禁保持开放，K8s 与过期公共 TLS 仍按用户决定暂缓。
