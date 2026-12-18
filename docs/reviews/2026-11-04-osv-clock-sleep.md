# OSv 定时等待实施前自评审

日期：2026-11-04；对应 ADR-0061；状态：设计核对及 rc68 功能验收完成。

- 真实 guest 错误和源码相符：不能删除 sleep 并把并发测试改成成功，也不能把正常非零 Python 错误当作 VM 管理回归。
- clock_nanosleep 直接返回正错误号；不得修改 errno 或错误地返回 -1。绝对等待保留 remain，不得把绝对时间当相对时长。
- timespec 秒/纳秒范围、无效 flags、过期绝对时间、大时间值及加减溢出都要覆盖。宽整数只用于计算，传递调度器的片段必须有界。
- 实际调度器等待位于锁外；单调/墙钟使用对应 OSv clock。已知 signal 和 CPU-clock 支持不在本次扩大承诺。
- Python/科学库/ROFS 与父资产逐字节对比；只对修改后的 kernel 新增来源，不能改写历史资产或沿用旧 kernel 摘要。
- rc67 另有验收夹具在交换默认模板后覆盖入口列表的问题，按实际所选默认模板保留入口；它属于验证配置修正，产品修复仍须新候选。
- 复核：[rc68](../validation/2026-11-04-multi-template-rc68.md)新内核实际 Python/C ABI、相对/绝对/过期等待、errno/remain、参数拒绝及并发/超时通过；原科学20项经同包生产 API 的512MiB warm VM通过。纯 C++ UBSan边界和完整CI、最终ARM QEMU45组通过。signal/CPU-clock与64MiB目标保持未通过/未声明状态。
