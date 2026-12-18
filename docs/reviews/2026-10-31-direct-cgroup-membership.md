# 实时 cgroup 成员验证实施前自评审

日期2026-10-31；依据[ADR-0037](../adr/0037-direct-cgroup-membership-verification.md)。运行时尚未修改，完整API性能没有新的通过声明。

| 风险 | 约束与复核 |
|---|---|
| 普通文件或目录替换伪造归属 | 合法parent/instance、O_DIRECTORY/O_NOFOLLOW、Fstatfs确认cgroup2；同目录FD下openat/O_NOFOLLOW；非该文件系统拒绝，读界限包含超界一字节检测 |
| threaded domain聚合后代PID冒充直接成员 | type前后均须精确domain；真实内核负例：threaded子树的domain threaded根确实能读到目标PID，但验证必须拒绝 |
| 看到相同数字就接受错误进程 | 原PID/start ticks/活状态/owner/lease/绑定校验不删；准备后复核。成员读取只证归属，不证代次 |
| 接受额外宿主进程/半行数据 | 列表完整且仅含预期规范PID，重复可接受；空/未知PID/截断/超16KiB均失败。未来多进程VMM不自动兼容 |
| 读取失败后回退掩盖异常 | 任意缺文件/权限/ENODEV/类型或成员失配失败；无旧路径fallback，不放回ready，不减少cleanup和预算保留 |
| 挂起/FD泄漏 | 读取有字节上限；每个open成功均可靠close，失败也关闭；context仍由领取后续检查控制，未承诺内核阻塞能被Go context强制中断 |
| 只验证解析不验证内核语义 | 标准库Go定向/并发/race；另用受控自有sleep进程及新cgroup验证迁移、后代、threaded聚合、退出；不迁移/杀外部进程 |
| 把接口微基准当完整收益 | 中位数已有增加，真实新候选必须测总启动；旧样本/首轮失败保留，正式门禁不放宽；一次候选CI/E2E避免逐次全矩阵 |

先实现并做定向测试；如真实内核负例与模型不符，修订设计而非跳过。成功后再冻结新候选，完成用户要求的CI、双架构及E2E回归。

实现复核：目录FD固定同一节点并确认cgroup2，成员/类型文件通过openat的NOFOLLOW/CLOEXEC读取，使用有界直接syscall读取，EINTR仅重做未完成的读取；前后类型严格domain，不回退原接口。新增5组本地Go测试覆盖重复/非法PID、读取界限、普通文件系统拒绝、固定目录/符号链接、类型变化/ENODEV及256次错误读取无FD泄漏。原atomic warm/迟到TTL等定向回归通过。指定服务器静态Go测试程序已完成7个真实内核断言：空节点拒绝、直接成员接受、外组拒绝、普通后代拒绝、能列出后代PID的threaded domain根仍拒绝、恢复直接成员接受、未回收zombie拒绝；测试父cgroup已删除。新候选完整CI/双架构/E2E及总启动验收待完成。

rc41候选复核：完整本地CI（含race）和ARM64 QEMU28项通过，双架构包已验签；但指定服务器初始池在guest已ready后因成员失配不断回收，准备阶段失败，尚未进入功能/性能批次，已清理并保留原候选及失败归档。仅sleep子进程不能证明真实KVM的完整宿主进程模型。先在新隔离夹具使用已通过的rc40原包，只准备池并观察自己VM的cgroup成员：PID/TGID/UID/comm/stat flags/可执行文件与前后代次，不采参数或用户数据，不发租户任务；按原路径清理TLS/auth/VM/cgroup。可能的KVM内核worker尚待实测证明；不因希望测试通过而改解析约束，须先核对实证和内核语义，再修订ADR。

修订实施前复核：两个真实ready VM均含Firecracker和同组的kvm-nx-lpage-recovery worker；后者flags=2129984、无用户exe，PID代次/路径已核对，原夹具已清理。内核源码明确worker继承创建者cgroup，项目原有moveKVMPITThread也把PIT worker计入该组。初版排斥所有额外PID的约束与项目真实模型矛盾。修订只允许内核stat带PF_KTHREAD的额外成员，不按名称或root UID判断；列表仍必须含原VMM，其他用户进程/未知读取/非法列表均失败，重复worker去重读取。成员证明不替代原进程代次、活状态、owner/lease/绑定与前后domain检查；worker不从账本或清理排除。新增内核flags解析/伪造comm/缺VMM负例、同组额外用户进程的真实内核反例，并在已准备的真实VM夹具直接运行新Go验证函数正例；先完成这些定向项再冻结修订候选，rc41全部失败证据不改写。

修订定向复核已完成：本地成员/atomic warm测试通过；服务器八项真实内核断言通过，新增“原VM仍在组内但混入用户进程”拒绝；同一修订Go程序在两个真实ready Firecracker实例及两个KVM worker上直接验证通过，前后代次核对且夹具已清理。新候选将执行一次完整CI与双架构/E2E，未把这些定向正例扩大为完整候选通过。

最终复核：[rc42](../validation/2026-10-31-direct-cgroup-membership-rc42.md)完整CI/race、双架构包及ARM64 QEMU28项、Linux池29项、OSv池25/冷路径33项、同包SDK/job/session/隔离/停止/崩溃通过。每后端128次任务全成功，readiness均无>10ms；Linux总启动p99=6.341ms、p50=4.539ms，OSv=5.347/3.705ms，中位数较rc40增加，完整目标未达到。152个运行源码/资产绑定，十一份夹具及四个VMM/四个内核worker原代次退役已核对；失败证据保留，正式门禁继续失败。
