# rc88 OSv池空与真实补池故障补验

2026-11-14，依据[ADR0120](../adr/0120-osv-pool-exhaustion-and-refill-faults.md)及[实施前自评审](../reviews/2026-11-14-osv-pool-exhaustion-refill.md)。复用原rc88包`02a44b5ff246f31234a2801dcae9d6e14231a7eeda523d12c2b50c9b0b49bcef`，1243项程序输入、实际kernel/guest/runtime依赖均未变；不重复[已通过OSv原25项](2026-11-14-current-osv-pool.md)、Linux专项、完整CI或ARM。

成功任务`rc88-osv-pool-supplement-r1`，InvocationID `82b265b956ca4dd0825699b2c5b8465f`，只有一次执行。`results/2026-11-14-rc88-osv-pool-supplement/r1/verified-analysis.json`独立核对规范计划、原worker、InvocationID、输入未变、冻结工具、原归档及全部报告/审计。

## 两种真正池空策略

两个原生Python单次任务分别持有最初两个warm VM；均sleep12秒再输出各自holder标记，保留原HTTP连接。单512MiB profile的min=max=2，补池burst2/rate0.1；active、物理与身份上限4，每租户并发4。

| 策略 | 控制窗 | 同profile第三次B请求 | 原A任务 |
| --- | --- | --- | --- |
| reject | 4.128457秒 | 429 busy，empty miss恰好增加1，无B领取 | 两个原warm job成功、ID/摘要/marker均匹配 |
| cold | 4.791768秒 | 新VM以empty cold实际完成任务`1505416ef3621229e77ff123`，stdout为empty-emptycold | 两个原warm job成功、ID/摘要/marker均匹配 |

两夹具第三次请求前均有active=instances=2、可用身份2、ready=booting=0且容量不blocked。请求在下一token前完成，没有用quota满或profile mismatch代替池空。第三次之后原holder进程仍存活；随后只读取各自原连接的成功响应，未重发或创建新holder。最后原VM回收、active归0。

控制窗包含启动后的前置流程；等holder完成的12秒不计入第三次请求窗口，也不是正式性能样本。

## 实际内核拒绝与恢复

私有VM父cgroup pids.max=0持续826153723ns，随后恢复原max。pidfd确认small ready VM真实退出；精确私有cgroup/boot ID/新VM ID/单调窗口匹配一条内核fork拒绝。refill_failures由0到1，首个观察有正退避、无假ready，其他原ready VM保持存活。

恢复后所有profile达到desired且无booting；任务`c8b52ebce787dfc54391199e`从已知新ready VM `788fbb6c7f4d20cdbeb587cc` warm运行签名Python，实际返回OSV_NATIVE_OK。原pids.max恢复、资源与审计的原始记录均保留；不以父pids.events是否增加替代实际内核证据。

三个夹具均完成原90项安装载荷前后SHA检查。成功停止的owner锁可独占、run/cgroup无VM残留；事后独立核对服务PID为0、凭证移除和进程引用为0。重复安装副本经SHA及无引用证明后移除，唯一归档及项目实际依赖保留。

## 剩余工作

更新的覆盖索引`results/2026-11-14-rc88-pool-case-coverage/r2/receipt.json`保持原18个case：Linux18、OSv15项有当前检查映射；OSv只读输入、真实签名到期、镜像轮换继续开放，未写入正式gate布尔值。

用户已明确要求本次发布补齐OSv只读输入，按[ADR0121](../adr/0121-osv-readonly-input-files.md)推进。初步有界C解码器放项目验证目录，10项独立Python编码向量/UBSan检查通过，收据`results/2026-11-14-osv-inputs-codec-r1/receipt.json`明确只验证输入suffix解码，尚未接入host/guest、实际只读挂载或发行包，不算功能已实现。

warm仍 **p50≤5/p95≤9/p99≤13ms**；当前新候选四必要路线正式采样、资源/长稳与原40项其余要求不因本批成功而关闭，未发布。
