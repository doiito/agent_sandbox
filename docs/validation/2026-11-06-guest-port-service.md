# 会话端口服务与宿主通道组件验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本批完成 [ADR-0080](../adr/0080-session-port-relay-and-preview.md) 的 guest TCP 服务、PID1 授权和宿主帧协议组件。NET-02 仍在进行中；会话管理、租户端口策略、可信 launcher、API、隔离 HTTP/WebSocket 预览、双 SDK/MCP 和新候选同包验收尚未完成。当前对外功能基线仍为 [rc74 测试签名包](2026-11-06-code-template-rc74.md)，不包含本批变更，未正式发布。

| 检查 | 结果与范围 |
| --- | --- |
| Rust 原生测试 | library 30、main 56、编译失败文档用例1通过；其中端口核心19项。另6项需要 VM 的测试在原生运行时忽略，不能记为通过。最终日志见[原生回归]（历史附件已缺失，原路径：`../../results/2026-11-06-guest-port-service/logs/port-service-guest-tests-r2.log`） |
| Rust 静态检查 | [Clippy]（历史附件已缺失，原路径：`../../results/2026-11-06-guest-port-service/logs/port-service-clippy-r4.log`）全部 target、警告作为错误，通过。前置检查的告警与修正前测试失败日志保留 |
| x64 实际 PID1 QEMU | [最终凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-guest-port-service/amd64-r2/receipt.json`）、[原始串口日志]（历史附件已缺失，原路径：`../../results/2026-11-06-guest-port-service/amd64-r2/qemu.log`）：9组通过；生产 helper 静态 musl 编译通过，实际测试 init 与 helper ELF 按摘要留存 |
| aarch64 实际 PID1 QEMU | [最终凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-guest-port-service/arm64-r2/receipt.json`）、[原始串口日志]（历史附件已缺失，原路径：`../../results/2026-11-06-guest-port-service/arm64-r2/qemu.log`）：同样9组通过，实际产物与源文件绑定。ARM KVM 按用户要求不作为门禁 |
| Go 宿主通道 | [定向及相邻回归]（历史附件已缺失，原路径：`../../results/2026-11-06-guest-port-service/logs/port-service-host-regression-r2.log`）：端口10组、40个叶用例，以及相邻6组全部通过 race 检查；实际 Unix socket 验证帧、背压与独立控制。这里的 guest 对端由测试夹具实现，不代表真实 vsock/API 全链路 |
| Go 编译与检查 | aarch64 Linux 的 sandboxd、launcher、MCP 三个生产命令编译通过；sandbox 包 vet 通过。项目无新增第三方依赖，Rust 使用离线锁定依赖 |

双架构 VM 各验证：只有 loopback 且没有 NIC/egress 环境；legacy 有效 ping 后授权；二进制数据及半关闭；真实 Bash 命令期间独立转发；shutdown 后撤权和回收；prepared binding 和只读 input；错误主通道 binding 导致撤权；一次性 job 不获得拨号权；无主通道流量时硬租期仍关闭连接；并行命令退出后没有 workload cgroup 遗留。首组记录与 Rust 测试名称同一行，其余8组另起行，完整9组均从原始串口记录核对。

QEMU 使用无 NIC 的 TCG、256MiB 验证夹具，以 Unix socket 注入生产端口服务，经过真实 PID1 主处理逻辑和真实 guest loopback TCP。它没有验收 vsock 接入、x64 KVM、新离线整包或生产内存。两架构最终夹具总耗时约4.73秒，包含整个测试过程，不能当作 cold/warm 启动延迟；原性能门槛保持不变。

实现复核发现，输出端背压时取消可能正好发生在 DATA 帧只写出一部分之后。此时追加 FINISHED 会把终态 JSON 混入应用数据。修复后只在帧边界发送 FINISHED；帧中断时关闭传输，独立 info 控制通道保留 TCP 已关闭后的终态与实际字节计数。新增真实小发送缓冲测试确认已进入部分写状态，取消后1秒内回收，不拼接 JSON；宿主将缺少完整 FINISHED 的断线作为结果未确认，要求按已知 ID 查询。修正前后两轮 QEMU 证据分别保留，只有 R2 对应最终源码。

宿主使用独立的端口控制连接；数据写入背压不会占用取消通道。DATA 最多16KiB，每方向最多64MiB，握手最多4096字节，连接最多300秒且不超过 owning session 生命周期；显式 EOF 与物理关闭分开。终态必须匹配 ID、端口、计数与半关闭状态。旧 profile 和默认配置继续不声明端口能力。

按用户要求，本批只检查普通认证边界所需的绑定、隔离、额度、期限和清理，不添加增强安全审计前置。功能及既定性能合格、一般安全性达标后发布；K8s 暂缓，域名证书验收继续按既有决定延后。

[阶段凭据与全部证据摘要]（历史附件已缺失，原路径：`../../results/2026-11-06-guest-port-service/phase-receipt.json`）保留原生/宿主日志、四轮架构夹具的输入快照、真实 ELF 和校验值。[清理记录]（历史附件已缺失，原路径：`../../results/2026-11-06-guest-port-service/retirement.json`）确认所有 QEMU 已终止并核对归档后删除4份可重建验证目录，释放56,467,456字节；真实库、运行时、签名发布包和原始 busybox/Bash/kernel 均保留。
