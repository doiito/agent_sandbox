# rc75 离线端口与预览功能验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

rc75 是测试签名候选，已完成本页双架构离线与 Linux 端口/预览功能验收。正式发布继续等待原启动性能、64MiB、真实任务分配器 A/B、长稳和其余需求门禁。K8s 与公共域名证书验收按用户要求延期，一般安全基线继续执行。

| 候选 | 文件数 | SHA-256 |
| --- | --- | --- |
| [linux-amd64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.11.07-rc75-linux-amd64.test-signed.tar.gz`） | 79 | a89443aa871e904aa700fccb5d3c053ff1ed02b4c7a92f312a0b034fd7e2777d |
| [linux-arm64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.11.07-rc75-linux-arm64.test-signed.tar.gz`） | 65 | fd425e00a590057a37e335f961f29a013ff84a305735fb7da60630402fa2312f |

两包包含源绑定的 musl/mimalloc helper、基础镜像和独立代码镜像，Linux 默认与代码 profile 显式签为 v6。五份实际 profile 的签名及官方 BOM schema 通过。预览手册随包签名，SDK 无第三方运行库依赖；实际库、运行时和镜像保存在项目目录。部署配置和内部 DNS/TLS 要求见 [离线预览手册](../PREVIEW.zh-CN.md)。

| 验收 | 结果 |
| --- | --- |
| 完整 CI | [507 输入冻结后通过]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-candidate/ci-receipt.json`），273.423 秒；Go/race/vet、Python98、Node77/类型、Rust/Clippy/musl、文档及原门禁检查通过 |
| 实际 guest QEMU | [两架构各 44 组、共 88 组]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-candidate/guest-qemu-receipt.json`）：监督器12、命令管道7、代码服务16、端口9；每个生产 helper 摘要与新候选资产一致 |
| ARM 实际离线包 | [无网卡 QEMU 48 组通过]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-candidate/arm64-qemu-receipt.json`），覆盖签名、安装及实际 ARM 程序；ARM KVM 按用户要求不作为前置 |
| x64 同包 KVM | [最终 7 个独立夹具通过]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-candidate/kvm-r5/kvm-receipt-r5.json`），每个安装后均核对全部79文件。包含原 API/会话与双SDK/MCP回归、代码 cold/warm、显式代码模板 cold/warm、端口/预览 cold/warm |
| 实际端口/预览 | cold/warm 各28项：Python204800字节二进制双向传输、半关闭/终态，Node原生通道与授权，MCP原生二进制及旧协议按ID查询；两个真实VM、租户及来源隔离，HTTP/WebSocket二进制、单次bootstrap、撤销/会话关闭和进程退出 |
| 真实 SIGTERM | 生产 API 收到 SIGTERM 后退出，活动 WebSocket 与原生通道关闭；随后清理独立测试根的 launcher、VMM、目录和 cgroup |
| 一般安全 | 原有 mTLS、TLS1.2拒绝、Bearer/租户边界、非root、seccomp/caps、无NIC和输入路径约束继续通过；原回归观察14台VMM后目录/cgroup/进程零遗留 |

QEMU 的端口与代码服务使用 Unix socket 注入生产服务，未记为实际 vsock；x64 同包 KVM 另行覆盖真实 vsock。ARM 包夹具的6144MiB是容纳完整发布包的验证机器内存，所有 QEMU 耗时均不作为产品启动或64MiB证明。预览的真实 Chromium Cookie/来源检查承接 [宿主核心验收](2026-11-07-preview-core.md)，本次另用生产进程和真实 VM 验证 TLS 浏览器入口与回收。

服务器先验证上传和精确重建后的整体候选摘要，再安装运行。第一轮原有回归已经通过；后续修正三份验收脚本：代码测试从写死v5改为对照包内签名manifest的v5/v6；测试服务先写入workspace文件再启动，遵守命令参数不含控制字符的合同；就绪行跨输出帧累计。最终实测每个就绪行使用1或2帧。新增实际MCP端口检查，原产品/打包输入保持一致，原完整CI输入及后续验证源码均有独立摘要。已通过的五组回归复用，失败记录保留在 kvm-r1/r3/r4，最终端口检查在 kvm-r5；没有因测试修订重跑全部CI或重建包。

ARM 首次调用将模块目录传给不需要它的监督器，参数检查在启动前拒绝；代码服务首次选择了不带order.json的通用目录，改用已封存的code-service-modules后续跑未完成项。已有通过项未重复运行。全部原始日志、输入和验证ELF归档保留。

本轮清理已结束的 QEMU 工作树、验证包展开目录、ARM测试编译缓存、旧本地安装，以及不再被当前门禁引用的 rc71～rc73 包和旧展开大文件。清理规则见 [产物回收](../ARTIFACT-RETENTION.zh-CN.md)，逐文件证据见 [旧产物清单]（历史附件已缺失，原路径：`../../results/2026-11-07-obsolete-cleanup/receipt.json`）、[完成副本清理]（历史附件已缺失，原路径：`../../results/2026-11-07-obsolete-cleanup/completed-copies-receipt.json`）及 [QEMU清理]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-candidate/qemu-retirement.json`）。实际依赖、rc75、rc74与当前E2B仍引用的rc70保留；共享磁盘整体变化不归因于本项目。

本轮完成 NET-02 的已设计 Linux 功能范围。E2B 保持28/34，预览接口没有算作get_host。原40项的其他未完成能力与性能门槛继续跟踪，阶段总表见 [phase receipt]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-candidate/phase-receipt.json`）。

历史包已无损归档，表中原tar摘要保持不变；安装前用 `python3 scripts/restore-release-archive.py <原tar文件名>` 恢复。见[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）。
