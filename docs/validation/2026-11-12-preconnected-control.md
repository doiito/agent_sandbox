# 一次性 pristine 控制连接：rc86 功能验收

按 [ADR-0102](../adr/0102-preconnected-pristine-control.md)与[实施前自评审](../reviews/2026-11-12-preconnected-pristine-control.md)推进。此前 Linux warm 千次结果的 p95/p99 不达 8/10 ms；本次提前完成无租户 CONNECT，绑定、输入冻结、归属持久提交和审计仍在 warm 计时内。

## 当前实现

`vmInstance` 原子持有一条有界 idle 连接，健康或 prepare 独占取走，共用原 Linux transport 的验证、编码、响应和不确定发送规则。短建立上下文成功后移交到 VM 生命周期，消费时重置为当前 RPC 的取消与截止时间；销毁同步关闭空闲 FD，无需持有 `controlMu`。长前台操作期间到期前维护仍受原四个健康检查槽约束。仅 Linux 且健康间隔不超过 1 秒时启用；原 guest、OSv、持久 lease、一次性 VM 和配额协议保持。

原 rc85 的 969 个 Go/模块输入、源码归档和两个精确签名宿主二进制已核对并保存在 `assets/host-comparisons/preconnected-control-r1/baseline/`，不依赖临时目录。后续性能对照使用该基线，不重新编译旧版本。

## 定向检查

真实 Unix socket 与原 fc-agent/v3 解析路径检查已完成，`results/2026-11-12-preconnected-control/host-r1/targeted-race.jsonl` 中 58 项测试及子用例通过，包耗时 8.422 秒，无失败或 race 报告。覆盖：

- CONNECT 在任何 tenant 帧之前完成；建立上下文取消或旧截止时间不影响当前 RPC。
- 健康 ping 消费并重建本 VM 的连接，prepare 只发送一次，输入与完整 nonce 不丢失。
- 缺失、过期、不同 endpoint/port、取消和跨 VM 引用均在发送前拒绝；不能关闭别的 VM 的有效连接。
- prepare 发送后丢 ACK 或取消仍标为不确定，原领取失败、销毁后重选和禁止重试用例保持。
- 生命周期取消和消费竞态实际 EOF；持有控制锁且取消回调被阻塞时，Destroy 仍同步关闭连接。
- 前台期间仅必要健康维护例外，四工作槽上限保持。

初次在受限环境执行时 Unix socket 的 `setsockopt` 被禁止；随后在获准宿主环境执行。以上检查不是 KVM 或真实 guest 功能证明。

## 同候选全链路

`2026.11.12-rc86` 绑定 1950 项输入，完整 `scripts/verify.sh ci` 及两架构构建一次完成，共 402.502 秒。普通 Go、race、vet、Rust 测试/clippy、静态 musl/mimalloc 链、SDK/契约/发行检查通过；构建期间输入未变。guest、内核和镜像延用原项目内资产，模块依赖未变。

| 签名离线包 | 载荷文件 | SHA-256 |
| --- | --- | --- |
| x64 | 90 | `7b31440491b1e780a4593afd29fb64249f681cb535ed0cbaf5d41549d906a1aa` |
| aarch64 | 75 | `e8a59fe2ef8a854f753ee0fa6fa28a1c97ede73bc0313a695f5087abe3251eae` |

证据位于 `results/2026-11-12-preconnected-control/`：

- `candidate-r1/receipt.json` 绑定源输入、构建日志、SBOM、完整载荷与两套签名包。
- `rc86-installed-amd64-r1/receipt.json`：0077 umask 安装、90 项文件摘要、UID 65534 的实际 API 与独立 Python gRPC 客户端、TLS HTTP/1.1/HTTP/2 和原生 gRPC 通过。首次选择的验证 venv 缺少 `cryptography`，模块导入先于 API 启动失败；原环境失败记录保留，换回原已具备依赖的解释器并复用安装目录后通过，没有重建或重新安装候选。
- `rc86-arm-r1/receipt.json`：aarch64 真包无网卡 QEMU 59 组通过，包括原 58 组和在 ARM 上实际执行的新预连接协议测试；不是 ARM KVM 结论。
- `rc86-kvm-packet/kvm-reconciled.json`：106 指定机四个原始任务单次成功，原 15 套/516 个命名用例及 44 个 gRPC 用例逐项核对；每套 90 项安装摘要、原 case 名称与顺序、真实 vsock、租户/取消/配额/恢复和清理通过。`host-post-kvm.json` 独立复查 15 个目录无进程/FD/挂载引用、服务/VM/凭据/重复安装残留，专属空 cgroup 已退出。

## 超过 guest 读超时的真实维护

`maintenance-r1/` 保留独立任务 `rc86-control-maintenance-r1` 的原计划、源码、日志与业务结果。验证器以 overlay 添加测试，不写入产品源码；971 个 Go/模块输入与冻结候选逐字核对，实际使用同一签名 guest、原 scratch、限额和 1 秒健康间隔。临时保持原 foreground 计数 **6200ms**，超过 guest 的 5 秒读超时，然后通过正常 session 方法领取 **同一台原 VM**，实际执行命令并核对 `/input` 只读。

结果通过；任务 InvocationID `8b46fb962b07464f8472d01275afe410`、MainPID 0、输入未变且无重放。`business.tar.gz` SHA-256 为 `682ee580435334aa05259cbef01c0fbff0e58c84f6302f0e26f9c14bf29f6d1b`。独立 `host-post.json` 确认服务终态、cgroup/安装副本/凭据不存在且无引用，宿主原 swap 禁用条件保持。测试中的 foreground 保持是验证控制点，不是公开 API 性能样本。

## 清理与尚待完成

`retirement-copies/receipt.json`：三份本地打包/安装副本的 255 个文件均与保留的签名包核对，宿主 279 个进程检查无引用或拒绝后删除，按分配块估算回收 2,657,140,736 字节（约 2.47 GiB）。真实依赖、基线二进制、发行包与失败/验证证据保留在项目内。

当前支持范围的完整功能基线推进至 rc86，仍为测试签名候选。性能需继续用同配置真实 API 对照确认，报告 warm、完整 HTTP、ready 等待、供给、FD/内存及失败；正式门禁仍要求每必要路线至少千次合格样本及原隔离/恢复用例。当前没有新增性能通过、mimalloc 整体收益或正式发布结论，原 40 项其余未完成要求保持。
