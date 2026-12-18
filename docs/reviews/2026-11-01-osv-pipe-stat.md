# OSv pipe fstat 实施前自评审

日期：2026-11-01；[ADR-0040](../adr/0040-osv-pipe-stat-metadata.md)。结论：先证实旧内核行为，仅修复真实管道元数据，再按候选影响做回归。

| 风险 | 设计与证据 |
|---|---|
| EBADF 其实由 close/dup2 错误引起 | 修复前同时验证 fcntl、读写和 fstat，对 pipe 两端/dup/标准流分别记录，不能只看 Python 日志。 |
| 修改 special_file 掩盖其他类型错误 | 仅覆盖 pipe_file::stat；socketpair 和其他 special_file 保留原边界。 |
| inode 指针泄露、两端身份不一致或溢出 | 同一共享元数据；专用虚拟设备标识与饱和式原子 inode，禁用指针转换，耗尽返回 EOVERFLOW。 |
| stat padding 泄漏或字段未初始化 | 元数据先逐字清零，再填写固定字段；不可变快照使用完整结构复制。 |
| 时间和并发数据竞争 | 构造时创建不可变快照，两端/dup 共享，stat 不拿 buffer 锁，IO 热路径不增加锁或时钟查询。 |
| 分配失败泄漏 pipe/fd 或异常穿越 C ABI | RAII 覆盖 buffer、端点、共享状态和 fd；显式处理 bad_alloc/int errno；创建/关闭与错误路径定向验证。 |
| 通过绕过 Python 初始化或清理取得假绿 | 不修改 CPython 的异常判断，不重定向正式 stderr 到 console，不跳过正常 finalization；真实任务结果与退出码均验收。 |
| 高频全量回归拖慢开发 | 先探针/ABI/共享元数据定向检查，冻结新 OSv kernel 后一次 CI 与受影响 OSv 回归。Linux rc46 基线保留。 |

仍需确认专用 pipe 设备标识不会与现有 mount fsid 冲突，以及时间取得失败的行为。实现前检查原 fd/pipe 生命周期，探针失败和所有旧候选保持原样。

首次 Linux 参考的 24 项中两个 IO 更新时间断言失败，其余成功。额外 120ms 间隔的 os.pipe/fstat 实证和 Linux 上游源码均表明，匿名管道不在读写时更新时间，有名 FIFO 路径另行更新。因此实施前修订为不可变创建元数据，保留初版探针和失败，避免引入不必要的热路径时钟/锁；这不删除有效 fd/stat、错误 fd、IO、身份和真实 Python 任务的门禁。

原内核 31 项实机探针确认有效 pipe 两端 fcntl/读写成功但 fstat 返回 EBADF，另发现 nonterminal 断言失败。实际生效的 isatty 位于 fs/vfs/main.cc，现有非终端分支不写 ENOTTY，错误 fd 返回 -1。补正这两个分支并新增独立错误 fd 断言；固定通过条件增加到 32 项，不删除失败项。先保存原结果，再用同一更新探针对旧/新内核分别验证。

实现复核：仅替换 pipe_file 的 stat 与创建路径，pipe_buffer 和读写方法逐字保持；创建时间只在 pipe2 查询一次。buffer 本身增加作用域内 intrusive_ptr，弥补端点创建中途失败时的所有权窗口；fd 全部就绪后才写调用者数组。不可变共享快照已通过 16,384 个并发 inode、128 次饱和拒绝、32,768 次并发复制和 padding 清零检查。ASan/UBSan 首轮因 ptrace 下 LeakSanitizer 不可用而失败，保留原日志；原程序在沙箱外复验通过，未禁用检测。overlay 连续两次应用通过，固定内核已离线编译成功，尚待真实 guest/语言任务与候选回归。

真实 guest 复核：旧/新内核使用逐字相同的 32 项模块、rootfs 与 Firecracker/jailer，仅 kernel 改变。旧内核复现有效 fd/stat 的 EBADF 及 isatty 两条错误约定；新内核全部 32 项通过，进程/cgroup 清理完成。首版控制器额外要求 Firecracker 返回 0，导致整体判负；串口与固定 arch/x64/power.cc 确认非 ACPI 下 poweroff 故意执行 reset/triple fault，no-API runner 报 Shutdown(GenericError)/1。修订仅认可完整探针之后的这个特定停止路径，任意 code 1、缺结果、顺序错误或内核 fault 仍拒绝；保留原报告并对同一原始串口复核，未重复无关 VM 回归。原生探针仍不替代签名 agent 的任务结果回传验收。
