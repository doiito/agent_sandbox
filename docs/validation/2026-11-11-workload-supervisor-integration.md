# 独立监督程序接线与双架构功能验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按照 [ADR-0090](../adr/0090-separate-workload-supervisor.md) 和[自评审](../reviews/2026-11-11-separate-workload-supervisor.md)，正式父进程改为固定调用 `/sbin/osv-workload-supervisor`。guest 就绪前检查该路径为 root 所有、可执行且没有组/其他用户写权限、setuid/setgid 或符号链接。新程序调用既有共享 dispatcher，原 CONTROL/GROUP/语言 FD、PID、cgroup/subreaper、超时、取消及回收语义保持。PID1 继续使用固定 C 3.3.2 secure=4 的 mimalloc，短生命周期 helper 显式使用 System。

实际 x64 与 ARM64 无 NIC QEMU 各完成 5 套通过夹具，包括基础监督、正式 agent 管线、helper 异常后的真实 VM 重启、解释器及真实代码上下文。每架构有 71 组功能检查和 1 次崩溃重启检查。10 套通过夹具中实际执行的 helper 均逐字匹配新构建 bundle，源输入、日志和程序摘要已独立核对。 [验收汇总]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/integration-acceptance.json`） · [原始 VM 证据]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/vm-evidence`）

| 每架构路径 | 功能组数 | 覆盖 |
| --- | --- | --- |
| 基础监督 | 13 | 就绪/缺失/权限/链接拒绝、root/PID1 与普通用户私有入口、真实 PID/退出码、stdin/输出关闭、并发隔离、setsid 后代回收、取消与 VM 禁用 |
| 正式 agent 管线 | 6 | 实际命令与流式处理、超时、取消及清理 |
| helper 异常 | 1 次 VM 重启 | 定向杀死独立 root helper，确认原 fatal 路径与真实重启标记 |
| 解释器 | 17 | Python/科学库、JavaScript/TypeScript、状态、环境、异步、结果预算、CPU/await 中断与复用 |
| 代码上下文 | 35 | 三语言持久状态、事件与输出归属、后台任务、取消、重启、限额、生命周期和全部自有进程/cgroup 回收 |

首轮两份解释器夹具均在 JavaScript await 中断处失败，原日志和源码快照保留。核对发现旧 kernel 验证器直接发送进程 SIGINT，而当前 Node kernel 与正式 actor 使用执行编号中断帧和 ACK，并仅对同步 evaluating 状态保留延迟 SIGINT 后备。按自评审先修正验证器，再以独立 r2 夹具补验两条失败路径，正式 Node/actor 的中断实现未改动。新验证保留错误/完成/复用断言，并检查异步中断 ACK。已通过的基础、管线和崩溃夹具未重复执行。

## 构建与发布接线

双架构 musl bundle 升为 `osv-musl-guest-build/v2`，分别绑定 agent/executor 的 mimalloc 与 helper 的 System 身份、实际 ELF、静态 C 库、链接映射和源码。新基础镜像、遗留 Docker 配方、代码镜像及 QEMU initrd 均接入固定 helper。离线发布准备从实际 ext4 提取 helper 并逐字匹配已核验 bundle；代码镜像使用 v2 来源，完整文件清单另与 helper、基础镜像和 bundle 来源绑定。SBOM 声明独立 helper 的 System 静态身份，并拒绝缺失、身份错误和摘要不匹配的 v2 输入。

x64/ARM64 产物正反向门禁分别通过 16/14 项，覆盖实际静态产物、错误架构、System/普通 agent 拒绝、篡改 C 库/来源、helper 缺失/篡改/错误分配器、错误链接映射及把 mimalloc agent 当作 System helper。SBOM 语义检查通过 v1 历史输入和 v2 helper 身份/摘要/遗漏拒绝。完整 CI 已接入 helper 链接映射、静态身份与四项私有入口拒绝检查，尚未执行新运行时的一轮完整 CI。 [x64 门禁]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/artifact-gates-amd64.json`） · [ARM64 门禁]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/artifact-gates-arm64.json`） · [SBOM 检查]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/sbom-checks.log`）

新 bundle 位于 `assets/allocators/mimalloc/artifacts/rc83/linux-{amd64,arm64}`，基础镜像位于 `assets/offline/candidates/rc83/`，包含既有 guest 推理 SDK 的 Python/Node/TypeScript 镜像位于 `assets/runtimes/linux-code/images/rc83/`。两架构镜像构建后均独立提取完整 ext4、比较文件清单并核验 ELF 闭包。它们为待验收资产，当前有效离线包与功能基线仍为 rc82。

## 下一步性能验收

已从同一隔离源码目录和同一编译缓存构建 combined/standalone 两份 x64 agent，固定 PID1 mimalloc secure=4、编译器、优化、C 链接库和 ISA。逐项比较只有 `linux-guest/src/workload.rs` 中的 SUPERVISOR_PATH 常量不同，两个实际 C 库摘要相同。源码归档、编译命令及实际 ELF 保存在项目比较资产中，正式工作树未因对照构建切回旧路径。 [比较构建收据]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/comparison-agent-build.json`）

后续签名参考分别标明实际 PID1 allocator 与监督布局，使用 rc82 宿主程序、正常 mTLS SDK 和相同限额进行真实四操作 ABBA，并单列 fresh VM 首条工作负载。当前尚未执行该批实际 API 对照，不认定性能收益。收益得到支持并冻结候选后，再执行一次完整 CI、双架构离线包、ARM QEMU 和指定 x64 KVM 功能/性能回归。完整 2/5/10 ms 启动 SLO、其余原始要求和正式发布继续开放。

参考选择工具已支持 v2 布局身份，继续保留 v1 分配器对照。13 项定向检查通过，包含两种合法布局、实际 PID1/监督 allocator 区分、错标签/路径、缺失或篡改 helper、来源不一致拒绝及原多模板公钥回归。签名仍由正常 launcher 验证，实际 API 任务尚未提交。 [定向检查]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/reference-fixture-tests.log`）

12 个已结束的 QEMU 夹具含上述 10 次通过及 2 次已诊断失败。必要程序已按内容归档，运行库逐项匹配保留资产；292 个宿主进程的 FD/映射/挂载检查无引用、无权限遗漏后，回收 24 处展开文件系统和 initrd 副本、41979 个文件。扣除保留证据后估算净释放 4,852,789,248 字节，约 4.52 GiB，属于本轮创建的测试副本。实际库、固定来源、当前镜像和原始失败/通过结果继续保留。 [回收收据]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/vm-retirement/receipt.json`） · [阶段最终复核]（历史附件已缺失，原路径：`../../results/2026-11-11-workload-supervisor/integration-final-verification.json`）
