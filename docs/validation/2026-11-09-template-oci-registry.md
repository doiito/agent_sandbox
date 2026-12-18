# 签名模板 registry 传输与独立互操作

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本轮接续[本地 layout 验收](2026-11-09-template-oci-layout.md)，执行 [ADR-0083](../adr/0083-signed-template-oci-distribution.md) 和追加于实现前的[传输自评审](../reviews/2026-11-09-signed-template-oci.md)。设计与原文件已在[实施前记录]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/design-before-implementation.json`）保存。OPS-02 的完整发行和真实模板准入仍待验收，未发布新候选。

新增 `internal/templateoci/registry*.go` 及 CLI push/pull。默认 HTTPS，可选受信 CA、mTLS、权限受限 Basic/Bearer 文件；明文只允许显式 loopback 测试。按 digest 拉取，先认证有界元数据再下载镜像；推送前完整核验，HEAD 去重、POST→PUT 上传，最后提交并按 digest 读回 manifest。跨 origin Location/跳转、写请求跳转和隐式内容解压拒绝；保留 upload query 原始编码。提交断连/读回失败保留已知 digest，明确报未确认，不重放写请求。未实现第三方 token broker 或单 blob 断点续传，不宣称支持这些协议。

| 验证 | 当前证据 |
| --- | --- |
| 冻结 | [245 输入及源码快照]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/r1/inputs.json`），各检查期间未变化 |
| Native race | [65 pass、0 fail、0 skip]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/r1/native.json`），包含原 layout 30 项及新增网络/TLS、Basic/Bearer、mTLS、跨域不送凭据、取消、发布结果未确认和不重放 |
| vet | [受影响包通过]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/r1/vet.json`） |
| ARM 静态编译 | [测试 ELF 和 CLI 均通过、无 interpreter]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/r1/arm.json`），CLI SHA256 `6a1e11e64cd6e0478158821432f91a9e91e77ed8e2941ce0f35f7122b27cb8ea` |
| ARM 函数 | [1024 MiB、无网卡 TCG QEMU]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/r1/qemu.json`）完成相同 65 个用例，真实 loopback HTTP/TLS；[集合核对]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/arm-case-set.json`）和[串口日志]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/r1/arm64-root.log`）保留，不作为 ARM KVM 或生产任务内存证据 |
| 独立 registry | [Distribution 3.1.2 的五套真实模板全部通过]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/interop-r1/receipt.json`），313.287 秒，使用上游程序自身的 TLS、强制客户端证书和 bcrypt Basic 认证；不是自写 HTTP server 的互操作结论 |

实际 CLI 样本为 rc77 的 amd64 默认 v6、Linux code v7、OSv science v7，以及 arm64 默认 v6、Linux code v7。每套独立启动官方 registry 进程，走 export→push→按 digest 读回→再次 push 去重→pull→官方 schema→import；独立计算五份导入文件摘要，与原完整包载荷表逐一核对。首次六份 blob 上传，第二次没有新增 blob POST，实际 rootfs 存储字节、inode 和修改时间保持不变。原包摘要在前后重新核对；不把这些样本说成已包含新工具的新发行包。

registry 的实际进程、配置摘要、原签名/SBOM、OCI manifest/config、命令与脱敏日志均保留。首次夹具还验证实际错误 Basic 凭据被拒绝且不发布目标。测试 CA 与客户端身份是隔离生成的测试材料；没有使用过期公共域名证书，不把它计作 nas.ubiz.cc 验收。

上游原始程序/许可证/发布元数据和固定摘要保存在项目 `assets/build/registry/distribution-3.1.2`；[来源锁]（未随公开源码上传，原路径：`../../assets/build/registry/distribution-3.1.2/linux-amd64/source-lock.json`）绑定实际程序 SHA256 `7f9e0df42bd028efb1a11eb7f92ef494156bf308770303a256d3acdcadb378cd`。原压缩包校对发布摘要及三个成员后回收，提取程序和许可证继续保留，后续可断网复验。该程序只是独立互操作测试依赖，不是 sandbox 目标机的运行依赖，也不进入离线发行包。

本轮不重复未变化的宿主 profile/catalog 全矩阵：185 个 sandbox 输入与前阶段逐字相同，复用其 80 个 root 包通过用例；原 30 个 OCI 用例随网络修改重跑，新功能另加 HTTP/TLS/进程互操作。完整候选之后集中完整 CI 和 ARM 包/受影响 KVM，保留原性能与长稳门禁。

五套夹具均在停止其 registry 进程后做宿主引用检查，立即回收本轮产生的约 9.29 GiB 重复对象和安装目录。另清理结束的 QEMU、重复测试 ELF、临时私钥/凭据和已验证重复上游压缩包：21 个文件，压缩实际测试 ELF/元数据保留并核验，279 个宿主进程无引用、无权限遗漏，净移除 41,160,704 字节，见[回收收据]（历史附件已缺失，原路径：`../../results/2026-11-09-template-oci-registry/cleanup/receipt.json`）。临时私钥和凭据没有归档；仅保留公有测试证书和摘要，日志移除 upload state 与敏感字段。这些为本轮创建后回收的测试副本，不冒充对原磁盘基线的额外净收益。

实际 ARM CLI 的完整安装包流程、显式跨文件系统 workspace、独立 registry 的完整新包流程及指定服务器 imported-template cold/warm 仍在后续候选验收范围；本轮 ARM 证据是同源码函数和静态编译，独立 registry 五模板流程由 x64 CLI 执行。原 API-04 KVM、功能/性能/64 MiB/allocator A/B/运维/长稳与正式发布保持开放，K8s 和过期公共 TLS 继续暂缓。

后续集成见[rc78完整包记录](2026-11-09-oci-rc78.md)：同字节CLI已进入83/68文件双架构包，完整CI、实际x64安装/跨文件系统workspace及ARM51组通过。独立registry的五模板流程继续复用本阶段相同CLI的证据；指定机实际导入模板cold/warm及原完整门禁仍待完成。
