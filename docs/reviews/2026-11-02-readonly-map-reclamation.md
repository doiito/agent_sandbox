# 只读映射回收实施前自评审

对应 [ADR-0043](../adr/0043-reclaimable-readonly-osv-mappings.md)。当前结论：先量化驻留，不提前修改页缓存或生产内核。

| 风险 | 设计约束与所需证据 |
|---|---|
| mincore 本身触发 fault，得到错误驻留 | 先检查固定 safe_load/fault fixup 顺序，再用未访问匿名区、单页写和前后驻留实机验证。 |
| VMA 总和当作物理内存或只读当作可丢弃 | 分开 sysinfo/映射驻留/权限；说明重复映射与 RELRO/COW，报告上界而不伪造最低 RAM。 |
| borrowed/owned 混淆或复制期间释放 | 每页所有权明确，借用页不纳入新回收；检查已有 COW 的复制与移除顺序。 |
| 清 PTE 后先 free、TLB 仍指向旧页 | 记录 PTE、跨 CPU 同步、归还页严格顺序，包含单 PTE 情况，不复用错误的当前 fault 假设。 |
| munmap/页表回收与淘汰竞态 | 核查现有 VMA/write/read 锁序、页表生命周期和 deferred free；并发故障注入与数据校验。 |
| 元数据分配在缓存锁内触发自身回收 | 元数据预算/预分配/emergency 规则先设计，回收路径有界、不等待 I/O，不用 try-lock 掩盖永久失败。 |
| 只让小测试通过 | 原 20 项语言功能、完整 64MiB 科学任务和原期限保留；启动/吞吐/IO 代价单独记录。 |

源代码复核发现通用 drop_read_cached_page 的“单 PTE 不同步”注释只针对当前 fault，不适合后台压力回收；owned page 的析构会立即 free，因此不能只新增一个调用该函数的 shrinker。此发现是实现前约束，不作为当前既有路径存在可利用缺陷的结论。

实施前实测已完成：[驻留与 Python 分配报告](../validation/2026-11-02-python-import-memory.md)。最终只读权限文件驻留约 15MiB，不足以独自弥补约 85MiB 与 64MiB 的差距；暂不实施回收，先验证源码编译与 Python 分配路径。此处没有关闭 64MiB 或性能门禁。
