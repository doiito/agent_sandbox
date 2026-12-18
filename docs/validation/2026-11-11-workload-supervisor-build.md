# 独立监督入口的首轮静态构建

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0090](../adr/0090-separate-workload-supervisor.md) 和[实施前自评审](../reviews/2026-11-11-separate-workload-supervisor.md)，在现有 Linux Cargo 包增加 `osv-workload-supervisor`。入口显式声明 System 全局分配器，调用同一 `workload::dispatch_helper()`，未复制监督或协议逻辑。首轮构建时父进程和镜像仍使用 rc82 既有路径；随后[接线与双架构实际 VM 验证](2026-11-11-workload-supervisor-integration.md)完成，真实 API 性能对照及新候选验收继续开放。

x86_64/aarch64 均使用现有默认 mimalloc 包特性、相同 Rust 1.94.1 和项目 vendor 离线构建。两份 ELF 分别为 496176 / 429376 字节，架构正确，无 INTERP 或共享库依赖。链接映射中保留实际共享 dispatcher，未发现 mimalloc 库、runtime allocator 或 mimalloc 初始化/退出符号，按每个 ELF 确认分配边界。实际程序及来源保存在 `assets/allocators/supervisor/linux-{amd64,arm64}`。 [构建与检查收据]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/build-acceptance.json`）

40 项实际源码已逐项核对并压缩归档，构建命令、产物/源码/链接映射摘要及运行检查记录随阶段保存。x64 Cargo 编译输出保留于工具记录，ARM64 的 JSON 构建事件和日志另存于结果目录。 [构建记录与源码索引]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/build-record.json`）

x64 实际静态程序在无参数、未知参数、错误父进程辅助调用、辅助参数过量四种情况下均返回拒绝码 2，标准输出与错误为空。此检查不等于合法 PID1/FD 通道已通过，也未推断 ARM64 的实际 VM 功能已通过。下一步完成父进程固定路径选择、所有 Linux 模板/构建与 QEMU initrd 安装，再按设计执行实际监督、代码上下文和真实 API 对照。rootfs 集成、实际 VM、性能及正式发布门禁均保持未通过。
