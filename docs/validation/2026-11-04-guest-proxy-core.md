# Guest HTTP/HTTPS 代理宿主核心验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-04；设计：[ADR-0058](../adr/0058-guest-proxy-over-vsock.md)，[自评审](../reviews/2026-11-04-guest-proxy.md)。本批按功能优先与一般安全推进，只验收宿主代理核心和 launcher 协议，guest 代理与 VM 生命周期接线继续实施。最终基线离线包仍为 rc64；本批没有生成或替换离线发布包。

## 实现与行为

- 新增 opt-in `guest_proxy` 配置。私有 Unix 服务通过实际连接的 SO_PEERCRED 验证 root launcher，固定 tenant、VM、lease 身份；普通非 root API 不能自报身份获得此入口，原 fetch 仍需 Bearer。原配置缺省关闭新入口。
- HTTP absolute-form GET/HEAD/POST 等复用已有 origin、全部 DNS 答案检查和固定 IP egress 引擎。支持二进制 body，删除代理和逐跳报头，单连接一个请求，明确关闭。
- HTTPS CONNECT 先校验 origin/IP，再读取实际 ClientHello 的可见 SNI，匹配后才拨号。Go TLS 解析器支持 TLS 1.2/1.3，透明转发原始握手；IP literal 接受空 SNI。客户端验证上游证书，代理不能读取 TLS 内部 Host/path，不宣称解密审计。
- 独立全局和租户并发/速率、16KiB 报头/ClientHello 上限、请求/响应或隧道双向字节和总期限限制。审计写入 tenant/VM/lease/origin/IP/结果/字节，排除凭据、path/query/body。EOF、超限、取消、SIGTERM 关闭两侧，并等待转发、审计与名额释放完成。

当前打包 VMM 为 Firecracker v1.16.1；已核对该版 [guest 发起 vsock 映射](https://github.com/firecracker-microvm/firecracker/blob/v1.16.1/docs/vsock.md#guest-initiated-connections)支持后续每 VM listener 设计。当前测试未把 Unix 测试连接当作实际 guest-vsock 证据。

## 验证结果

完整原始记录位于 [results/2026-11-04-guest-proxy/core]（历史附件已缺失，原路径：`../../results/2026-11-04-guest-proxy/core/acceptance.json`）。冻结 127 个 Go/核心实现及验证输入文件，验证前后 SHA-256 一致。

| 范围 | 结果 |
| --- | --- |
| 项目全部自有 Go 包 `cmd/... internal/... tests/...` 测试与 vet | 通过 |
| egress 与代理 race 检查 | 通过 |
| amd64/aarch64 静态 egress 服务编译、ELF 架构与无动态加载器检查 | 通过 |
| aarch64 无网卡 QEMU，真实 HTTP/TLS/IPv4/IPv6/Unix 功能 | 20 组通过，无 skip |
| amd64 实际非 root 生产 egress 进程、root launcher 客户端 | 8 项通过 |
| 文档链接、连续 58 ADR 与原 40 需求 ID | 通过 |

进程测试运行 root 管理配置和 UID/GID 65534 服务，真实本机 HTTP POST 二进制回传、HTTPS CONNECT 客户端证书验证、SNI 拒绝、无网络授权租户拒绝、读报头期间并发限流、SIGTERM 回收和持久审计。环境中的 HTTP_PROXY/HTTPS_PROXY 指向不可用地址，链路仍走明确代理策略。测试临时凭据/Unix socket/子进程已删除或结束，只有无敏感内容的审计、日志、摘要和最终双架构核心二进制保留在项目。

已按日志摘要和进程结束状态核对后删除三份 QEMU 临时副本及语法检查缓存，释放 106,725,823 字节（约 101.78MiB），见 [清理记录]（历史附件已缺失，原路径：`../../results/2026-11-04-guest-proxy/core/cleanup-receipt.json`）。实际 QEMU kernel、busybox、已有发布包和最终双架构核心程序继续保存在项目。

首次 QEMU 夹具缺少 `/dev/null`，测试进程未启动；补齐 devtmpfs 后通过。首次 Go `./...` 包选择包含未修改的 osv-upstream 演示程序，其 gccgo C 文件与格式告警不适用于本构建；改为仓库原自有包范围并纳入全部自有 tests 后通过。失败原始日志保留在 results 下 `pre-freeze/`，未修改上游示例或把失败改写为通过。

## 后续与门禁

guest loopback listener、实际 vsock 转发、签名能力、冷/热 VM 领用和 Destroy/TTL 绑定尚未接线，`network_egress=false`、guest `network!=none` 仍拒绝。接线后才在新冻结候选执行同包 x64 cold/warm KVM 与 ARM64 QEMU 验收；不得复用本批核心测试冒充 VM 工作流验收。OSv、SOCKS/private/TAP 网络、端口预览和原其余功能仍开放。

NET-01、全部原始目标、完整性能/内存门禁、生产验收继续为 false；E2B 仍 22/34、目标 28/34 不变。证书续期按用户要求延后。本批未扩展全面 CVE/fuzz 等安全增强前置。
