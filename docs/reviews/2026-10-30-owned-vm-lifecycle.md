# VM 实例所有权实施前自评审

日期：2026-10-30；依据 [ADR-0031](../adr/0031-owned-vm-lifecycle.md)。

| 风险 | 严重性 | 控制与验证 |
|---|---|---|
| staging 与 shutdown 并发，清理后又启动 VMM | 高 | 登记先于 staging；停止封闭登记；启动互斥，先 cancel 后等待；用阻塞 backend 验证竞争 |
| Wait 被重复调用或 watcher 等待自己 | 高 | 单一 Wait watcher，先关闭 exited 再发起销毁；并发显式关闭和自然退出测试 |
| 物理预算归还但 cgroup/目录仍存在 | 高 | cleanup 成功才释放；保留失败实例和证据、封闭准入；实际错误注入 |
| 退出收尾取消正常 job 的结果读取 | 高 | VM context 与调用结果 drain 分离；保持独立有界 vsock 结果读取，API KVM 回归 |
| session 关闭与命令持锁互相等待 | 高 | graceful shutdown 只 TryLock，随后取消；owner 不等待 session 锁；并发取消与 Close |
| 改变既有错误/超时/取消和 TTL 语义 | 中 | 复用结果解析与冷路径时限，Go/helper 和真实 API/SDK 定向回归 |
| 关机只等 active 而遗漏未来 idle/booting | 高 | 管理器注册表覆盖整个实例生命周期，统一 Shutdown；未清理即返回错误 |
| launcher 停止后 API 仍缓存 running | 高 | rc30 实机发现：原 GET 只读本地元数据，依赖 5 秒心跳收尾；GET 必须同步确认 launcher，连接失败移除句柄，不将请求繁忙当作已确认存活 |

本批次先解决共用所有权，不启用未实现的 warm pool 配置。下一批 scheduler 必须将 ready/claiming、补池、健康和 ACK 丢失接入该 owner，继续执行 ADR-0029 的完整门禁。


## 实施后复核

owner 已接入普通 job 和 Linux session；清理错误保留注册表/身份/物理及 active 预留。登记与资源准入在关闭标记下互斥，Shutdown 同时等待登记前已预留的请求收尾。短任务的 lease 在唯一 Wait 启动前持久化，避免 `/proc` 身份在 reap 后消失；非 jailer 开发路径仍取消整个进程组。rc30 实机新增测试发现的缓存 running 已修正为同步确认，并增加失联和繁忙查询回归。

[rc31 验收](../validation/2026-10-30-vm-owner-rc31.md)包含最终 CI/race、ARM64 无网卡 QEMU 23 项、指定服务器双语言 SDK、job API 28/28、session API 26/26、双 VM SIGTERM、SIGKILL/对账、共享容量复验，以及 OSv 生产前跨进程 33/33；全部通过且专用夹具已清理。pool scheduler、ready/claiming 和性能门禁仍待完成。
