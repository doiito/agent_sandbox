# rc77 离线候选：CI、双架构构建与 ARM 功能通过

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

rc77 将 [ADR-0082 的观察通道修复](2026-11-07-inference-observation.md)打入新的完整候选。它是测试签名包，尚未替换 rc75 功能基线；API-04 的实际 Linux/OSv cold/warm 链路及同包 KVM 回归仍待验收。

完整 CI 冻结 **901 项**输入，296.291 秒通过；双架构完整构建耗时 99.240 秒，各检查期间冻结输入没有变化。保留[源码绑定]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/source-binding.json`）、源码归档、[CI 收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/ci-receipt.json`）和[构建收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/build-receipt.json`）。

| 架构 | 载荷文件数 | 完整包 SHA256 |
| --- | --- | --- |
| [amd64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.11.07-rc77-linux-amd64.test-signed.tar.gz`） | 81 | `5011c6317ceda02becdfedcb5313e0e0add4f965bb6152365cc0afe264fea564` |
| [arm64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.11.07-rc77-linux-arm64.test-signed.tar.gz`） | 66 | `1ae4e97deefca90764a1ec872339cdf9e27ad71e6ddcf02a6388614fc048b42b` |

完整包验签、实际 SDK 文件与五套模板签名/镜像/BOM 的官方 schema 检查通过。基础 shell 仍为 v6，代码模板及 x64 OSv science 显式使用 v7。实际 guest 镜像沿用已验证的 inference-v7-r2，不把宿主修复写入旧 rc76 包。

ARM 实际完整包在无网卡、6144 MiB TCG QEMU 中完成 **50 组**功能检查，193.208 秒通过，见[收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/qemu-receipt.json`）与[串口日志]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/arm64-qemu.log`）。这证明离线包、安装、签名、已安装模板/SDK、推理 root 函数、MCP、普通代理/TLS、mimalloc、guest shell/文件、pristine/pool 和生命周期的本轮功能；没有在该 VM 中启动 Firecracker 生产签名 guest，验收 VM 内存不作为生产任务内存、64 MiB、性能或 ARM KVM 证据。

已准备 31,301,241 字节压缩传输包，并在本地从保留的 rc76 完整包重建、核对上述 amd64 完整包摘要；见[增量记录]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/transport-receipt.json`）及[上传输入记录]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/upload-receipt.json`）。远端先前控制连接关闭，重新提交既有非 root 账号密码后服务器仍在认证成功前关闭连接；[观察记录]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/ssh-authentication-observation.json`）及原始日志保留。**rc77 尚未完成远端准备，也未开始 KVM 验收**；SSH 问题不能算产品功能失败或通过。

实际 warm 验证使用与所选签名 manifest 和模板名同时匹配的池 readiness 观察器，避免把基础 shell 池就绪当作代码池就绪。该验证副本的[输入修订]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/inference-fixture-revision.json`）已随传输输入绑定；端口夹具仅补充接受 v7 的现有断言，见[端口修订]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/port-fixture-revision.json`）。这些夹具尚未获得 rc77 KVM 通过结论。

验收空档已完成以下回收，具体路径、摘要、宿主引用及结果均保留：

- ARM QEMU 工作目录保留五个去重实际程序及日志后删除，净回收 1,850,712,064 字节；见[QEMU 收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/qemu-cleanup/receipt.json`）。
- rc76、rc77 的四个重复展开 stage 共 294 个文件全部逐字匹配各自保留的完整签名包；272 个宿主进程检查无引用、无权限遗漏，删除后净回收 2,613,727,232 字节，真实依赖与有效基线未变；见[stage 收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/stages-cleanup/receipt.json`）和[包内保留索引]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/stages-cleanup/retained-metadata.json`）。后续需要展开时从保留包恢复。
- 服务器已诊断的 rc76r2 失败安装副本核对 81 个载荷、关闭服务并保留已闭账 ledger/诊断后删除，估计回收 1,289,719,808 字节；见[远端收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc77/rc76-failed-install-r2-retirement.json`）。该空间属于远端卷，不计入本地回收量。

上述本地两批合计净回收约 **4.16 GiB**，不把共享磁盘上其他项目的容量变化归入本项目。产品的原启动性能、64 MiB、真实任务 allocator A/B、容量与长稳门禁仍开放；K8s 和过期公共域名 TLS 继续按用户决定暂缓。当前候选未发布。

后续rc78已完成本地包/导入夹具和精确传输验证，旧rc77压缩上传包及literal已被替代并回收；29份原输入另存归档，literal逐字证明可从仍保留的rc77完整签名包和recipe恢复，见[后续记录](2026-11-09-oci-imported-fixture.md)。历史收据和真实签名包继续保留，rc77并未因此获得KVM通过结论。

历史包已无损归档，表中原tar摘要保持不变；安装前用 `python3 scripts/restore-release-archive.py <原tar文件名>` 恢复。见[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）。
