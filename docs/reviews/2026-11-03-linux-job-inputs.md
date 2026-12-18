# Linux 一次性任务输入实施前自评审

对应 [ADR-0055](../adr/0055-linux-one-shot-job-execution-inputs.md)。

| 风险 | 实施/验证决定 |
|---|---|
| 只放宽API而cold/warm丢字段 | 两条backend执行都携带env/cwd/固定stdin；真实Unix协议和同包KVM分别断言。 |
| 向未分配VM泄漏租户数据 | payload在prepare绑定完成后进入执行连接；池规格/boot args不含输入。 |
| 写stdin阻塞导致输出/超时失效 | 父端非阻塞监督循环推进，4KiB管道大输入/先输出后读/不读输入定向测试。 |
| 空输入丢失或非规范base64/无限内存 | API到launcher保留nil/空区别；guest限制编码长度和解码16KiB、canonical base64。 |
| cwd默默失败或root访问差异 | guest child降权后chdir，缺失/拒绝返回失败；验证只读/input及非法路径。 |
| Linux放宽破坏OSv控制变量 | OSv自身规则/签名特性保持；SDK按所选backend执行OSv前缀拒绝，普通schema不错误限制Linux。 |
| 过度回归拖慢开发 | L0定向、冻结一次L1、受影响Linux/QEMU/同包双SDK cold/warm；不重复未变OSv或性能全矩阵。 |

定向实现检查通过：Go准入/两条真实Unix协议/空输入往返race，Rust四项真实管道（4KiB容量、16KiB二进制、先输出后读、EOF/早关/超时），Python33项、Node19个具名用例及TypeScript、guest clippy。原生SDK补保留实际启动模式，真机验收必须断言warm而非接受cold回退。新增E2E脚本分别使用已安装双SDK，并核对配置、实际UID/cwd/哈希/拒绝/配额与零残留；仍待冻结CI和双架构/KVM验收，不提前标为完成。

rc59首轮完整CI发现新30ms背压测试的调度假设不稳定：child未获调度时stdout可以为空。只修测试辅助进程的输出就绪同步，先poll确认真实输出再启动计时，保留4KiB管道/16KiB输入、stdout及快速终止断言；生产执行逻辑未改。原失败CI和236份源码冻结保留，修正后的四项定向真实管道通过，另冻结rc60继续验收。

rc60实机warm池29项通过；新Python job探针的16KiB数据变量被脚本编辑误覆盖成短输入，因此所谓超限数据未超限。原probe整体为失败、不计14项成功或16KiB覆盖。只修验收脚本并显式断言16384长度，在新warm2夹具重验；运行源码、包、CI/QEMU/独立池专项未变化，保留原失败归档和单文件差异。

后续warm探针21项到清理检查时失败，原断言错误要求所有job-*目录为空，而待用pool VM也使用该前缀。只修改验收：新增共享host检查器，要求active=0、全部剩余lease为ready/无租户/无请求、PID代次/UID/cgroup合法，与doctor物理/profile账本一致，并对每台idle guest实际ping证明pristine；cold仍要求零实例/目录/cgroup。原失败整份保留、不计验收成功，另起warm3继续；同包独立warm29/CI/QEMU不重跑。

最终rc60完整CI、双架构各41文件离线包、ARM64 QEMU33、x64 cold/warm双SDK四组各23项（48次实际job）、基础API28/session26/原SDKv8和双语言生命周期各26项、warm会话补验13项通过。新host检查器实际核对三台idle guest仍pristine；冷路径为零实例。固定E2B同候选44报告仍22/34；性能与生产门禁未改。
