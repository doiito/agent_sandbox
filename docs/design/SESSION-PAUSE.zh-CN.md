# Linux 会话执行暂停/恢复设计

日期：2026-11-18；决策：[ADR-0130](../adr/0130-owned-session-execution-freeze.md)。本文件描述待交付行为，不是已通过的验收报告。

## owner 与状态

暂停是既有租户 VM 的执行状态，VM 的生命周期 owner、活动预留和物理账本继续有效。root `Session` 的已确认状态仅为 running/paused；独立转换锁串行操作，短生命周期锁只更新转换标志和公开状态，不跨内核 I/O 或等待。转换期间拒绝新的 guest 准入，元数据可返回上一次已确认状态，成功控制响应才发布目标状态。

Pause/Resume 必须通过现有租户所有权检查和独立 launcher RPC，不能依赖被同步命令占用的持久连接。跨租户和未知会话沿用 404。原生 API 的暂停返回暂停状态，恢复返回运行状态；重复操作重新核实内核当前状态，不仅相信缓存。原生 gRPC 与双客户端返回同一状态，MCP 复用认证 API；E2B facade 不据此宣称持久 pause/connect。

## 内核控制

目标路径来自可信 JailerConfig、当前 VM workdir 和租约，不来自 HTTP 参数。打开 leaf 时使用目录 FD、no-follow、close-on-exec，并确认实际 cgroup v2 文件系统。操作前及完成确认后校验同一租约和活进程代次、直接 domain 成员、无后代 cgroup。合法 KVM kernel worker 沿用现有 PF_KTHREAD 检查，其他用户进程拒绝。

用固定文件名相对打开 `cgroup.freeze`、`cgroup.events`、`cgroup.stat`，禁止创建控制文件，读取保持上限。写 1/0 后等待请求值与 `frozen` 同为目标值、`populated=1`。父组仍冻结时不能误报恢复成功；缺字段、重复字段、非布尔状态、空目标和身份变化都失败。最多两秒内确认；调用者更早取消时立即停止轮询。

底层返回“是否已经尝试写入”与错误。写后结果未知时，调用者不能重试相反操作、确认状态或释放预留；需要进入 owner 的失败/回收路径。内核写入本身不能被描述为可抢占的用户态超时，故不持有阻塞 TTL/Close 的锁。

## 并发、超时和 guest 通道

暂停允许保留已开始的命令、代码执行和内存状态；其原 host 截止时间继续有效。租户可以恢复后进行 guest 控制，或直接销毁整会话。暂停后拒绝新执行、文件、代码、watch/port guest 控制和命令输入，不伪造 guest ACK。缓存中的命令/事件观察仍可返回既有数据。

必须逐条审查后台 port/watch 的维护与关闭：暂停期间不发会超时的 guest 健康请求，host 已关闭的端口不能复活；必要的 guest 端收尾延至恢复或整 VM 销毁，所有预留保持计账。禁止恢复用户执行来偷偷完成内部关闭。已有操作在其真正截止时间到达时按原策略取消/回收；不得为了暂停而无限延长 transport timeout。

soft TTL 和 hard lifetime 不冻结；SetTimeout 不能延长 hard lifetime，不能复活过期会话。Close/取消/owner 断连走 host 销毁，不先唤醒 VM。进程死亡、cgroup 空和身份释放分别确认；未知回收保持故障锁存与容量占用。

## 分阶段验收

1. 组件：异步完成、取消前/后、祖先冻结、空目标、错误/替换 owner、恶意成员/后代、控制链接、读取上限及 FD 释放。mock 只证明状态协议，不能证明真实 cgroup 或 KVM。
2. 内核：在唯一隔离 cgroup 中冻结一个实际进程，确认执行计数停止、解冻继续、SIGKILL 与回收；无其他业务 PID，结束核对原进程代次和零残留。
3. KVM：cold/warm 的既有 Linux VM，确认同一 VM/PID/start ticks/UID/配额；冻结后 vCPU 不运行、恢复后新 vsock 往返和文件/内存继续；暂停状态取消/TTL/API 或 launcher 丢失均回收。测试使用独立有限夹具和有界日志。
4. 产品：原生 HTTP/RPC、两客户端与 MCP 的同包成功/拒绝/幂等/并发，暂停超过 API 心跳周期、跨租户 404、列表与续期、命令/代码/watch/port 的暂停边界和取消回归；双架构编译与 ARM QEMU，集中一次候选 CI 后执行。

快照的内存/设备一致性、熵、时钟与 vsock 重握手、磁盘闭包、加密和跨重启持久恢复不由本设计证明，继续保留 LIFE-03 的未完成项。新的性能候选需要独立绑定正式 SLO，不能把当前发布的 5/9/15 ms 成绩改绑到新包。
