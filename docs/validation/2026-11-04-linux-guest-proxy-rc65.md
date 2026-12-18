# Linux guest 代理 rc65 验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-04；状态：rc65 未完成验收，已确认 MCP 功能缺陷，修复候选为 rc66。设计：[ADR-0059](../adr/0059-linux-guest-proxy-leases-and-signed-capabilities.md)，[接线自评审](../reviews/2026-11-04-guest-proxy-leases.md)。原 NET-01、全部功能、E2B 和性能/内存目标继续跟踪，不能用本批 Linux 代理代替其余后端/网络模式。

## 实现

显式 `network=proxy` 使用 guest 127.0.0.1:3128、virtio-vsock CID 2/port 5001、每 VM root launcher Unix relay 和独立非 root egress，始终无 NIC。冷启动明确 boot 参数，warm pristine 无租户 listener，唯一领用的 prepare 后才启用；Destroy 关闭并等待转发后归还 UID，已使用 VM 不回池。租户身份不由 guest 提供，VMM Unix peer UID 必须匹配专属身份。

Linux manifest v3 签名 `vsock-proxy-v1`，旧 Linux v1/OSv v2 不自动启用。API、Python/Node SDK、MCP 由签名能力、租户政策和 live egress 共同控制。session 返回网络与 cold/warm 模式。新增静态 `osv-http` 客户端和固定公共 CA 文件，可实际验证 guest 内 HTTP/HTTPS、额外私有 CA 和二进制响应；不提供关闭证书验证的选项。Rust agent 保持 musl+mimalloc，Go 客户端使用 Go allocator，不增加动态 libc 或安装依赖。

## 已验证

| 检查 | 当前结果 |
| --- | --- |
| 冻结 296 源文件完整 CI | 通过，见下面复用策略 |
| Python SDK / Node SDK / TypeScript | 39 / 21 命名用例 / 通过 |
| Go 全部项目包、全 internal race、Rust clippy、musl 构建及测试 | 通过 |
| Rust guest 单测 | 39 通过，2 个特权项目在 ARM QEMU 另行执行 |
| 双架构 51 文件测试签名离线包、v3 profile、静态 ELF / SBOM / CA | 通过 |
| 最终 ARM64 离线包无 NIC QEMU | 44 组通过 |
| x64 同包 cold/warm 和核心功能矩阵 | cold 核心通过；guest 在 MCP proxy 本地校验处失败，未继续 warm/lifecycle；见缺陷记录 |

包 SHA-256：

- amd64：`107eeb50e33cc860705983a4a51b6ec4995461d99677c8802f1742eecf2a09c7`
- arm64：`45d8556cae9d846ea39a08d82c33417666059efbb1efb90e5b4cf17208f78624`

ARM QEMU 包含真实 ARM Linux ioctl、guest relay 单测、Unix UID 边界/宿主代理 HTTP/TLS/回收，以及与签名 SBOM 摘要相同的包内客户端实际 HTTP、验证证书的 HTTPS、拒绝不可信 CA。QEMU 只有 loopback/Unix；ARM Firecracker/KVM 验收按用户要求不执行，不能将这些测试当作 ARM 实机 vsock 证据。x64 后续使用实际 KVM VM 和真实端到端 vsock。

## CI 与回归策略

首次 CI 在系统 Python 缺少 IRI validator 时停于环境检查，改用项目内固定验证 venv；失败日志保留。后续完整 CI 已通过 Python/Node、普通 Go、MCP/egress 实进程、Rust 等前序检查，race 在旧 TTL 测试中发现“API 行已消失”等同“配额已释放”的观察错误：与 Info 查询并发时，清理未确认应按既有设计暂留配额。仅修正测试以观察 fake owner close 回执和实际 semaphore 释放，未更改生产回收逻辑，定向 race 3 次通过。

对比全部源码，确认只有该测试和两个 ARM 验证夹具改变，复用已通过的顺序 CI 前缀，再执行整个 internal race 和原脚本全部剩余 clippy/编译/musl 检查，完整覆盖后通过。前缀失败、续跑原始日志与前后摘要分别保存，没有把失败记录改写成通过。

CI 后仅加强四个 KVM 验证脚本：使用真实配置的 run_root、关联审计与实际 PID/start ticks/UID/socket、等待网络命令真正结束、用 2 秒关闭观察区分 10 秒夹具网络期限，并让旧核心 API 用例显式接受该夹具已开启的新能力。产品/SDK/包载荷源码保持不变，记录于 post-ci-validation-amendment.json，避免为夹具变化重复完整回归。实机受影响核心矩阵只在此冻结候选执行一次。

## 依赖与清理

最终实际依赖保存在项目：`assets/allocators/mimalloc/artifacts/rc65-r4`、`assets/offline/candidates/rc65`、`build/linux-http`、固定公共 CA、QEMU kernel/modules。构建溯源自动记录全部 Rust 模块，避免手工清单漏掉新增模块。

已确认结束并归档日志后，删除两份 QEMU 临时副本和三份未用于候选的预构建副本，共 551,089,745 字节；必要依赖和既有签名回滚包保留。服务器夹具和最终重复副本清理将在实机验收后核对。证书续期/域名 TLS 按用户要求延后，完整生产与性能门禁继续未通过。

原始证据目录：[results/2026-11-04-guest-proxy/rc65]（历史附件已缺失，原路径：`../../results/2026-11-04-guest-proxy/rc65/ci-receipt.json`）。

## 实机发现与后续候选

rc65 基础 API 28、session 26、job 输入双语言各23、MCP 29、host fetch 28及原生 SDK 通过。两次 guest 夹具的已通过检查与失败均保留：初次在 TTL 后遇到既有 API 15 秒清理配额隔离；加强夹具观察后，下一次完成26项再遇到真实 MCP 错误——网关错误地使用依赖 launcher 私有出口路径的部署校验。未将部分通过当作本批完成。

rc66 拆分参数与服务端部署校验，加入经认证 API 的 job/session 转发回归；新候选完整 CI（297源文件）和实际 ARM64 离线包 QEMU44组通过。x64 同 rc66 包重新验证，结果见后续验收记录。rc65 不作为回滚候选；继续保留已验收 rc64。原始 KVM 失败、核心报告与夹具退役证据已归档至 `results/2026-11-04-guest-proxy/rc65/kvm-defect.json` 和 `rc65-r3-evidence.tar.gz`。
