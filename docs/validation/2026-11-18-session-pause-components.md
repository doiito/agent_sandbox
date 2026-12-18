# 会话暂停组件与机制资格

日期：2026-11-18；需求 LIFE-03；当前决策 [ADR-0131](../adr/0131-native-vmm-execution-pause.md)。本轮没有新发布，也没有开放 `pause_resume`。当前正式版本仍为 [v2026.11.17](https://github.com/doiito/agent_sandbox/releases/tag/v2026.11.17)。

本页保留早期组件阶段的状态。后续已完成[原生 owner 的实际 cold/warm KVM 与双架构资格](2026-11-18-native-vmm-owner-kvm.md)，对外接口和完整生命周期仍待接入。

## cgroup 机制结论

原 [ADR-0130](../adr/0130-owned-session-execution-freeze.md)组件的 36 项命名断言及 race、双架构编译通过；ARM64 无网卡 QEMU 的同 36 项通过，另四项硬件环境检查明确跳过。独立实际内核夹具完成两次冻结/恢复、陈旧代次写前拒绝、祖先冻结下不能误确认恢复，以及冻结状态的 SIGKILL/回收。

实际 KVM 冷启动会话在两秒内没有获得 cgroup 的冻结完成确认，资格失败，warm 路线未执行。随后一台新的诊断 VM 的原始观测显示：同代次的两个用户线程执行时间在四次观察间保持不变，一个带 `PF_KTHREAD` 的 KVM hugepage recovery worker 留在同一组；请求持续为 1，但组确认持续为 0，观察跨度约 1.61 秒。

诊断观察器最初限定等待函数名称而失败；实际编译后的等待符号为 `get_signal`。原任务及失败保留，对已有 PID 代次、执行时间和 cgroup 数据的复核没有重新运行 VM。两台实际 VM 均有独立回收确认：服务、任务目录、cgroup、安装副本、临时凭据和进程文件引用清零。没有反向恢复未知状态的 VM。

这与 [Linux v6.1 freezer 源码](https://github.com/torvalds/linux/blob/v6.1/kernel/cgroup/freezer.c)的内核线程处理吻合。该方案不能在本项目支持的宿主上确认整组冻结，因此拒绝将其接入产品；没有放宽两秒期限或忽略完成条件。

## 原生控制组件

实现前已形成[详细设计](../design/NATIVE-SESSION-PAUSE.zh-CN.md)、[自评审](../reviews/2026-11-18-native-vmm-execution-pause.md)和[版本二契约](../contracts/session-execution-pause-v2.json)。组件使用受保护的 Unix socket、固定 GET/PATCH 请求、目录与 socket 身份及 peer PID/UID 校验；每次转换最多一个 PATCH，写后确认同一实例的状态；取消或未知写入结果不重试、不反向操作。

| 检查 | 结果与范围 |
| --- | --- |
| 19 项命名断言与 race | 通过；包含真实 Unix 控制、长 jail 路径、幂等、延后确认、实例/版本错误、owner 变更、错误 peer、路径链接、响应上限和写后取消 |
| 本地首轮 race | 沙箱拒绝 socket `setsockopt`；原日志保留，获得授权后在沙箱外执行相同范围并通过 |
| Go vet 与 x64/ARM64 静态编译 | 通过；230 项源输入保持不变 |
| ARM64 无网卡 QEMU | 同 19 项通过，无跳过；使用实际 ARM 测试 ELF |
| 官方 VMM 候选 | v1.16.2 两架构包与官方发布摘要一致，提取文件再次核对包内摘要，两套 ELF 均无动态解释器 |
| 候选版本执行 | 原生 x64 与 ARM64 QEMU 均运行 Firecracker/jailer 并确认 v1.16.2；只证明对应 CLI 可执行 |

官方候选、许可和来源记录保存在项目的 `assets/hypervisor/firecracker/v1.16.2/`。现有发布及 v1.16.1 运行资产没有被替换。

## 后续门禁

新引擎尚未完成本项目的实际 KVM 暂停/恢复资格。还需管理 socket 启动接入、签署新的引擎绑定清单、同一 VM 的冷/暖执行和全新 vsock 验收、TTL/配额与 owner 丢失回收、后台资源，以及原生 HTTP/RPC、双 SDK 和 MCP 的同包验收。组件通过不代表这些接口已交付。

持久快照、恢复后的熵/时钟和 E2B pause 兼容继续属于未完成范围。新候选不能沿用当前发布的启动分位数；只有需要发布时才对完成的候选集中运行完整功能与正式性能门禁。

原始验收资料仅保留在本地私有结果目录，本页只包含脱敏摘要。已结束 QEMU 的 staging 副本按校验记录清理，真实依赖、输入 ELF 和原日志保留。
