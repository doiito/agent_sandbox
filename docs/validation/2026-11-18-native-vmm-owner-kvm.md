# 原生 VMM owner 的双架构及真实 KVM 资格

日期：2026-11-18；需求 LIFE-03；[ADR-0131](../adr/0131-native-vmm-execution-pause.md)。本轮完成受控 VMM 与真实 owner 组件资格，`pause_resume` 仍为 false；原生 HTTP/RPC、双 SDK/MCP 和完整会话暂停状态尚未交付。当前正式发布仍为 v2026.11.17。

## 新引擎与所有权

`vm_execution_control` 默认关闭，只对 Linux 模板启用固定的 jail 内管理 socket。开启时必须匹配已验签清单中的官方 v1.16.2 Firecracker/jailer 双摘要及架构；不匹配在取得 owner 锁和预留前失败。新候选元数据保留原 guest 字节，更新真实引擎与 SBOM，并使用独立测试签名。

cold 与 warm 的 VM ID 和 session ID 都可以不同。cold 依靠注册会话的实际 instance、工作目录和 process-only 租约；warm 还核对完整 active claim。每次控制核对活进程代次、非 root 身份、租户、cgroup 与 socket peer，固定请求只执行一次转换并确认同一实例状态。实现遵循[官方 v1.16.2 API](https://github.com/firecracker-microvm/firecracker/blob/v1.16.2/src/firecracker/swagger/firecracker.yaml)；其[变更记录](https://github.com/firecracker-microvm/firecracker/blob/v1.16.2/CHANGELOG.md)包含裸恢复后新 vsock 的修复，实际行为由下述 KVM 验收确认。

## 验证结果

| 验证 | 已有证据 |
| --- | --- |
| 两架构签名绑定 | 两套新清单均核对实际 kernel/rootfs、VMM/jailer、SBOM 和签名；原 guest 摘要不变；混用旧引擎被拒绝 |
| 本地定向检查 | 24 项命名断言与 race、Go vet、x64/ARM64 静态编译通过；真实 KVM gated case 在本地明确跳过 |
| ARM64 无网卡 QEMU | 同 24 项通过，另一个 KVM 硬件 case 跳过；实际 ARM Firecracker/jailer 版本调用通过；未执行 ARM KVM |
| 实际 cold/warm | 各一个目标会话及一个回收后新会话；使用新的签名引擎、现有生产 Manager/Session 与真实 warm pool |
| 执行与内存 | 共四次暂停、两次恢复；VCPU 执行时间在有界暂停窗口稳定，原 Bash 命令和内存变量继续，恢复后 stdin 得到真实 guest ACK |
| 新连接与文件 | 恢复后的新 vsock 文件请求确认原工作区；回收后新会话没有旧 marker |
| 归属、幂等与配额 | 错误租户被拒绝；重复暂停/恢复重新查询状态且不再次 PATCH；原代次/租约保留，物理/活动及租户预留在暂停时仍占用 |
| 暂停状态销毁 | 两个目标均在暂停时由 owner Close 回收，原进程被 reaped；关闭后的旧控制器拒绝动作，容量和新会话准入恢复 |
| 独立清理 | 原任务终态成功、同一 invocation、MainPID=0、输入不变，无执行重放；两个夹具的服务、任务目录、cgroup、安装/控制副本、凭据及文件引用检查通过；未分配的预启动 VM 也回收 |

VCPU 的 10 ms 收尾等待和 100 ms 稳定窗口只用于功能观察，不是暂停延迟或启动 SLO。两个恢复会话和未分配的池 VM 不被省略成“只有两台 VM”。本轮没有新增千次启动性能成绩。

## 原失败与清理中断

首轮在新 VMM 启动前因夹具假设 cgroup 必须存在而失败，修正为允许尚未创建且没有子组的冷启动状态。第二轮实际启动新引擎后，发现控制检查错误地要求 cold VM ID 等于 session ID；按原有实际所有权修正，并补充独立 ID 与错误 warm claim 的回归。两轮失败及独立回收记录保留，第三轮两条路线通过；没有把旧任务改记为成功。

并行清理曾删除本地 build/results 中的工具和历史原始记录；用户确认停止后，本轮补回工具，从保留的正式包恢复签名输入，并取回三个原始远端任务的数据，没有重跑这些旧任务。ARM 验证内核从官方固定快照重取且重新验证，未将不同字节的输入套用历史成绩。被删除而未恢复的历史私有证据链接仍是文档全量检查的已知缺口，本轮不宣称全量文档检查或完整 CI 通过。

## 剩余接入

还需 session 已确认的 running/paused 状态、guest 准入与后台 port/watch 边界、空闲暂停的 Close/TTL/owner 丢失回收，以及原生 HTTP/RPC、Python/Node 和 MCP 同包验收。当前只验证了组件直接控制和运行命令时的暂停销毁，不能据此扩大到全部生命周期边界。

完整候选还需要重新绑定其他 guest 模板的新引擎，并集中运行一次必要 CI/E2E/回归；发布时再验证当前 warm 5/9/15 ms 门禁。持久快照与 E2B pause 兼容仍未完成。原始凭据、服务器身份、路径、任务和业务数据不上传 GitHub；本页仅包含脱敏摘要。
