# 会话目录监听 rc69 验收记录

日期：2026-11-04；当前状态：本候选失败，未验收。完整 CI、双架构包与 ARM QEMU 通过，但x64实机在“停止一个监听后立即重建”时返回400；基础API、会话、双SDK旧流程已通过。失败日志与清理回执保留，后续修复另建候选。E2B仍为22/34，原40项、完整性能/内存和生产条件继续开放。

设计与边界见[ADR-0062](../adr/0062-session-directory-event-watch.md)及[实施评审](../reviews/2026-11-04-session-directory-watch.md)。本批按用户要求优先功能和一般安全，ARM KVM免验，域名证书验收继续延期。

实现 Linux 签名 v4 的 `workspace-watch-v1`、guest inotify独立通道、宿主独立短RPC及租户会话索引、原生API、Python/Node/TypeScript与MCP。同步run占用原控制连接时，监听及会话模板查询仍可进行。原owner连接和现有共享VM账本继续控制生命周期。

每会话4个活动监听，保留16条历史；每监听128目录、256事件/64KiB，分页64条。前进游标确认并释放旧事件，每监听一个消费者；溢出显式终止。递归目录新增登记存在inotify固有窗口，entry是处理时的可选元数据，不保证每系统调用一条事件。未实现的自定义user、网络挂载和客户端单次请求超时选项明确拒绝。

| 检查 | 当前结果 |
| --- | --- |
| 冻结414个输入的完整功能CI | 通过，247.528秒；Go/race/vet、进程、Rust/clippy/musl及既有检查 |
| Python / Node命名单测 / TypeScript | 47 / 28 / 通过 |
| guest监听测试 | 13项；Linux guest总计52通过，另2个特权测试由专门环境执行 |
| 双架构离线签名包、ELF与BOM schema | amd64 65文件、arm64 51文件，通过；新rootfs与guest来源绑定 |
| 最终arm64包，无NIC QEMU | 48组通过，77.649秒；包含实际ARM inotify、宿主监听控制与MCP |
| x64同候选cold/warm及既有核心流程 | base旧流程通过；新监听替换槽位失败，后续夹具未执行 |
| E2B files.watch_dir双语言真实行为 | 待完成，不计兼容分子 |

候选包摘要：

- amd64：`b45956c28cf95a0fbc4d0db54589b285799ccbb20ffde33be20209e9902edddc`
- arm64：`b5b3f818f6e56767703b38de76d1d587e3be1949b903dd60c3232675abbc9e0c`

真实依赖保存在项目的 `assets/allocators/mimalloc/artifacts/rc69-r5` 与 `assets/offline/candidates/rc69`；沿用项目内的内核、HTTP客户端、公共CA和OSv科学资产。Rust guest使用静态musl+mimalloc 3.3.2、O3和既有secure配置；本批未证明整体性能提升。Go组件仍使用Go分配器。

aarch64首次构建完成了Rust编译，但沙箱不能访问既有Docker C编译器以生成来源证明；使用同一项目编译器重跑后验证成功。已对比两次agent/executor/libmimalloc字节一致并删除不完整副本，保留失败和重跑日志。QEMU结束后，先核对最终包与保存日志的摘要，再删除457,043,968字节验证副本；真实内核、模块和发行资产保留。

机器证据保存在 `results/2026-11-04-directory-watch/rc69`：CI来源绑定、CI日志、package-impact、最终ARM QEMU、失败KVM日志/归档及清理回执。实际base夹具服务和测试凭据已回收。已验收rc68保持历史证据与回滚用途。

根因复现：监听服务在accept前清理结束线程，随后阻塞等待连接；连接到达时旧线程可能已退出，但线程列表的旧长度仍为4，导致新连接被直接丢弃。完整listener回归测试在原逻辑下稳定出现Broken pipe。修复在物理线程仍满时暂停accept，将新连接留在有界backlog，待线程join后再接收；连续16次立即替换通过，同时保留4线程上限。另将就绪前传输丢失归类为unavailable，避免误报调用者请求非法。新结果归后续候选，不覆盖本次失败。
