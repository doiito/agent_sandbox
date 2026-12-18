# ADR-0131：在受控 Firecracker API 上实现会话执行暂停

- 状态：接受；取代 ADR-0130 的 cgroup freezer 机制选择
- 日期：2026-11-18
- 范围：LIFE-03；产品能力保持关闭，等待实际 KVM 与产品验收

## 已有证据

ADR-0130 的组件 race、双架构编译、ARM 无网卡 QEMU 与普通进程实际内核冻结/恢复通过。真实 Linux KVM 冷启动会话两秒内无法获得 `frozen=1`，因此资格失败；warm 路线没有执行，不能登记为通过。

随后单独的一台诊断 VM 显示：两个用户线程的执行时间停止增长，cgroup 内仍有一个带 `PF_KTHREAD` 的 KVM hugepage recovery worker；请求保持 1，而冻结完成状态在四次观察中均为 0。原观察器对等待函数名称的断言过窄，失败记录保留；对已有代次、运行时间和 cgroup 数据的复核没有重新运行 VM，也没有将原任务改为成功。两套夹具均完成独立零残留检查。

[Linux v6.1 freezer 源码](https://github.com/torvalds/linux/blob/v6.1/kernel/cgroup/freezer.c)跳过内核线程的冻结操作，但冻结完成比较仍涵盖组内任务数。这与本次宿主观察吻合。由此拒绝在本项目支持的该宿主上使用 cgroup freezer 作为通用 VM 暂停机制；不得忽略内核确认、移走工作线程或延长超时来获得形式通过。

## 决策

新候选使用 Firecracker 管理 API 的 VM 执行暂停。先固定官方 v1.16.2 的两个架构二进制，与官方发布元数据及包内摘要核对，并保存在项目资产目录；当前公开版本和已有 v1.16.1 运行资产不被替换。

v1.16.2 的[变更记录](https://github.com/firecracker-microvm/firecracker/blob/v1.16.2/CHANGELOG.md)记录了裸恢复后新 vsock 接收的修复，同时变更了快照格式。此次选择以真实新连接验收为准；没有已有持久快照迁移或 E2B pause 兼容声明。

Linux 新候选在原受保护的 VM 工作目录内创建固定管理 socket。root launcher 独占使用；API 进程和租户只得到暂停/恢复动作，不得到 socket、路径或任意 Firecracker API 代理。OSv 的启动方式暂不改变。选择新引擎需要重新签署绑定其摘要的制品清单，并形成独立候选。

每次控制校验已有 owner/租约、活进程代次、独占 cgroup、socket inode 与 `SO_PEERCRED`。固定两种请求遵循[官方 API](https://github.com/firecracker-microvm/firecracker/blob/v1.16.2/src/firecracker/swagger/firecracker.yaml)：先查实例身份和状态，需要转换时仅发送一次 PATCH，再查询同一实例确认目标状态。幂等调用仍核对实际状态；错误、取消或写后结果未知均不得盲目重发或反向操作。

原 ADR 的 TTL/硬寿命继续、容量保留、同 VM 所有权、独立控制 RPC、暂停时 guest 准入与后台维护限制继续适用。详细差异和门禁见[原生控制设计](../design/NATIVE-SESSION-PAUSE.zh-CN.md)与[版本二契约](../contracts/session-execution-pause-v2.json)。

## 验收

先验证有界 Unix HTTP 控制、身份、取消前后、错误响应、状态确认和 FD 关闭，再在两条实际 KVM 路线上验证执行、全新 vsock、工作区和冻结状态回收。新原生 API/RPC、双 SDK、MCP、后台资源、配额与 TTL 完成后集中执行候选 CI 和双架构功能验收。v1.16.2 的升级及新增 API 线程需要新的资源/启动结果；现有发布的性能数据不能直接归属于该候选。
