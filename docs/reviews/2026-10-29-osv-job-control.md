# OSv 原生任务控制实施前自评审

基线：[ADR-0008](../adr/0008-osv-job-control.md)。固定上游 `0e34e4dc2b278b7f64e4169abbf297b7de46fb6b`；本次先查上游 API 和资源语义，再推进实现/测试。下表中的“待验证”不计为通过。

| 发现 | 严重性 | 约束和验收 |
|---|---|---|
| 现有 OSv 结果来自串口，可被 guest 内代码伪造 | 高 | 新 backend 仅接收单条 job 独有 vsock 结果；串口仅诊断；host 核对 job ID、nonce、协议、长度与完整帧 |
| OSv 全局 FD 表使 `dup2` 影响同 VM 所有线程 | 高 | 一任务一 VM；输出读取线程和 agent 控制通道分离；证明重定向、恢复、截断、后台持有 FD 不挂起；否则不开放生产 |
| `osv::run` 不清理由模块遗留的所有资源，且并行调用有 `optind` 限制 | 高 | 一个 VM 执行一次签名模块；不并行调用、不在同 VM 重试；客体异常由宿主强杀和清理兜底 |
| 已导出的 `osv_run_app` 在模块加载失败时断言 | 高 | 固定镜像路径仅用于可行性测试；产品入口需要捕获加载异常并返回有界错误，不能直接调用此 C 包装处理请求路径 |
| 用户上传 ELF 或镜像路径穿越扩大 guest 攻击面 | 高 | entrypoint 必须来自签名模板的规范化绝对路径和租户白名单；拒绝动态 host 文件注入及未知模板 |
| host/guest 协议不一致可能造成超限分配或假成功 | 高 | 长度先验上限、逐字段解码、唯一结果、负向 corpus、随机 nonce 回显；任何异常返回 protocol_error |
| VM 输出后未停机或控制连接未关闭 | 中 | 有界 drain 后宿主按 TTL/取消杀进程组与 cgroup；E2E 断言 job 目录、进程、cgroup 均归零 |
| 只验证 echo/probe 被误写成代码执行兼容 | 高 | E2E 必须用真实签名 OSv 模块运行 argv、退出码、stdout/stderr，并单列 Python/Node/JVM 模板兼容范围 |
| host/guest/加载 ABI 的参数上限不一致 | 高 | 64 个用户参数连同 `argv[0]` 为 65 项；32768 字节总量包含模块路径；API、编码器、guest parser 和加载 ABI 同界，做边界与真机用例 |

当前生产配置只接受 Linux backend 是正确的门禁。不要为了让 OSv 路径通过简单 smoke 而提前放宽它。实现后按发现、修复、复核记录追加结果。

## 第一轮复核

[固定镜像内模块真机验证](../validation/2026-10-29-osv-job-control-r1.md)已通过：host 经 vsock 传参，`osv_run_app` 加载镜像内 `/task-probe.so`，退出码 7/64 经 vsock 返回；整组 16 项检查与清理通过。上游 C 包装头文件自身不能独立由 C 模块包含，本轮在诊断模块中声明了同签名 C 导出；产品 agent 应提供单独、可审计的安全加载 ABI，而不是复用诊断声明。未验证项保持开放，生产门禁未放宽。

第二轮实现了独立的有界 `osv_sandbox_run_module` C ABI，原始 16 项扩展为 19 项真机检查。缺失模块和路径穿越分别返回 `-ENOENT`、`-EINVAL`；紧随其后的有效模块仍返回 7，fixture/cgroup 清理通过。源码保留在项目 `osv-native/`，上游 overlay 和内核导出符号检查均通过。该修复关闭了“请求路径错误引发上游 `assert`”的当前诊断链路缺陷；精确签名 allowlist、产品协议与输出边界仍是生产门禁。

## 产品通道诊断复核

[第二轮产品通道记录](../validation/2026-10-29-osv-job-control-r2.md)证实 `firecracker-osv` 的固定 boot agent、独立 vsock 帧、job ID/nonce/ACK/EOF 和总量截断已落地。本地负向解析测试通过；指定服务器最终镜像直接协议 7/7（含两种非法帧拒绝），真实 API→manager→jailer→OSv VM 的 7 个任务、未允许模块拒绝、宿主超时后恢复、guest 崩溃 fail closed，以及客户端断连后的 VM 进程、cgroup、运行目录清理均通过。可重建 kernel/rootfs 已放入项目 `assets/osv-native/linux-amd64/` 并固定 SHA-256。这里的 API 诊断配置仍由 root 直接运行 manager，尚未经过独立 launcher 或生产签名 manifest，故不能关闭生产门禁。

后台 FD 真机用例先发现 `run_and_join` 等待 10 秒子线程，随后以 `application::run`/`post_main` 交付主函数退出码，并由 VM 关机清除后台线程；修复后约 253 ms 返回。主动 `abort()` 的 guest 在 3 秒宿主 TTL 下 fail closed，但没有快速崩溃检测。未关闭的高风险项：guest 更广的畸形/重放帧真机、更多后台资源模式与 guest 崩溃快速收尾、串口洪泛压力、签名模板集与 Python/Node/JVM 兼容、独立安全评审。`production=true` 继续拒绝 OSv 后端；测试模块的参数和输出结果不能外推为这些能力已完成。

## 参数边界复核

[第三轮真 KVM 记录](../validation/2026-10-29-osv-job-control-r3.md)确认 `argv[0]` 的计数和字节预算已在 API、host wire、guest parser 和加载 ABI 对齐。项目内重建的 kernel/rootfs 摘要固定；直接协议 18/18、API 8/8，包含 64 参数成功、65 参数/超字节预算拒绝和 12 类畸形帧真机拒绝。测试目录和 cgroup 均清理。独立 launcher/签名 OSv manifest 与多语言模板仍待完成，生产配置门禁未放宽。
