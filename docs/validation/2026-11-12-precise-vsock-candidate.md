# 精确客体监听等待：rc87 完整功能验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0107](../adr/0107-precise-vsock-accept-timeouts.md)及[完整候选自评审](../reviews/2026-11-12-precise-vsock-candidate.md)，在已有定向功能与实际空闲池 CPU 收益证据后，集中完成一次新候选回归。当前支持范围的功能基线推进到 **2026.11.12-rc87 测试签名候选**。本批不增加正式性能通过或完整原需求完成结论。

## 真实资产与完整 CI

使用原构建器生成 x64/aarch64 的 v2 静态 bundle，保存实际 mimalloc C3.3.2/secure=4 静态库、System supervisor、链接映射、许可证、工具链和全 Rust 源码摘要。两个架构各重建基础 rootfs 与完整代码/推理镜像，通过提取字节、文件清单、完整 ELF 闭包和来源检查。新 guest 字节与之前定向验收一致：x64 `e879b4c386c6932ef06631983c140498f705cc9a02bd977f22b10a731f568538`，ARM `b867f6812c5290591f74aeca47daa5476771e7f51ea4c4172959818c4cee176a`。

实际依赖保存在项目 `assets/allocators/mimalloc/artifacts/rc87-poll-r1/`、`assets/offline/candidates/rc87-poll-r1/` 和 `assets/runtimes/linux-code/images/rc87-poll-r1/`。/tmp 仅作编译或验证缓存；发布不依赖这些缓存。

稳定后冻结 **2039 项输入**，包括新 Rust 测试、整包 ARM 测试、嵌套 C 库/许可证和签名公钥。原 `scripts/verify.sh ci` 一次通过，普通 Go、race、vet、Rust 测试/clippy、静态 musl/mimalloc、SDK/协议/ABI/发行检查均完成；随后同一冻结输入生成两包，总计 274.017s，构建后无输入漂移。[构建回执]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-candidate/candidate-r1/receipt.json`）

| 测试签名离线包 | 载荷文件 | SHA-256 |
| --- | --- | --- |
| x64 | 90 | `eeb0438dd8a064dc5dd055999cfa7dcb38366a7a6f5d329fde7b46a86d9fc104` |
| aarch64 | 75 | `545831fcc997bc8a30f94c1f530d0d5402942d1e355338c6c6509e5d5c4242cb` |

保留原 proxy/watch/ports/inference/Linux code，以及 x64 OSv science 特性。默认及各模板 manifest、SBOM schema、实际链接模块/许可证、独立 bootstrap 和 Python/Node SDK 源均核验。

## 同包功能与 E2E

| 验收 | 已证明范围 |
| --- | --- |
| x64 严格安装 | 0077 umask 安装，90 项摘要与签名包一致；UID/GID 65534 实际 API、TLS H1/H2、独立 grpcio C core、45 个方法及认证/错误/停止行为通过。该进程检查使用独立 launcher 夹具，真实 VM 由下方指定机验证。 |
| ARM 无网卡 QEMU | 真包验证/安装、SDK/MCP、协议/文件/会话/代理/推理/OCI/遥测及资源管理等原 59 组保留；新增一组实际运行 4 个 accept 边界用例，共 **60 组**。输入未变，正常退出；ARM KVM 按用户范围暂缓。 |
| 指定机原功能矩阵 | 四个固定 ID 任务各执行一次；原 15 套、516 个原命名用例与顺序逐项保持，加 44 个 gRPC 用例，共 **560 个**。包括 Linux/OSv、cold/warm、SDK/MCP、代码运行时、模板选择、端口、推理与 OCI；每套实际安装 90 项载荷核对。 |
| 跨读超时维护 | 额外原维护专项保持 foreground **6200ms**，超过 guest 5s 读超时；同一台原 VM 仍实际 warm 领取，绑定后执行只读 input。真实签名 guest、同 VM、只读结果与清理分别核对，不作为性能样本。 |

[x64 安装]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-candidate/rc87-installed-amd64-r1/receipt.json`）、[ARM 整包]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-candidate/rc87-arm-r1/receipt.json`）、[原矩阵独立核对]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-candidate/rc87-kvm-packet/kvm-reconciled.json`）、[最终功能验收]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-candidate/functional-acceptance.json`）。

| 真机原任务 | InvocationID |
| --- | --- |
| rc87-inference-r1 | `2a858c48d5d648edb996fe7eed2583cb` |
| rc87-regression-r1 | `6d7957e783b74899a127f4964f2a0472` |
| rc87-catalog-r1 | `46129ea6233e4079bb16b58e737a4078` |
| rc87-oci-r1 | `d4cb75790304422d91dc0cbd22cc96e7` |
| rc87-control-maintenance-r1 | `27eab050bcbe49b7903c25fb0dab4e27` |

五个任务均终态成功、MainPID=0、输入未变且无重放。维护业务归档 SHA-256 为 `860fbcedbcb087f0e147d2872fb7cbdcb58636b7b76136c0001a02424143aef5`。原 15 目录及维护目录的服务、VM、cgroup、凭据、重复安装和进程引用均独立检查通过，宿主原 swap 禁用条件保持。

## 原失败、验证修正与清理

ARM 首次 bundle 构建在受限环境中无法调用现有交叉编译后端；保留原失败，获准环境仅补 ARM bundle 与未执行镜像，已通过 x64 未重建。两架构新 ELF 与此前定向验收一致。

原 SSH master 在主上传途中失效。使用此前授权的账号重新认证后，先证明服务器上的 19,726,336 字节文件是同一原包的前缀，再续传；完整输入和发行签名核验后才首次提交业务。没有重建候选或重放任务。

复用验证器的三个旧常量/准备假设单独处理：Go 输入增加两份私有 Go 检查源码后从 971 变为 973，维护准备器复用已经存在且字节相同的原准备文件；清理器的 ARM 59 组检查扩展为原 59 组加新一组的确切集合；宿主终态观察器改为读取冻结候选摘要，保留其原 rc86 摘要断言失败。原冻结源码均未改写，实际包装器/准备源码和失败另存并绑定摘要；这些修正不改变产品、原测试用例或 worker 执行，未重复 canonical CI 或真机业务。

三份本地打包/安装副本的 **255 个文件** 与保留签名包逐项核对。受限进程视图仅有两进程，随后在宿主视图检查 291 个进程，零引用、零拒绝，再删除副本；按分配块估算回收 **2,657,243,136 字节，约 2.47 GiB**。实际项目依赖、签名包/bootstrap、原始结果和失败证据保留。[清理回执]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-candidate/retirement-copies/receipt.json`）

## 性能与原范围

[此前同源引用 API 对照](2026-11-12-precise-vsock-api.md)支持空闲 CPU 修正：每 VM 5s 观察均值由 5.2685%→1.2396% 核，降低 76.47%。该批每函数仅 256 个正式请求，新函数 warm=3.299/9.473/18.230ms，未达到 5/8/10ms；本次完整功能验收没有新增启动分位数。

下一步按原计时、宿主与样本要求验证同一 rc87 的正式性能。原四必要路线、每路千次、18 项启动隔离/恢复用例、资源/长稳、同任务比较、整体 mimalloc 实际收益及原 40 项其余未完成要求继续开放；功能基线推进不等于全部需求或正式发布完成。K8s、扩展安全审计和公共域名证书续期仍依用户范围暂缓。
