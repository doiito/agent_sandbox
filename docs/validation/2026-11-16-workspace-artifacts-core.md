# Workspace 归档核心验收（2026-11-16）

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

状态：核心实现通过；公开接口、SDK 和新发布候选尚未完成。需求 FILE-02，设计为 [ADR-0122](../adr/0122-bounded-workspace-artifacts.md)。[机器回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/receipt.json`）明确记录 `core_target_met=true`、`release_ready=false` 和原始 40 项需求分母。

## 本批实现

Go 宿主验证 `fc-artifact/v1` 的身份、准备绑定、逐帧序号、路径、类型、偏移、大小、终态与 EOF，然后生成确定性 tar 和逐文件 SHA256 清单。最终 tar（含全部开销）不超过 32 MiB；会话最多两个归档（含创建预留）、1024 条目、深度 16、路径合计 64 KiB，读取块最大 512 KiB。内容和归档暂存都在会话 workdir 创建后立即 unlink，由 FD 持有。缓存支持删除、关闭竞争和拒绝晚到发布；取消会主动关闭传输及暂存 FD。

Rust guest 通过独立 vsock 5005 服务导出目录/文件，使用 FD 相对遍历及有界分帧，不消耗主控制端口的 100 次请求预算。单个服务线程顺序处理传输，无分离 worker。拒绝链接、特殊文件、跨文件系统和非法路径；使用 inode/大小/mtime/ctime 与最终重遍历检测普通文件变化，不承诺运行中工作区的原子快照。准备授权在主控制 ACK 前更新，one-shot/pristine/失效状态不授权，关闭会撤销。

v8 签名配置增加 `workspace-artifacts-v1`，组合已有 v1–v7 校验器，保留 code、port、proxy、watch、inference 的原约束。旧模板不会隐式启用。Session 创建、缓存读取、删除和生命周期已接通宿主内部方法；可信审计在归档可见前完成，日志只含 ID、状态及计数，不记录文件名和内容。全部使用现有依赖和标准库。

## 验收范围

| 环境 | 结果 | 证据 |
| --- | --- | --- |
| 本地 Go 与受影响模板回归，含 race | 24 个顶层测试，含子测试 108 次通过，3 个 package 通过，0 失败 | [Go JSONL]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/go-native-race.jsonl`） |
| 本地 Rust guest | 8 通过，1 个仅 VM 挂载用例显式忽略 | [native 日志]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/rust-native.log`） |
| x64 静态 musl guest | 8 通过，1 个仅 VM 用例显式忽略 | [musl 日志]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/rust-musl-amd64.log`） |
| ARM64 Linux QEMU，512 MiB、无网卡 | 14 个 Go 顶层测试、8 个 Rust 常规测试及 1 个 VM 挂载测试全部通过，QEMU 退出 0 | [QEMU 日志]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/qemu-arm64.log`） |
| 两架构 guest 测试二进制 | ELF 架构正确，无 interpreter / NEEDED，默认 mimalloc feature | [x64 ELF]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/elf-amd64.txt`）、[ARM ELF]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/elf-arm64.txt`） |
| 源码与 allocator 输入 | 核心封存时 428 个输入摘要不变；封存后的自评审文档补充单独记录在回执。固定 mimalloc C 3.3.2、secure=4、两架构项目内 sysroot 摘要通过 | [输入冻结]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/source-before.json`）、[封存后核对]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/source-after.json`）、[allocator 检查]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/core-r2/allocator-input-validation.json`） |

测试覆盖大于 512 KiB 的二进制多帧文件、Unicode、空文件/目录、清单与整体摘要、确定性、PAX 权限规范化、伪造绑定/序号/大小、截断/尾随帧、归档开销超限、缓存预留配额、删除复用、审计失败、关闭竞争和传输中关闭。ARM 的 VM 专用用例实际挂载 `/input` 与 `/workspace`，经过真实主控制 prepare/freeze/ACK，验证 session 导出、job 模式拒绝、跨 tmpfs 拒绝及 shutdown 后撤销。

初次实现测试发现 `openat2` 不接受 `O_PATH|O_NONBLOCK`，已把检查描述符与可读描述符的标志分开，并通过双架构复测。已检查的普通文件通过 `/proc/self/fd` 重新打开固定 inode，避免第二次解析工作区名字时被替换成设备。r1 是增加暂存 FD 取消处理前的中间验证；本报告以 r2 为准。

## 后续门禁

仍需 root launcher/REST 操作、capabilities、Python/TypeScript 下载校验、三项原生 gRPC、MCP、离线构建绑定和实际全链路验收。此次 QEMU 验证的是核心功能，不等同于新版本离线安装或 Firecracker/KVM 验收。当前仍保留 rc90 离线包及其原有完整功能/四路启动证据；本次源码变化尚未生成新候选，不能登记为 rc90 或新候选的性能结果。后续新候选仍按 p50≤5 ms、p95≤9 ms、p99≤13 ms 验收。未证明 mimalloc 对整个应用的性能增益。
