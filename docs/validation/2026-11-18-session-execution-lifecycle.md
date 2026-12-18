# Linux 会话执行状态与独立 owner RPC 验收

日期：2026-11-18；决策：[ADR-0132](../adr/0132-session-execution-state-lifecycle.md)，机制沿用 [ADR-0131](../adr/0131-native-vmm-execution-pause.md)。本轮没有更改已发布的 v2026.11.17，公开 `pause_resume` 仍为 false。

## 实现

Session 增加已确认的 running/paused 状态、唯一转换屏障和短维护计数。控制不占用运行命令的锁，不跨 VMM I/O 持有生命周期锁。状态与续期共用单调 lease_revision；提交读取最新期限，API 缓存同时按版本更新状态和期限。Info/心跳识别暂停的存活会话。

新 guest 操作、stdin、命令取消在暂停/转换时拒绝；本地命令与监听日志继续查询。端口控制、打开与监听握手先登记短维护，转换等待已有维护完成。暂停中的端口取消立即关闭宿主传输，回收等待恢复后的真实终态，或者 VM 销毁证明；暂停等待不消耗活动回收预算、不提前释放配额。

Close 不向暂停或转换中的 guest 请求 shutdown；TTL、硬寿命和 owner 连接仍控制原 VM。PATCH 后结果未知时关闭并回收，禁止重发或反向操作。独立 launcher execution/v1 只接受固定 pause/resume，复用 Unix peer 与注册租户校验，绑定随机 nonce、会话 ID 和响应状态；控制不等待持久命令连接。

## 结果

- 完整 sandbox 包 race 回归 **1142 项命名检查通过**，Go vet 通过，x64/ARM64 静态测试程序编译通过。首次完整回归因沙箱禁止本地 TCP 测试端口而中断；原失败保留，获准使用本地端口后重跑通过，没有修改产品实现规避权限。
- ARM64 无网卡完整系统 QEMU **67 项定向检查通过**，同包 x64/ARM64 静态编译和 ARM 官方 VMM/jailer 版本探测通过；需要真实 KVM 的一项明确跳过。使用项目内保留的验证内核，不借用已删除输入的旧结果。
- 实际 x64 KVM 使用新的签名引擎绑定、真实 guest 载荷和 production Manager/Session/pool。cold 与 warm 各 **4 个会话**，共 **8 个会话**、**18 个已确认 execution RPC 回复**；同 VM/租约、原命令的 volatile 内存继续、恢复后全新 vsock 文件读取、幂等版本与租户配额保持通过。
- 两条路线均通过暂停时 Info/心跳/续期、stdin 与命令取消拒绝而本地日志可查、busy paused Close、idle paused Close 不等待 guest、暂停时 TTL 到期回收且不可复活，以及真实持久 owner socket 直接断开后的回收。结束后 active/physical 账本归零，备用池 VM 也回收。
- 原始任务 `native-vmm-control-20261118-r4` 的 invocation 为 `4f34672c6a13468b936f00b44fee90ab`。独立复查确认夹具服务、工作目录、cgroup、安装/控制副本、测试凭据与进程引用清理通过；未重放前几轮任务。

原始收据：[本地回归]（未随公开源码上传，原路径：`../../results/2026-11-18-native-vmm/local-r4/receipt.json`）、[ARM QEMU]（未随公开源码上传，原路径：`../../results/2026-11-18-native-vmm/arm-qemu-r4/receipt.json`）、[实际 KVM]（未随公开源码上传，原路径：`../../results/2026-11-18-native-vmm/kvm-r4/receipt.json`）。原机制失败与前两轮 owner 组件失败见[此前资格记录](2026-11-18-native-vmm-owner-kvm.md)，不改记为成功。

## 磁盘回收与范围

两个旧的未发布测试包已被当前正式包替代；完整宿主进程引用检查通过后删除，按独占文件分配块估算释放 **2,185,089,024 字节，约 2.03 GiB**。正式双架构包清理后重新计算摘要通过，项目实际依赖与所有本轮原始记录保留。旧源码资产镜像使用硬链接，不把其显示的约 14 GiB 重复计作可释放空间。见[回收收据]（未随公开源码上传，原路径：`../../results/2026-11-18-native-vmm/obsolete-bundles-retired/receipt.json`）。

HTTP/gRPC 原生动作、双 SDK 与 MCP 尚未接入，能力继续关闭；端口和监听暂停边界本轮为传输夹具测试，完整产品同候选 KVM 仍需扩展。没有交付持久快照或 E2B pause/connect，也没有把新候选登记为满足正式启动性能门槛。历史私有证据曾被并行清理删除，全量文档链接检查仍需恢复；本轮组件/包回归通过不等于完整候选 CI 或原 40 项要求全部完成。
