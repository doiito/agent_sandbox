# KVM API 观察：业务成功，区间捕获拒绝

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

唯一预定的无/有观察对照已结束：各128个样本及5个预热任务，共266个不同任务/VM，业务全成功。原worker保持失败，KVM区间观察不通过。见[范围明确的最终判定]（历史附件已缺失，原路径：`../../results/2026-11-17-kvm-residency/api-r1/host/observation-verdict.json`）、[业务复核]（历史附件已缺失，原路径：`../../results/2026-11-17-kvm-residency/api-r1/host/verified-api-analysis.json`）及[独立清理]（历史附件已缺失，原路径：`../../results/2026-11-17-kvm-residency/api-r1/host/host-post.json`）。没有重放或追加业务样本，也未登记正式性能门禁。

任务`kvm-residency-api-r1`的InvocationID为`c6b7a1d9d49f41cb9391cd1c880ae376`。先完成20组本地检查及新配置5VM/18对真实控制，再冻结37个输入文件并提交。两组均为完整签名rc92程序、91项payload，四物理槽、CPU2–5/NUMA0、CPU100000/100000、全部guest功能、原七阶段计时及正常doctor。产品1355项身份与先前完整CI一致，八个双架构控制面程序与rc92字节相同。

普通账号在构造计划时不能读取tracefs格式文件；原传输失败保留。按同一37文件及原剩余SHA判据，以已授权root只完成计划核对和落盘，此时任务仍不存在，没有重复安装或启动业务。

KVM采集开始于夹具启动前，76.136秒后正常停止，未触发180秒限时。四选中CPU实际各32771KiB，总131392KiB，低于132MiB硬限。缓冲有2,885,380个事件，所有CPU的overrun、commit overrun及dropped为零，原直方图Dropped为零。文本导出读取达到256MiB上限再多1字节，严格拒绝；拒绝发生在保存文本之前，因此**KVM文本没有留存，不能补做目标投影计数对照或KVM区间归因**。内存中的原缓冲随自有实例清理而释放。不能因为裸VM资格合格或内核缓冲未丢失就把实际API捕获改记成功，也不通过扩大上限再采一次。

原业务worker、夹具和B组摘要的失败状态保持。离线业务读取器明确接受这些已知失败包装状态，原逐请求成功、唯一性、原始计时/七阶段求和、doctor、配置、cgroup/进程代次、目录固定及清理判据继续核对。B组缺少失败点之后才写入的冗余payload摘要字段，采用其最终清理对计划绑定的全部91项payload逐项复核后才删除的证据，并独立确认安装副本不存在；不制造原缺失字段。读取器源及适配说明保留在项目。

无观察组warm p50/p95/p99为3.129/5.106/9.204ms，最大9.412ms；有观察组为3.201/5.116/9.489ms，最大12.080ms。预定warm和供给等待扰动预筛通过；这仅说明本次小样本未超过工具扰动界限，不能消除捕获失败，也不能替代原千次Linux warm p99=14.245ms的失败结果。

KVM导出异常发生在复制审计文件前。随后只读补取已停止夹具的原审计inode，按device/inode、前后stat、SHA及零引用核对，单独保留[审计补件]（历史附件已缺失，原路径：`../../results/2026-11-17-kvm-residency/api-r1/host/audit-supplement.tar.gz`），不改原业务归档、不重跑任何请求。

原有独立采集器保留的154,343,684字节内核trace完整，共1,343,355个事件，[请求关联]（历史附件已缺失，原路径：`../../results/2026-11-17-kvm-residency/api-r1/host/trace-association-complete.json`）覆盖133项；130项有精确首正文边界，另3项只保留已有合格的短前缀发布边界，未提升精度。[调度窗口]（历史附件已缺失，原路径：`../../results/2026-11-17-kvm-residency/api-r1/host/scheduling/summary.json`）覆盖133项，[同步]（历史附件已缺失，原路径：`../../results/2026-11-17-kvm-residency/api-r1/host/sync-analysis.json`）覆盖932次完整调用、15个launcher线程代次，其中88对跨CPU。所有权顺序要求减去14.754µs时钟误差后仍完整；129项满足，索引10/14/20/124的4项边界保持[未知]（历史附件已缺失，原路径：`../../results/2026-11-17-kvm-residency/api-r1/host/ownership-order-incomplete.json`），不记零、不放宽原要求。

[CFS关联]（历史附件已缺失，原路径：`../../results/2026-11-17-kvm-residency/api-r1/host/cfs-analysis.json`）中，索引10的warm为9.489ms、prepare为7.867ms，与同vCPU的CFS/R等待重叠7.301ms；索引101的warm为12.080ms、prepare为9.619ms，没有该重叠，vCPU调度上下文为5.881ms。后者仍包含宿主执行，不能称作guest CPU，也不能得出统一根因。

两个夹具的服务/VM/cgroup、测试凭据和安装副本均独立确认回收，全局trace设置及动态定义恢复。实际依赖和当前rc92 stage保留。本轮已验签历史rc90重复stage的净估算回收约1.05GiB；分析完成后又删除154,349,568字节分配块的重复展开内核trace，原压缩业务包保留并逐字核对。首次本地引用检查只看见沙箱3个进程，此限制保留；删除后补查294个宿主进程，确认无FD/映射/挂载引用，清理工具已加入完整宿主视图的最低检查数量。

恢复展开trace：`python3 build/validation/kvm-residency-api-analysis-r1/retire-kernel-trace.py restore`。原40项范围、普通安全基线、ARM无网QEMU要求及K8s/域名TLS暂缓决定保持；本次不计mimalloc性能收益，不发布。
