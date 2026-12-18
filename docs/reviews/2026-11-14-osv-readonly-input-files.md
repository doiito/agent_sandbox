# OSv只读输入实施前自评审

2026-11-14，审查[ADR0121](../adr/0121-osv-readonly-input-files.md)。

用户已明确本次发布补齐OSv输入，不能通过调整case适用性或保留unsupported来降低交付范围。相反，旧签名模板和OSP1必须保持原拒绝行为，新能力仅由受信manifest启用，kernel/agent/BOM须一致，不信任调用方自报能力或文件路径。

OSP2要与OSP1分离模式、magic和revision；只在未绑定prepare时接受557624字节的有界输入帧，OSJ1与旧模式不放大。Go与C必须分别验证64/512KiB/32KiB/1024/255/16这些边界，校验全部文件后才创建树；UTF-8与C1控制字符、NUL、重复/祖先冲突、保留位、溢出/截断和混合协议均须有反例。

只读是VFS挂载语义，不是0444权限替代。RAMFS持有自己的数据，不可引用即将释放的wire buffer；构建失败不得留下可执行模块或半发布输入。挂载成功后剩余期限应扣除实际准备耗时，ACK丢失保持一次准备/用后销毁，不能再次投递未知用户代码。每VM输入树与只读挂载点不应通过全局guest镜像或宿主共享目录污染其他租户。

真实OSv必须验证文件读取、空/最大/嵌套/二进制数据及写/截断/rename/delete/chmod/link等失败；VFS源码或native stub不足以证明实际只读。挂载创建、VM取消/超时与launcher/API崩溃都要有归属与回收证据。OSv共享地址空间的根本限制不扩大成guest内部安全承诺。

当前候选证据先冻结，之后集中产品变更及一次完整CI/双架构离线/ARM QEMU/指定机回归。新OSP2默认模板与OSP1兼容分别验收，不把原25项中旧输入拒绝测试当新功能通过；最后按5/9/13ms做当前新候选四路线正式采样，全部40项及未完成原要求继续保留。

冷启动复核：新能力须覆盖完全未启池的cold，不能只覆盖warm与profile mismatch的cold miss。当前无池OSv的OSJ1直达路径需要实际pristine准备和正确startup/ledger/cleanup逻辑；不能为使测试通过而偷偷启用预热或改配置默认值。三条路由各自验证，旧模板继续兼容。

真实挂载后的复核：路径truncate的VOP入口和基于只读fd的ftruncate是两条独立路径，均须在调用VOP前检查实际挂载的MNT_RDONLY。不能因只读open已被拒绝就推断O_RDONLY fd不可截断。chown/lchown/fchown继续保留可写文件系统的既有无所有权语义，只读目标必须拒绝。sys_link失败只释放实际取得的dentry。首轮失败及修复后每个组件任务分别归档，新增ftruncate反例继续以新任务验证，不扩展之前已通过的分母。
