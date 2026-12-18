# rc88补池退出修正的完整功能验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

2026-11-13，rc88支持范围的功能基线通过。按[ADR0117](../adr/0117-refill-process-exit-backoff.md)修正VMM就绪前退出被误记主动取消、遗漏失败计数与退避的问题；先在原代码用真实helper退出复现，再做修正、定向/race、完整CI及双架构/指定机回归。[功能验收凭据]（历史附件已缺失，原路径：`../../results/2026-11-13-refill-exit-candidate/functional-acceptance.json`）绑定结果，完整发布条件继续验收。

当前warm规格为 **p50≤5/p95≤9/p99≤13ms**。原[rc87四条正式路线](2026-11-13-rc87-four-route-startup.md)延迟已通过；产品变化后，新rc88四路线正式千次另验，原数据与原失败不改记。

一次canonical CI冻结2080项输入；新[程序账本]（历史附件已缺失，原路径：`../../results/2026-11-13-refill-exit-candidate/program-inputs.json`）核对1243项程序输入与单独绑定的原QEMU验证器。双架构实际签名包、SDK、静态ELF、原生gRPC契约、六个Go模块许可及SBOM均核对。guest资产和真实依赖保留项目中，复用已验证的rc87 guest，整体mimalloc收益仍未证明。

| 离线测试签名包 | 载荷数 | SHA-256 |
| --- | --- | --- |
| x64 | 90 | `02a44b5ff246f31234a2801dcae9d6e14231a7eeda523d12c2b50c9b0b49bcef` |
| aarch64 | 75 | `d9764958ef8d1fc9ff5f9fcd94fdeb9870b6a2675ad1830cff042b49d3d40afc` |

[x64非root安装/API]（历史附件已缺失，原路径：`../../results/2026-11-13-refill-exit-candidate/rc88-installed-amd64-r1/receipt.json`）通过，包括0077安装、65534用户读取契约和运行API；该本地过程使用受控launcher，实际VM证明另由指定机提供。[ARM无网卡QEMU]（历史附件已缺失，原路径：`../../results/2026-11-13-refill-exit-candidate/rc88-arm-r1/receipt.json`）61组全部通过，保留原60组，新增helper死亡/主动取消/停机/deadline归类及ready后定时器回收；ARM KVM按用户要求免做。

106上的原15套/516项及44项原生gRPC检查全部保留并通过，见[原始任务核对]（历史附件已缺失，原路径：`../../results/2026-11-13-refill-exit-candidate/rc88-kvm-packet/kvm-reconciled.json`）和[独立15目录清理]（历史附件已缺失，原路径：`../../results/2026-11-13-refill-exit-candidate/rc88-kvm-packet/host-post-kvm.json`）。前台维护专项用974项冻结Go输入构建验证器，原VM `e66497f36c0b7e198355e594` 在foreground保持6200ms后实际warm绑定及只读执行通过，InvocationID为 `b328a1bf4c5f45fa844aafc52124ab80`；不计性能样本。

新任务 `rc88-pool-faults-r1`（InvocationID `ea3ce8390d384374b4fbf40d97213e33`）原29项Linux检查与真实补池拒绝/退避/恢复通过。[独立分析]（历史附件已缺失，原路径：`../../results/2026-11-13-rc88-pool-faults/r1/verified-analysis.json`）核对90项载荷前后相同，私有pids.max=0持续1.261秒；内核拒绝记录匹配同boot、私有路径、新VM与故障时间。首次观察失败计数0→1、small剩余退避394ms；恢复后总失败计数2与两条refill_failed审计一致。原限制恢复、池回到desired后实际warm任务 `63cd20930b491575dd30ff09` 成功，独立检查646个进程无引用，确认服务/cgroup/安装副本/凭证回收。

原r2补充的[26条内核拒绝旁证]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-pool-fault-diagnosis/r1/r2-kernel-denial-confirmed.json`）证明其故障实际触发。[Linux6.1源码](https://raw.githubusercontent.com/torvalds/linux/v6.1/kernel/cgroup/pids.c)在fork所在叶级计数，父计数为0不能作为未拒绝的判断。原r2仍因计数/退避缺失保持失败，新包结果不覆盖原记录。

首次构建控制器漏改verifier路径；完整CI和已生成x64字节复用，[独立续做]（历史附件已缺失，原路径：`../../results/2026-11-13-refill-exit-candidate/candidate-r1/receipt-r2.json`）仅校验原包并完成首次ARM构建。报告导出后首版汇总仍查旧目录，修正汇总路径后复用四份原归档。六个新KVM任务各执行一次，原失败和本地验证器错误保留。

清理只移除已比对相同的两份staging和一份安装副本：255项载荷、289个宿主进程零引用/权限缺口，净回收2657206272字节，约2.47GiB，见[回收清单]（历史附件已缺失，原路径：`../../results/2026-11-13-refill-exit-candidate/retirement-copies/receipt.json`）。签名包、真实依赖和唯一证据保留；另完成[rc86历史包无损归档](2026-11-13-idle-cleanup-r5.md)，净回收约1.55GiB。

后续先补原18场景其余项，源码稳定后集中验收新包四路线正式启动延迟；验证脚本变化采用定向检查，产品变化后才做对应完整回归。资源/长稳、同任务OSv/Linux比较、整体mimalloc收益及原40项未完成要求继续跟踪，一般安全范围保持，K8s暂缓。当前没有正式发布结论。
