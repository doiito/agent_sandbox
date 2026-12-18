# Linux guest 代理与 MCP rc66 验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-04；本批 Linux 功能通过。按用户要求优先功能与一般安全，设计见 [ADR-0059](../adr/0059-linux-guest-proxy-leases-and-signed-capabilities.md)及[自评审](../reviews/2026-11-04-guest-proxy-leases.md)。原始完整目标、NET-01 其他模式和性能/内存门禁继续开放。

## 功能与修复

显式 `network=proxy` 使用 guest loopback HTTP 代理 → virtio-vsock → 本 VM root launcher Unix relay → 非 root egress。guest 无 NIC；缺省仍为 none。签名 Linux manifest v3 的 `vsock-proxy-v1`、租户政策和在线服务共同决定能力。镜像内静态 `osv-http` 与公共 CA 支持实际 HTTP 和验证证书的 HTTPS；Rust agent 使用 musl+mimalloc，Go 客户端使用 Go allocator。

冷启动明确启用；pristine 池没有租户 relay，prepare 后完成唯一领用和身份绑定才创建。已使用 VM 不回池。Destroy 等待网络转发退出后释放 UID；取消、TTL、续租、出口停机和重启均经真实 VM 验证。审计关联实际 VM/lease/PID/start ticks/UID/socket，不能只靠配置或模拟端点证明。

[rc65](2026-11-04-linux-guest-proxy-rc65.md)在实机发现 MCP 错把依赖 launcher 私有 socket 的部署校验用于网关参数校验，已授权 proxy 也被提前拒绝。rc66 拆分公开参数校验与服务端部署校验：MCP 使用认证能力和公开限额，API/manager 保持完整部署与权限检查。新增真实 MCP job、proxy session 创建、继承网络执行及拒绝变更模式的测试。rc65 失败证据保留，不作为回滚候选。

## 同候选验证

| 检查 | 结果 |
| --- | --- |
| 冻结 297 源文件完整 CI | 通过，90.510 秒；Go 普通/race/vet、进程集成、Rust/clippy/musl及 SDK |
| Python / Node 命名单测 / TypeScript | 39 / 21 / 通过 |
| 双架构离线签名包、静态 ELF、v3 profile、SBOM | 各51文件通过 |
| 最终 ARM64 离线包，无 NIC QEMU | 44组通过 |
| x64 KVM 基础 API / session / 宿主检查 | 28 / 26 / 观察14台VMM通过 |
| 包内双 SDK 工作区、后台命令、交互输入 | 通过 |
| x64 KVM job 输入，Python与Node各自cold/warm | 每组23项通过 |
| x64 KVM MCP，cold/warm | 各29项通过 |
| x64 KVM host fetch，cold/warm | 各28项通过 |
| x64 KVM guest代理，cold/warm | 32 / 33项通过 |
| x64 KVM pristine warm pool | 29项通过 |
| x64 KVM 双 SDK生命周期 | 各26项通过 |
| 固定E2B矩阵 | 44份新同包报告，22/34，仍低于28项门槛 |

rc66 包 SHA-256：

- amd64：`b54096519554e2c28bde074dd7251c79029abd063351bdda21dfae23caf258a2`
- arm64：`5345c8ffc6dfdb442a62ac6210e38d70d179209f4b223b8a6ce0661e1ae96eee`

包内 guest/rootfs、HTTP客户端、SDK、VMM/kernel与公共CA逐项等于rc65；新候选重新执行完整CI、最终包ARM QEMU及一次受影响x64核心矩阵。三个x64夹具均安装实际rc66包，归档前再核对全部51个文件。QEMU只有loopback/Unix，包含真实ARM ioctl和无端点vsock失败、包内客户端HTTP/验证证书HTTPS、MCP新回归；ARM KVM按用户要求免验，不把它作为ARM真实Firecracker-vsock证据。

初次CI因sandbox禁止Unix socket绑定失败，保留日志后在获准范围完整重跑通过。CI后只加强一个KVM验证脚本，补齐MCP proxy session的实机证据；产品和SDK源码未改，记录于`post-ci-validation-amendment.json`。验收后的文档与E2B证据索引更新另记摘要，不为这些更新重跑实机矩阵。

## 归档与清理

三个rc66夹具和两个已结束rc65夹具均核对四类unit已停止/移除、凭据已删除、无job/cgroup/独占UID进程，安装载荷摘要正确后删除重复release。空的rc65上传预检查夹具也核对退役。服务器清理1,250,234,368字节文件分配空间，硬链接只计一次。

本地保留rc65失败日志、签名元数据和全部通过证据，再删除已结束的四份stage、上传归档和被替代的rc65包/安装器，共849,473,536字节；本批QEMU副本另清理447,692,800字节。此前rc65已清理551,089,745字节未使用预构建/验证副本。真实依赖保留于项目的`assets/allocators/mimalloc/artifacts/rc65-r4`、`assets/offline/candidates/rc65`、`build/linux-http`、固定CA和QEMU kernel/modules；保留最新双架构rc66包及已验收rc64回滚包。

原始证据：[CI回执]（历史附件已缺失，原路径：`../../results/2026-11-04-guest-proxy/rc66/ci-receipt.json`）、[包摘要]（历史附件已缺失，原路径：`../../results/2026-11-04-guest-proxy/rc66/package-impact.json`）、[ARM QEMU]（历史附件已缺失，原路径：`../../results/2026-11-04-guest-proxy/rc66/arm64-qemu-receipt.json`）、[KVM归档核对]（历史附件已缺失，原路径：`../../results/2026-11-04-guest-proxy/rc66/kvm-import-receipt.json`）、[服务器清理]（历史附件已缺失，原路径：`../../results/2026-11-04-guest-proxy/rc66/server-final-cleanup.json`）、[本地清理]（历史附件已缺失，原路径：`../../results/2026-11-04-guest-proxy/rc66/local-cleanup.json`）。

OSv proxy、SOCKS/private/端口预览、多运行时与上下文等原功能继续实现；原2/5/10ms、千次样本、内存和生产门禁仍未通过。域名证书续期与TLS验收继续按用户要求延后；本批不作全面性能提升或生产发布结论。
