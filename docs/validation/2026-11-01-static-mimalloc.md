# 静态 mimalloc 的双架构离线构建与验证

[ADR-0039](../adr/0039-static-mimalloc-musl-guests.md)及[实施前复核](../reviews/2026-10-31-static-mimalloc.md)对应 BUILD-01。当前为测试签名候选，不关闭生产与性能门禁。

## 实现边界

两个真实 musl Rust guest 使用静态全局 MiMalloc，入口强制引用并校验实际 C 30302。wrapper/sys 固定为 0.1.52/0.1.49；C 3.3.2，secure=4、no_thp、C -O3，Rust 应用仍 opt-level=z。C malloc/free、Go 堆与 OSv 内核堆保持配对。该修改不能证明 Python/NumPy 或 OSv 内核已采用 mimalloc。

源归档、完整 Cargo vendor、musl 1.2.5 编译头文件、双架构 sysroot、静态链接输入、许可证和 guest 产物都在项目 assets。头文件版本不冒充 Rust 静态 libc 版本，实际 Rust target libc.a 摘要单独记录。目标离线安装不下载、不编译、不要求共享 mimalloc。具体构建入口与参数见项目 assets/allocators/mimalloc/README.md。

## 构建与功能证据

一次合并完整 CI 通过：Go test/vet/race、SDK、发布签名和 OSv/Linux SBOM 语义，Rust test/clippy、两个 x64 musl guest，实际 allocator 4 项和实际 musl agent 22 项（另 1 项真实挂载测试按既有条件忽略）。源包与三个 Cargo.lock 校验，旧 Linux guest 14 个包版本未更新。ARM 首轮失败是宿主 Clang 只有 x86 后端，使用网络隔离的 Clang 14 构建容器后通过；原始失败保留。

发布逐字检查拦截了 agent 两次构建的时间文本差异。Clang 20 支持 SOURCE_DATE_EPOCH，而 Clang 14 的实测仍使用当前时间，现两个 wrapper 都明确固定日期宏，并把实际预处理结果写入来源。rc46 两个后端均展开为 Jan 1 1970 / 00:00:00；按原先触发差异的绝对 manifest 路径、关闭 CC debug 的方式重编，两个 agent 均逐字相同。该修复不等于 ext4 UUID/时间等整个镜像已完全可重复。只补验受影响的构建、产物、双架构打包和功能，没有再次运行无关整套 CI。

最终 rc46 x64 的 allocator 4 项、实际 musl agent 22 项通过。ARM64 Cortex-A72 无网卡 QEMU 对真实 rc46 离线包完成 29 组检查，包括验签/安装、包内 mkfs、SDK 摘要、容量/所有权/会话/warm pool/cgroup/管道协议/文件约束和 allocator 的 4 项实际分配测试。ARM64 KVM 按用户范围免验；此结果也不代表 ARM64 OSv 语言模板或参考 executor 的特权 PSCI 关机分支已验收。

发布来源负向验证 9 项通过，覆盖有效候选、错架构、System/普通 mimalloc、改动二进制/安全级别/编译日期/链接库/源码摘要；改动后重算 SHA256SUMS 也无法绕过来源检查。Linux SBOM 区分 Cargo wrapper/sys 与实际 C 3.3.2 静态库，记录真实链接输入摘要，拒绝过期链接输入来源；OSv profile 拒绝 Linux allocator 参数。

106 的 rc46 实际 x64 包在 PrivateNetwork 夹具验签安装，真实 KVM warm 池 29 项通过，包括一次性领取、跨租户/租期、失效剔除、断连回收、launcher 优雅停止与崩溃恢复。会话 API 首次在 warm 夹具上运行，最终零残留断言将池中两台待命 VM 算为残留而失败；保留完整结果，完整停止池后使用无预热池的独立夹具复验，未改动原断言。该结果仍不作为正式性能或生产宿主已达标的证据。

无预热池夹具复验通过：实际 API 28 项和 14 台 VMM 的身份、seccomp、capability、CPU/内存/pids/IO/cgroup 观察通过，结束时任务目录、cgroup 和进程为空；会话 API 26 项全部通过，包括跨租户不可见、同 VM 文件状态、退出码、租期、断连和最终零残留。

最终两个 rc46 夹具的服务、VM UID 进程、任务目录、cgroup 及临时 TLS/auth/secrets 均已清理，逐文件核对两份实际安装内容与本地同一 rc46 包一致。KVM 最终归档 SHA-256 `089629723e787c2a8eb1d3d657a5392d955efd8674755aff92b2571fd68b925a`；功能验收回执为项目 results/2026-10-31-mimalloc/rc46-acceptance.json，其中 production_validated 与 performance_gate_evidence 均为 false。会话首次错误夹具的失败报告仍在归档内。

## 性能对照

同源码三种模式交替 ABCCBA 三轮，每项每模式 48 个样本；每样本 32,768 次操作，进程内先预热四批。下表为本机诊断 p50，单位 ms：

| 工作负载 | musl System | 普通 mimalloc | secure=4 mimalloc |
|---|---:|---:|---:|
| 小块循环 | 1.393 | 2.367 | 6.100 |
| 混合分配 | 7.378 | 0.634 | 1.428 |
| 跨线程释放 | 163.060 | 21.963 | 18.915 |

当前正式安全配置在混合分配、跨线程释放约快 5.17/8.62 倍，小块循环约慢 4.38 倍；普通模式也比 System 小块循环慢约 1.70 倍，不能将全部回退归因于 secure。混合场景的 secure 峰值 RSS 4,312KiB，System 1,392KiB，有明显内存代价。保留所有结果，正式配置仍强制 secure；不能只挑快的两项宣称全面加速。真实任务同配置 A/B、API p99、资源预算、合格宿主和 warm 2/5/10ms 门禁仍待完成。

## 制品与开放项

测试签名离线包位于项目 dist：

- osv-sandbox-2026.11.01-rc46-linux-amd64.test-signed.tar：`d744e88d9a6cc5af842e7c063ce67eeee9d26547dccc23cacd1e7d88678a0424`。
- osv-sandbox-2026.11.01-rc46-linux-arm64.test-signed.tar：`5d0eea90054d450b9c5c7c97dad259411d205b34999534f2715d95f0a9494bcb`。

原始证据在项目 results/2026-10-31-mimalloc/，包括 rc45 首轮比较失败、Clang 日期探针、rc46 编译/源码/功能/QEMU/发布记录。旧 rc42/rc44 和失败候选均未覆盖。正式签名、生产域名 TLS、宿主基线、完整性能/长稳与独立安全评估仍开放。Python 标准流 EBADF 的独立诊断详见[语言模板验证](2026-10-31-python-science-template.md)，未计为 Python 兼容通过。
