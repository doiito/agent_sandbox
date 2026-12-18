# OSv 任务退出结果桥实施前自评审

对应 [ADR-0041](../adr/0041-osv-task-exit-result-bridge.md)。结论：在单 VM 单次任务边界实现内核退出通知与 agent 一次完成，保留语言自身清理及原 VM 销毁。

| 风险 | 设计与必须验证的证据 |
|---|---|
| 只修 Python -c，破坏 CLI 或其他语言退出 | 不更改解释器或包装用户源码；拦截现有 OSv exit 入口，真实 main 返回与显式退出分别验收。 |
| 跳过 Py_FinalizeEx 取得假绿 | 固定源码表明 Py_Exit 已完成 Py_FinalizeEx；新增 Python atexit 输出及原 sys.exit(7)/异常断言，Python wrapper 保持逐字相同。 |
| kernel 启动/崩溃被误当任务成功 | 无注册默认关机；仅显式 exit 通知当前一次任务，abort/硬关机仍无伪造结果；pristine 期间不注册。 |
| 回调/上下文发布竞争、二次覆盖 | 版本检查，一次注册，release/acquire 发布；拒绝重复或错误版本，不支持注销/重置。 |
| main 与后台 exit 双写或双关机 | 完成权 CAS；返回码先存局部，只有赢家写共享结果/发送/ACK；败者等待 completed。 |
| 回调悬空或提前释放 argv/结果 | 上下文位于 agent main 生命周期；回调路径数据保留到该 VM 销毁，绝不把执行过的 VM 放回池。 |
| 完成线程递归 exit 等待自身 | 记录完成线程身份；同线程重入失败关闭，不递归发送或无限等待。 |
| 输出/输入线程、ACK 或锁死 | 复用既有有界 capture/feeder stop/join、传输截止与硬租期；故障注入覆盖无 ACK、断连、洪泛与并发退出。 |
| _Exit 额外刷新尚未写出的用户数据 | exit 通知路径不调用额外 C fflush，只排空已写入管道；正常返回保持原刷新行为。 |
| 声称全 POSIX 或完整生产通过 | 明确 atexit 原边界，保留 stdout/stderr、真实退出码、完整科学矩阵及 64MiB 独立目标；域名、正式签名、长稳/安全/性能仍开放。 |

先实现和验证纯注册/一次完成规则，再接入运行路径和真实任务；每次参数/测试工具变化不重复整套回归。rc47 的第 11 项失败、之前 10 项通过及零残留结果保留，不以新结果覆盖。

实施复核见 [rc48 验证](../validation/2026-11-02-osv-pipe-and-exit.md)：注册/完成并发与 ASan/UBSan、49 项原生 KVM、20 项 Python 512MiB、完整 CI、池 25 项和冷路径 33 项通过。Python atexit 标记和真实 7/1 退出码确认没有跳过 finalization。原测试把既有 guest_error 错写为 failed 的判负独立保留，修订后加强 host/guest/identity/timeout 校验并补 7 组正反例。64MiB 完整科学任务超时，整体目标保持失败。
