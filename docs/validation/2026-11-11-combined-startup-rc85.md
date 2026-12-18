# rc85 合并启动优化的完整功能验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

`2026.11.11-rc85` 完成当前支持范围的完整功能验收：宿主单次最终持久归属提交与 Linux 固定无键鼠启动参数合并进入同一候选，guest、内核、独立 System supervisor 及 PID1/executor mimalloc secure=4 沿用 rc83。当前功能基线推进至 rc85，正式性能和发行仍开放。[设计](../adr/0095-combined-startup-rc85-candidate.md)

| 验收 | 结果 |
| --- | --- |
| 冻结、规范 CI、双架构构建 | 1926 项源码及实际资产绑定，宿主规范完整 CI 和双架构打包成功，前后输入未变。全部模板验签、SBOM schema、实际链接模块/许可证、静态 API/安装器和 ABI 核对通过。只执行一次完整 CI。[构建收据]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/rc85-candidate-r1/receipt.json`） |
| x64 离线安装与非 root API | umask 0077 安装并核验全部 90 个载荷，UID 65534 可读取契约，真实 mTLS、HTTP/1.1、HTTP/2、独立 gRPC 客户端、认证拒绝与排空通过。[安装收据]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/rc85-installed-amd64-r1/receipt.json`） |
| aarch64 无网卡 QEMU | 同一 ARM 签名包原 55 组及 3 组 gRPC 共 58 组全部通过，输入未变；覆盖实际离线安装、普通用户读取、SDK/MCP、代理/推理/模板、分配器和生命周期。ARM KVM 按用户要求免验。[QEMU 收据]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/rc85-arm-r1/receipt.json`） |
| 指定机 x64 KVM | 同一 x64 包的 15 套夹具、原 516 个命名用例和顺序、44 个 gRPC 用例均独立核对。每套验证完整 90 项安装载荷，覆盖冷热 Linux/OSv 推理、代码/科学/显式模板、上下文、stdin/流式、双 SDK/MCP、代理/端口和 OCI 导入。[独立合并收据]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/rc85-kvm-packet/kvm-reconciled.json`） |
| 原任务与清理 | 复用成功 inference/catalog/oci-r1，修正的 regression-r2 使用新 ID 和新根目录；四个有效任务的原 InvocationID、输入和终态均核对，未重放。包括原失败在内共 16 个目录的服务、VM/job、cgroup、重复安装及临时凭据均已清理，失败状态和日志保留。[选定任务]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/rc85-kvm-packet/selected-terminal-scopes.json`）、[最终宿主检查]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/rc85-kvm-packet/host-post-kvm.json`） |

双架构实际签名包和静态安装器保存在项目 `dist`：

| 架构 | 测试签名包 | SHA-256 |
| --- | --- | --- |
| x64 | `osv-sandbox-2026.11.11-rc85-linux-amd64.test-signed.tar` | `2efe327e150a4a0c2cc614ce796e882abf394f6fbe039421bbba7e1c2673ef7a` |
| aarch64 | `osv-sandbox-2026.11.11-rc85-linux-arm64.test-signed.tar` | `7aeb9370e59a4f82d73f1f484fddaa3aebd6ad9ecea63bd235f720e272553057` |

## 生产宿主准备与原失败

独立预检确认约 27.7 GiB 可用内存、CPU 缓解和 cgroup 条件可用，唯一未满足的宿主条件是现有约 1 GiB swap。按既有生产基线，独立持久部署任务先备份 `/etc/fstab`，在内存余量守卫下停用 `/dev/sda3`，仅注释其 UUID 对应的启动项。独立复查确认 SwapTotal=0、无活动 swap，其余条件保持。原配置和恢复记录在服务器 `/var/lib/osv-host-baseline-rc85`，未由测量工具覆盖 doctor。[部署收据]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/host-preparation/receipt.json`）、[独立复查]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/host-preparation/after.json`）

首次 x64 进程检查选用了只有 schema 依赖的 Python 环境，在 API 启动前因缺少 cryptography 停止。保留失败，改用已有完整依赖的解释器，复用已逐项核验的原安装副本完成剩余检查，发行字节未变。[环境失败]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/rc85-installed-amd64-r1/process-environment-failure.json`）

原综合回归 `rc85-regression-r1` 在 API、session 等检查成功后，被 Python SDK 夹具固定的 `doctor.ready=false` 断言拒绝；宿主此时实际已经 ready。按 [ADR-0097](../adr/0097-sdk-fixture-explicit-doctor-expectation.md)，两语言 E2E 新增显式就绪预期、正确传入 namespace 子进程并记录实际/预期值，默认仍严格要求 false。新 regression-r2 严格要求 true，保留原命名用例。只修正验证工具，没有改产品 SDK、API、launcher、guest、包或配额，没有重复已成功范围或完整规范 CI。[原失败归档]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/rc85-kvm-packet/kvm-evidence/rc85-regression-r1-export.json`）

## 清理与性能边界

两架构打包和本地安装的三份重复副本共 255 项载荷已与保留包核对，291 个宿主进程检查无引用、无权限缺口后删除，估算回收 2,657,099,776 字节。原失败安装副本在最终宿主检查时另逐项核对 90 个载荷、确认无引用后回收，原失败收据保持失败。真实库、源码、静态程序、签名包和证据继续保存在项目。[本地清理]（历史附件已缺失，原路径：`../../results/2026-11-11-checkout-candidate/retirement-copies/receipt.json`）

暖启动目标为 p50≤5 / p95≤8 / p99≤10 ms，cold 为 400/600/1000 ms。之前的 ABBA 和单 VM 归因只证明优化方向，未登记正式性能门禁。后续按 [ADR-0096](../adr/0096-rc85-startup-qualified-host-placement.md)使用同一包、固定 CPU/NUMA、正常 mTLS API 和严格 doctor 就绪先做 pilot，再补每路线千次正式样本。同任务性能、资源/长稳、整体 mimalloc 收益及原矩阵其余要求仍开放；本候选仍是测试签名，K8s 继续暂缓。
