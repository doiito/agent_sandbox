# Linux guest 代理接线自评审

日期：2026-11-04；关联 ADR-0058/0059，实施核对在冻结候选 CI/E2E 前完成。

- v1 Linux/v2 OSv 验证规则保留，新 v3 明确只允许 Linux 和 `vsock-proxy-v1`。构建源哈希/真实 rootfs agent/签名模板绑定，warm probe 再检查 guest proxy revision，不让旧模板凭配置广告能力。
- root launcher 从可信 API 取得 tenant，持有不可变的 VM/lease 身份。guest 仅发 HTTP；每 VM Unix listener 检查实际 VMM UID，另一 UID 即使能打开文件也被拒绝。目录 FD 保持到 listener 关闭，避免长路径及 FD 提前复用。
- 冷启动明确 boot 参数启用；pristine 启动既不带 tenant 网络参数也不创建 listener。prepare 失败、领用取消、root listener 创建失败都销毁该 VM，绝不回池。
- VM Destroy 先取消并等待 listener、转发结束再归还 UID。accept 退出后才等待 worker，避免 WaitGroup Add/Wait 竞争；服务端 hijack 另外跟踪关闭。开发定向测试发现取消时写入 503 与关闭有竞争，已改为 owner context 取消时直接结束连接。
- guest 线程/连接均有上限，socket 带 CLOEXEC，TCP/vsock 和宿主转发均有期限。ARM musl 的 ioctl request 类型与 glibc 不同，使用目标推断转换；加入 QEMU 显式 ioctl/无端点失败验证。
- 最小 Linux 原先只有 BusyBox/Bash，增加静态 Go `osv-http` 和固定公共 CA，证明实际 guest 的端到端 TLS/二进制流。客户端明确使用代理，避免 Go 默认绕过 loopback 目标；证书始终验证，私有 CA 只能显式追加，不添加 skip verify。Go 客户端使用 Go allocator，Rust agent 继续 musl+mimalloc。
- 原生 SDK 和 MCP 参数由 live tenant capability 控制；API 再校验服务政策，egress 执行最终 origin/DNS/IP/SNI/额度规则。网络模式和 cold/warm 信息随 session 查询返回。egress 停服拒绝新代理 VM，既有 VM 文件/命令不受出网服务依赖。
- rc65 实际 KVM 发现 MCP 把部署校验用于本地参数检查，因没有私有出口路径而误拒绝 proxy。rc66 将参数校验独立出来，网关检查 live capability，服务端继续检查部署和签名/租户政策；加入经认证 API 的 job/session 转发及关闭能力的回归测试，并拒绝 session exec 修改网络模式。guest、rootfs 与 SDK 无变更。
- 完整 CI、同候选 cold/warm KVM 与 ARM QEMU 才能验收本批 Linux 路径；只做一次冻结后的受影响核心矩阵，不将本地 TCP/Unix 测试当作 guest-vsock 实机证据。NET-01 其余后端/模式和原完整目标保持未完成。
