# Linux代码运行时与上下文实施前复核

日期：2026-11-04；对应ADR-0063/0064。运行时闭包设计通过；上下文监督设计仍需原型与协议复核，尚无功能验收结论。

- 当前Linux只有Bash，OSv Python为一次性模块。运行时能力必须新增真实签名模板，保留两条既有路径，不能给旧模板添加假能力。
- 目标为Python与Node双架构离线闭包，Python/科学版本延续已固定来源，Node官方22.23.4固定版本资产已核对。目标机器不下载依赖，真实库/源归档/清单留项目。
- arm64交叉链接必须使用目标库并实际在QEMU执行；宿主能够运行或readelf架构正确都不足以证明功能。动态loader/DT_NEEDED/符号版本、许可证和来源均需封存。
- Rust仍静态musl+mimalloc；不同运行时进程保持各自分配器，避免跨分配器所有权错误。64MiB和整体性能未通过的结论保留。
- 固定接口要求持久状态、错误/富输出及context独立重启/删除。专用控制fd、控制与执行并发、子进程归属、取消后状态、warm干净ready必须先有原型证据。上下文监督器异常不能误杀其他正常VM或声称已回收未知后代。
- Node顶层await/声明持久和Python表达式/异常/富结果需要实际语言测试，不能只做SDK mock。输出回调和关闭责任与已有命令后台观察语义分别明确。
- 使用原34项方法分母和原40项需求；五项code方法只有双SDK同包真机正反例后才计数。当前23/34保持不变。完整CI与最终双架构包在实现冻结后集中验证，避免高频整套回归。

2026-11-05原型复核：[双架构实际运行](../validation/2026-11-05-linux-code-runtimes-and-kernels.md)通过。独立根目录/ARM QEMU执行Python、NumPy/pandas、Node/npm、TypeScript及pip；原型kernel覆盖持久状态、隔离、富结果、异常/拒绝、临时环境、中断后续用与显式新进程重置。三个Node中断周期在两架构均通过。PID namespace原型能清理setsid后代并保留另一工作负载。仍未通过正式Rust监督、独立guest/launcher服务、SDK/MCP、pristine预热/领取、同包KVM和发布；不把这些原型结果计入E2B分子。

实施前必须解决普通命令的guest-wide cleanup与新解释器共存，明确namespace PID1死亡/父进程死亡、输出及控制流预算、VM TTL和上下文失败的单一归属；只有文档或Go原型不足以证明Rust实际监督。初版错误回调和SIGINT缺陷均保留失败材料，已修复路径以固定源码R6为准。

2026-11-05后续：[ADR-0065](../adr/0065-linux-workload-supervision.md)因SDK PID契约否决生产每工作负载PID namespace，采用独立cgroup/subreaper并完成[双架构32组实际验证](../validation/2026-11-05-linux-workload-supervision.md)。普通命令已迁移，当前不再使用PID1全局kill/reap；代码服务、会话接口、worker寿命、warm交接与完整同包链路仍需推进。
