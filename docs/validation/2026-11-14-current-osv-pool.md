# rc88 当前生产OSv池的原25项功能验收

2026-11-14，按[ADR0119](../adr/0119-current-osv-pool-acceptance.md)与[实施前自评审](../reviews/2026-11-13-current-osv-pool-acceptance.md)完成。使用原rc88签名包，SHA-256 `02a44b5ff246f31234a2801dcae9d6e14231a7eeda523d12c2b50c9b0b49bcef`；1243项程序输入未变，没有重编产品、修改实际guest依赖或重复完整CI/ARM/原15套。

## 原任务与独立绑定

成功任务`rc88-osv-pool-current-r2`，InvocationID `ffd30342101f49df944d5e9bbebbb65e`，原business归档SHA-256 `cbf9e8bd1d507d652bb013fd5e032b33553eb35535edad31193b595c6191aa3d`。任务单次执行，原worker输入前后未变、终态MainPID为0。`results/2026-11-13-rc88-osv-pool-current/verified-analysis.json`独立校验规范计划/InvocationID、归档、冻结工具及原始报告，不仅使用聚合用例数。

保持原25个名称和顺序；历史`diagnostic-runtime-confirms-reconciliation`名称保留，但当前断言要求实际production能力及原生产doctor的非零对账计数。真实流程是包内非root API→root launcher→jailer/Firecracker→签名原生Python OSv guest，未使用旧diagnostic harness或task-probe.so。

## 实际覆盖

- 两个profile为512/768MiB，cold mismatch为640MiB，物理/身份4、active上限2、每租户并发1；每VM64 PID与总256 PID、原CPU配额/实际放置保持。原生科学Python不再套用旧探针128/256MiB规格。
- 原ready VM `e1d8e31b8fa8802ace1db9b2`绑定任务`83ff7859a2ee00daf61e2674`，实际读入环境变量及含NUL/0xff的二进制stdin并返回匹配标记；同VM用后销毁，下一租户的新VM中环境及临时文件均不残留。临时目录使用OSv原ROFS fstab中的ramfs `/tmp`，不改原镜像。
- warm任务和640MiB cold mismatch均实际返回guest退出7；启动分段和cold就绪时长保留原始结果。本批没有正式千次性能结论。
- 原25项还包含最小池先于launcher.ready、独占owner拒绝、并发唯一身份/容量、quota拒绝保留其他持有者、断连取消、warm超时回收、已通过pidfd确认退出的dead VM不被发放、checkout中断连、API崩溃保留idle、launcher正常停止及崩溃对账、恢复后真实guest执行。
- OSv session和input_files仍诚实拒绝；拒绝不证明只读输入挂载。本批收据明确`OSv_readonly_input_proved=false`，不登记该未实现功能或所有后端18场景通过。

90项原包载荷在安装前后逐项核对未变。成功停止后owner锁可独占、run/cgroup无VM残留；事后只读复查641个进程，引用为0、服务PID为0、凭证移除。重复安装件经SHA与无引用证明后清理，唯一日志/归档和项目实际依赖保留。

## 失败与定向回归

原r1在准备器参数检查失败，4.266秒内退出，未创建夹具或执行任何用例；InvocationID `93afb1ad23de4d888741fd61379487f3`保留失败。原因是原shell四槽开关不允许OSv目录切换；r2新增严格限定OSv组合的私有开关，没有放宽原shell开关或缩为3槽。13项定向检查覆盖准确预算、所有必需/非法组合、旧准备器默认行为AST等价、原25项分母，以及实际Python工作负载的正反例。

原r1无创建目录及残留，独立清理已核对。r2只补尚未运行的25项；未重复Linux池空/签名到期/轮换或原包其他已通过业务。

当前rc88的[Linux三个新增专项](2026-11-13-current-signed-pool-scenarios.md)也已独立通过。原18场景完整登记、rc88四必要路线正式千次性能、资源/长稳及其余40项原需求继续跟踪；warm仍 **5/9/13ms**。没有发布或修改全局池默认。

当前逐项索引`results/2026-11-14-rc88-pool-case-coverage/receipt.json`将原18项映射到具体报告及检查名：Linux18项、OSv13项有当前通过检查，OSv仍缺input_readonly、pool_exhaustion、refill_failure、artifact_expiry、template_rotation。这里是覆盖索引，不是门禁布尔登记；容量映射只涵盖active/物理slot/身份，完整资源验收另列，OSv TTL仅指job超时而非session。机器契约evidence仍为空，没有用诊断/旧候选性能或unsupported拒绝填充门禁。
