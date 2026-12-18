# 2026-11-05：guest代码控制服务与会话处理器

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

状态：guest控制核心已完成双架构定向功能验证；对应[ADR-0068](../adr/0068-session-code-control.md)。同33项输入构建的真实guest/helper及PID1测试程序，在x64、aarch64各通过15组、合计30组。公共API、SDK/MCP、签名代码模板及同包vsock/KVM继续实施，E2B仍23/34，要求28项未满足。

## 实现与边界

新增[code_service](../../linux-guest/src/code_service/mod.rs)短连接服务，正式入口为host CID=2的vsock5003。信封fc-code/v1绑定session_id、64字符hex nonce和pristine binding，输入128KiB、输出256KiB；四个物理控制线程回收join后才补位，命令进入原16条actor队列。已接受执行在提交连接断开后继续运行，可用事先生成的执行ID查询，重复提交拒绝。

Pending允许内部预启动而拒绝租户操作；Prepared按固定binding授权；legacy仅在主入口确认session后授权，并由首次合法代码信封锁定session_id；Revoked不能恢复。Client内部调用期限取原两秒上限与租期的较小值，actor逐条检查停止信号。服务监听线程拥有Manager，租期到期独立停止并join Manager，随后回收连接线程，不依赖主命令入口再收到请求。

main按明确的agent.code=5003启动，默认预启动Python，可选择canonical JS/TS语言。仅真实kernel v2/固定版本/Idle后才发布agent ready。可选code_service就绪元数据核对原预启动上下文的当前Idle及generation；它供初始池就绪核验，不能作为租户使用后再次入池的依据。prepare在ACK之前发布代码权限，one-shot/poisoned/关机先撤权，main在poweroff前join服务。旧模板不自动开启入口。

本轮使用Unix连接作为传输注入点，执行正式服务、正式main处理器、真实解释器、真实cgroup/subreaper及默认helper；**没有据此接受真实5003 vsock连接或公共owner API**。正式CID检查沿现有accept_host_vsock_until实现，待新候选同包KVM验证。

## 实际验证

| 每架构组 | 实际范围 |
|---|---|
| 预启动失败 | 缺脚本时服务启动拒绝，helper和cgroup回收 |
| 真实初始化 | initialize_guest(true)、ext4工作盘、10000用户/0700、空工作目录、真实预启动ready；pristine ping后控制仍拒绝 |
| legacy授权 | 主ping ACK后立即获取同一个warm默认上下文；绑定首次session，其他session拒绝；真实UID/cwd/持久变量 |
| 并行控制 | 真实shell仍运行时Python写文件，原inotify收到事件，普通命令正常结束 |
| JS | 持久变量、await、富结果/stdio、用户错误及CPU/await/普通Promise三模式取消后保留状态 |
| TS | 同上，执行真实TypeScript转译和解释器 |
| Python取消 | CPU/await取消、另一上下文并行和list控制、原变量保留 |
| 配置与限额 | create/cwd/env恢复、四上下文配额、执行超时 |
| 断线恢复 | 提交后断开，查询真实执行日志及唯一终态，不重放、不重复修改变量 |
| 繁忙生命周期 | restart/remove、旧generation拒绝、setsid后代PID回收、另一上下文状态保留 |
| 服务关闭 | 四个未完成控制连接时关闭，join全部控制线程/解释器，入口PID及cgroup消失 |
| prepare与租期 | ACK后立即按binding调用，缺/错binding拒绝，真实只读输入；timeout=0的CPU执行因12秒租期停止，在Drop及下一次main请求之前确认零cgroup/PID |
| one-shot准备 | 发布ACK前撤销预启动上下文，代码就绪声明消失，实际回收 |
| poisoned主请求 | 主入口binding错误后撤权、回收，不能继续使用上下文 |
| legacy一次任务 | v1任务撤销代码服务，普通任务仍正常完成，无跨工作负载误杀 |

本地Rust库11项、原agent加策略55项共66项通过，5项需专用VM环境的用例忽略；不可跨线程迁移doctest通过，含验证器的all-targets clippy通过。首次native用例揭示serde对unit list忽略额外字段，已改为零字段结构变体，线上JSON形状不变；原始红/绿日志保留。另有真实四连接满载、第五连接等待及替补、部分读关闭、prepared到期无需新连接等native检查。

两架构均为TCG、无NIC、单vCPU、1536MiB；x64使用项目6.18内核，ARM使用匹配模块的Debian6.1.0-50验证内核。记录整组及资产复核耗时x64为146,512.209ms、ARM为197,573.119ms，不能作为启动性能或64MiB证明。两个默认helper及两个PID1测试ELF均通过静态musl+mimalloc3.3.2/secure4检查，父进程和解释器没有混同分配器性能。

## 夹具问题与回归策略

首次构建完成后，宿主mkfs1.46不识别关闭orphan_file的选项，VM尚未启动即失败。兼容参数探测成功后，仅复用未启动过的编译/镜像：核对全部编译输入、再次核对完整staged库封印，保留失败源码和mkfs日志，正式退出再复核真实assets封印；减少重复构建与磁盘副本。

ARM验证内核的ext4/virtio驱动为模块，最初未加载；现有内核deb的模块ELF依赖闭包提取后，确认与已有ext4字节相同。随后内核日志显示MMIO反序枚举导致工作盘为vda、只读占位盘为vdb；调换QEMU设备创建顺序后，完整15组通过。所有尝试使用相同Rust测试ELF，没有降低真实ext4断言。曾探测包内ARM内核，但该QEMU夹具没有产生功能标记，未计入通过。

正式验证脚本增加显式ARM模块目录与反序磁盘配置；[bootstrap整理](../../scripts/linux_code_vm_bootstrap.py)产出的wrapper和Rust ELF与实际通过的QEMU输入逐字节相同。只有验证平台启动适配发生整理，生产Rust/解释器未再变化，未重复x64整组。完整候选CI与同包E2E留到API/SDK和模板冻结。

生产worker启动期限实际为30秒，验证器ready观察为40秒。此前空闲async记录误将40秒写成生产期限，此处按源码更正；没有改变生产超时。功能和实际验证继续优先，深度扫描/fuzz不阻塞本轮。

## 证据、整理与后续

[阶段回执]（历史附件已缺失，原路径：`../../results/2026-11-05-guest-code-service/phase-receipt.json`）、[矩阵]（历史附件已缺失，原路径：`../../results/2026-11-05-guest-code-service/matrix.json`）及[整理回执]（历史附件已缺失，原路径：`../../results/2026-11-05-guest-code-service/retirement.json`）索引正反日志、33项源码快照、实际ELF、ARM wrapper及七个匹配模块。归档156份小文件并验证后，删除两份已结束验证目录及其cpio/工作盘，共1,713,900,330常规文件字节，约1.60GiB；真实运行时删除前后完整封印均通过。项目内实际依赖、模块验证输入、rc70与回滚包保留，不将共享磁盘变化当作清理净收益。

当前发布基线仍rc70；guest5003的真实外部连接、launcher/API owner与TTL、两SDK/MCP、新签名代码模板/离线包、同包KVM和完整CI尚未验收。原40项、其他语言、64MiB、快照、warm千次性能和生产门禁继续开放。ARM KVM按用户要求免验。

```bash
python3 scripts/test-linux-workload-qemu.py --architecture amd64 --code-service \
  --work build/validation/code-contexts/service-amd64-new
python3 scripts/test-linux-workload-qemu.py --architecture arm64 --code-service \
  --arm64-module-directory build/validation/qemu-arm64/code-service-modules \
  --work build/validation/code-contexts/service-arm64-new
```
