# Guest 推理 SDK 与 root 策略组件验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本阶段完成 Python guest SDK、Linux Node guest SDK、root 外层策略摘要固定与相应 CI 接入，接续 [双 SDK/MCP](2026-11-07-inference-clients.md)。设计为 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)，保留[实施前自评审](../reviews/2026-11-07-guest-inference.md)、[结果自评审](../reviews/2026-11-07-guest-inference-result.md)和[阶段收据]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/phase-receipt.json`）。API-04 仍进行中，签名 v7、实际模板嵌入、双架构新离线包和同候选 x64 KVM 尚未完成。

Python 提供 `remote_infer.invoke/bill/policy` 和 `sandbox.ml`；Linux Node 提供对应 CommonJS 模块。固定通路不读取环境中的代理 URL、身份或凭据。Python 延迟检测 OSv 导出 ABI，而非使用会报告 Linux 的 uname；导入不探测 ABI 或连接网络。SDK 生成已知 ID、单次 POST、固定逻辑 task、整数金额及有限 JSON 校验。共享合约从主机 SDK 生成并保存在项目，普通 CI 检查漂移。

root grant 的策略摘要来自 launcher 启动时独立加载的策略，在外层 upgrade 上发送；缺失、错误或与出口现行策略不同则拒绝。guest 内层头无法补齐或覆盖摘要。旧 profile 与无授权任务不获得推理能力；持久 intent/bill 仍使用既有不可变身份，不改变账单格式。

| 检查 | 证据及结果 |
| --- | --- |
| 最终组件冻结 | [r3 253 项源码/测试输入]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/r3/inputs.json`）及源码快照；CI 接入另有[摘要/语法记录]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/ci-integration.json`）。自评审补齐 C shim include 头文件后，以[255 项绑定单独复核 ctypes 链路]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/abi-supplement/receipt.json`），12 组/4 次 TLS POST 通过，不重复计入 35 组 |
| Native Go 定向 race | [163 pass、0 fail、1 个专用崩溃 helper 的预期 skip]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/r3/native.json`），包含推理、普通 guest proxy、VM proxy 与实际 SDK 进程链路；vet 通过 |
| Guest 纯组件 | Python 9 项、Node 13 个命名用例及生成检查通过；覆盖无网络/ABI I/O 导入、固定路由、部分 I/O、负 errno、错误帧、绝对期限、已知 ID、账单金额与身份固定 |
| 主机 SDK 回归 | Python 105 项、Node 85 个命名项及 TypeScript 声明通过；规范策略解析拆分后行为不变 |
| Guest SDK 实际进程链路 | Python 11、Node 12、Python 实际 ctypes/C 签名 shim 12，共 35 组；固定 TCP 3128 → 生产 root bridge → UDS 出口/账单 → TLS 模型。13 次模型 POST；三种模式均无重复模型调用、凭据错误或丢失取消；最大 HTTP 响应 524973 字节 |
| Root 策略拒绝 | 价格、出口超时、固定端点路径变化后旧摘要均拒绝；缺失/不规范摘要拒绝且无预算占用。root/session fixtures 使用同一启动快照 |
| ARM root/service | [静态 ARM ELF 的 QEMU 133 pass]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/arm64-root.log`）与 native 对应 `TestInference` 集合完全一致；[集合比对]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/case-set-check.json`）无缺项。1024 MiB、无 NIC、TCG；不执行 Go ELF 内的宿主解释器进程测试 |
| ARM guest SDK 函数 | [实际 ARM CPython/Node 收据]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/arm64-sdk-receipt.json`）：同组 Python 9、Node 13 项及两种固定回环真实 HTTP 调用通过。1536 MiB、无 NIC；模型/账单由 VM 内验证服务器提供，未连接宿主 vsock 或验收生产签名镜像 |
| 非 root 生产出口回归 | [14 组真实 CLI/进程检查]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/r2/process/process-receipt.json`），UID 65534、5 次 TLS POST，含 SIGKILL/重启、SIGTERM/关闭、撤权历史及静态离线导出/核验/回收；外层合成 guest upgrade 已携带摘要 |

原始日志、源码与结果均保留。r1 guest 链路已通过 35 组，但新增检查错误假设此 RawMessage 路由会将 U+2028 转义成双倍正文；撤回不必要的 relay 预算变更，r2 按实际最大 UTF-8 正文与回执验证。r2 的旧 quota 测试在客户端读取完成后立即断言槽已释放，偶发早于 deferred release；r3 仅改成有界 drain 等待，未改产品配额。复用理由、差异及失败记录见 [r2]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/r2/reuse-review.json`）和[r3]（历史附件已缺失，原路径：`../../results/2026-11-07-guest-inference/r3/reuse-review.json`）。未变的 SDK 检查与实际生产二进制回归复用原结果，不重复全 CI/KVM。

最终静态 ARM root/service 测试 ELF 为 `61e640b222db27dfa69f8a893fa6694577fe3d1425b906473b0c8edba93cf6a9`；生产出口程序为 `8cac5d042dc5e08a0d0feb4393032fc3c3cd9959a526672b38101df3e8718d51`。实际执行程序归档及完整摘要在本阶段 results 目录。验收结束后已核对归档、QEMU 日志和宿主引用，再清理展开副本、initrd 与旧 ELF；真实运行库、源码依赖、当前候选及基线保留在项目。

本证据没有开启 v7 验证器，没有把 SDK 嵌入实际 Linux/OSv 发布镜像，也没有新包安装、OSv boot、x64 KVM、64 MiB、原始 cold/warm 性能或长稳验收。完整候选合格前不发布远程推理能力。
