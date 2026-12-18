# 当前候选的Linux池故障与提前退出修正

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

2026-11-13，[四路线启动延迟](2026-11-13-rc87-four-route-startup.md)通过后，按[ADR0116](../adr/0116-current-candidate-pool-fault-acceptance.md)对原rc87签名包定向执行Linux池基础及补池故障验证。两次原任务终态和业务归档均保留，均未重放。

r1完成原29项中的18项，发送SIGKILL后立即领取返回503；脚本未确认死亡已先于请求发生，不能将该结果表述为已死亡VM被交付。r2增加有界pidfd退出确认，原29项全部通过：真实只读输入与跨租户文件隔离、唯一身份/独占owner、一次领取销毁、TTL、profile mismatch、死亡实例拒领、断连取消、API/launcher崩溃恢复及零残留均保留原目的。6200ms检查证明正常launcher维护后仍领取同一原VM，没有声称发送110次直接ping。

新增补池故障未通过：r2私有VM父cgroup的pids.max=0持续8.090秒，原值在finally恢复；既有其他ready VM未作成功声明，失败前未完成后续恢复执行断言。父级pids.events.max仍0、refill_failures未增加，整套任务保持失败。原审计显示新实例多次created→boot_cancelled，没有refill_failed，不能把它当正常退避。

进一步核对[Linux 6.1 PID控制器源码](https://raw.githubusercontent.com/torvalds/linux/v6.1/kernel/cgroup/pids.c)：事件计在发起fork的cgroup；仅用最新内核文档推定父级计数增加不适用于本次证明。此处是源码推断，未以原日志证明真实内核拒绝，原失败不改记通过。后续应按实际内核观察叶级事件或明确拒绝路径，不能删除真实故障证明。

按[ADR0117](../adr/0117-refill-process-exit-backoff.md)，用真实一次性helper进程在probe期间退出复现产品问题：RPC返回context.Canceled时，原fillOne记为boot_cancelled，失败计数为0且没有退避。修正将VM→补池context的回收回调延后到ready发布后，按主动取消来源区分故障；进程提前退出及deadline计入失败/退避，主动回收/停机不计失败，成功VM结束仍回收定时器。

私有overlay在原代码上复现失败；修正后死亡、主动取消、停机、deadline四种控制及成功ready后context回收通过，相关池/模板池/准备通道race回归通过，随后按完全相同字节采用到产品。首次本地审计路径校验失败和沙箱socket限制分别保留，未当作产品反例通过。测试替代guest RPC，不能冒充新候选KVM回归。

见[两次任务的部分验收]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-pool-fault-diagnosis/r1/partial-acceptance.json`）、[保留审计与服务消息]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-pool-fault-diagnosis/r1/receipt.json`）、[修正与测试摘要]（历史附件已缺失，原路径：`../../results/2026-11-13-refill-exit-backoff/r1/phase-receipt.json`）。r2 InvocationID为 `06f921f994c24e4485d24382713034a2`，独立核对657个进程无引用、服务停止、cgroup与重复安装副本/凭证均已清理。

产品输入现1243项（原1242项中warm_pool.go变化，加一个回归文件）。原rc87功能/四路线延迟仍是原包证据；新修正需要新候选完整CI、双架构离线包/编译功能及必要KVM/性能回归，尚不具备发布结论。原18场景登记及其余40项要求继续跟踪，最新warm规格仍5/9/13ms。

后续已完成[rc88完整功能及真实补池验收](2026-11-13-refill-exit-candidate.md)。原r2新增[内核拒绝旁证]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-pool-fault-diagnosis/r1/r2-kernel-denial-confirmed.json`）将26个被拒绝的新VM与原审计及同boot/时间对应；原失败终态仍保留。rc88原29项和新增补池拒绝/退避/恢复均通过，[独立分析]（历史附件已缺失，原路径：`../../results/2026-11-13-rc88-pool-faults/r1/verified-analysis.json`）核对首次失败计数0→1、剩余退避394ms，恢复时总计2次失败与审计一致，并完成实际warm任务。新包正式性能及原18场景其余项仍待验收。
