# musl 静态 mimalloc 实施前自评审

日期：2026-10-31；[ADR-0039](../adr/0039-static-mimalloc-musl-guests.md)。结论：按两个真实 musl guest 的 allocator 边界推进，版本、双架构功能及收益均需实证。

| 风险 | 设计与验证 |
|---|---|
| 只链接了库而未实际替换 Rust 堆 | 两个入口显式引用共享 allocator，musl 测试验证 std 分配指针由 mimalloc 拥有及实际 C 版本；发布配置和对照身份区分。 |
| 跨 allocator 释放、C malloc 误覆盖 | 使用官方 Rust MiMalloc 与 mi_* 配对，关闭 C override；审查 FFI 所有权转换，保留 libc 原始分配的原始释放函数。 |
| ARM64 TLS/原子指令/启动递归 | 通用 ISA；核对实际编译 flags，aarch64 静态测试在 QEMU 完整执行，覆盖多线程与跨线程释放。历史 issue 不作为当前版本兼容证明。 |
| 构建绑定与 C 实现版本混淆 | 锁定 wrapper/sys 的官方摘要，实际包头为 C 3.3.2，记录源树/编译器/flags/sysroot；SBOM 分开列明。 |
| 离线机器缺库或删除 /tmp 导致失效 | vendor 和实际源/头文件在项目 assets；发布静态 ELF、无 INTERP/共享 allocator；目标安装不触发 Cargo/pip/包管理器。 |
| 大虚拟地址预留、guard page 或 RSS 回退 | secure/no_thp 与原资源限额并用，记录 VSS/RSS/峰值；分配和真实任务分别对照，不能用更大内存 profile 掩盖回退。 |
| 混改编译优化制造收益 | 仅 allocator C 的 -O3；Rust 应用参数在两组保持一致，保留 System 同源码对照及失败原始数据。 |
| 频繁全量回归影响开发 | 定向编译/分配/单路径验证在前，合并冻结后一次 CI/双架构/QEMU/KVM，失败仅按影响补测。 |

实施前已确认两个源包摘要；Rust 1.94.1 与两个 musl target 已安装，x64 musl-gcc 可用。引入 C allocator 后 ARM64 首次需要 C sysroot/编译器，必须在项目构建入口补齐并证明，不能沿用纯 Rust 时只有 rust-lld 的设置来声称可构建。

首轮实现复核：x64 allocator 的 4 组堆归属/对齐/扩容/跨线程测试通过；aarch64 编译发现宿主 Clang 只包含 x86 后端，补充网络隔离的 Clang 14 编译容器后构建通过。Cortex-A72 无网卡 QEMU 中 4 组测试与实际 C 30302/secure=4 身份通过；首轮 initrd BusyBox 缺执行权限失败保留。真实 musl Linux agent 的 22 项测试在沙箱外通过，最初 7 个受沙箱 socket/进程权限限制的失败保留。参考 executor 原有 poweroff 只有 x64 实现，已按固定 OSv 的 PSCI SYSTEM_OFF/HVC 接口补齐 aarch64 编译路径；该特权分支不作为 ARM64 OSv 运行/关机已通过的证据。

性能对照后续实施前复核：首轮同配置 ABBA 三轮、每项每分配器 48 个批次表明，混合分配和跨线程释放明显改善，小块循环在 secure=4 下回退约 4.2 倍。保留全部三项数据，性能门禁保持未通过。下一步仅在共享 allocator 基准中增加显式普通模式对照，正式两个 guest 的 mimalloc 特性继续强制 secure，默认行为不变；分配器身份明确记录安全级别，静态构建门禁用不同编译标识区分普通基准与正式 hardened guest。用同一源码/编译器比较 System、普通 mimalloc、secure mimalloc，确定回退来源后再评估真实任务，不凭单项快的结果替换策略。

发布集成实施前复核：发布必须同时绑定实际 agent、静态链接输入、编译 flags、源锁和构建来源，拒绝用新 Cargo 元数据给旧 System agent 补贴 mimalloc 标签。构建产物检查核对两个 ELF 的摘要、架构和 hardened 标识、实际 C 编译参数及源码摘要；rootfs 中的 agent 继续逐字比较。SBOM 将 Rust 包、实际 C 3.3.2 与静态链接输入区分，附许可证和来源文件。OSv profile 禁止这些 Linux allocator 参数，避免错误声明 OSv 内核 allocator 已替换。负向验证必须覆盖普通/System 对照、错架构及被改动的来源/产物。

发布首轮的逐字比较成功拦截了两个架构的 agent 差异：上游 options.c 的版本诊断含 __DATE__/__TIME__，切换 CC debug 环境导致重新编译，产生相同源码的不同字节。修复前复核：C wrapper 固定 SOURCE_DATE_EPOCH=0，并显式传入网络隔离的 ARM 编译容器，固定的是版本诊断构建时间，不伪造运行时间；rootfs 可直接消费验证过的资产目录，继续双向摘要/字节绑定。补做双架构构建、产物门禁及打包；不因构建可重复性修复再次运行无关整套 CI。

2026-11-01 复核：实际预处理探针发现 Clang 20 采用 SOURCE_DATE_EPOCH，而 ARM 容器 Clang 14 仍展开为当前时间。增加明确的 __DATE__/__TIME__ 编译宏，两个后端统一；构建来源必须附实际预处理输出，门禁逐字核验，不能只检查环境变量。rc45 双架构包与 ARM QEMU 29 组通过记录保留，进一步固化日期后的产物使用新候选编号并补验影响路径。
