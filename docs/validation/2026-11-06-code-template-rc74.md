# rc74 代码模板与监督清理验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

当前功能验收基线推进至 rc74。它包含双架构 Linux 代码模板、宿主 API、Python/Node SDK、MCP，以及 stdin 端点所有权、执行观察超时和监督完成后 reset 竞态的修复。原有功能和性能要求继续跟踪；这是测试签名候选，尚未正式发布。按[发布准则](../adr/0049-functional-delivery-and-baseline-security.md)，功能、既定性能及一般安全基线合格后发布，增强安全审计不作为前置。[K8s 暂缓](../adr/0076-defer-kubernetes.md)。

| 检查 | 结果与证据 |
| --- | --- |
| 双架构实际 guest | [70组QEMU]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/targeted-receipt.json`）：每架构普通监督12、生产命令处理7、代码服务16；包含连续32次拒绝cwd后复用、stdin关闭、EOF、取消、早死及解释器通道 |
| 新 guest 与镜像 | [实际 helper 摘要绑定]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/guest-functional-binding.json`）完全一致；新 musl/mimalloc 产物和基础/代码镜像均保存在项目 assets；运行时 ELF 闭包及实际 ext4 全量核验通过 |
| 完整冻结 CI | [447项输入未变]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/ci-receipt.json`），226.788秒；Python80、Node63和TypeScript声明、Go/race/vet、Rust/clippy、静态构建及进程协议检查通过；最终KVM结束时447项仍一致 |
| 签名与清单 | [5个模板配置]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/artifact-verification-receipt.json`）的签名、镜像摘要与固定官方CycloneDX schema全部通过 |
| ARM 离线包 | [无NIC QEMU48组]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/arm64-qemu-receipt.json`），196.836秒；实际包验签、安装、SDK摘要、应用与musl/mimalloc功能通过。6144MiB为安装夹具，不是产品内存/64MiB或ARM KVM证明 |
| x64 同包 KVM | [五夹具工作流]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/kvm-r2/kvm-receipt-r2.json`）全部通过，每个已安装载荷78文件逐项核对；服务、VM、凭据和五份安装副本全部清理 |
| 默认 shell 回归 | API28/session26、14个VM基础隔离检查；Python/Node后台、E2B命令各24/25项、交互stdin各28/25项，以及MCP33项全部通过。cwd拒绝后会话继续可用，目标关闭stdin后写入被拒绝 |
| 代码 cold/warm | 每路径Python33、Node32、MCP25，共180项；真实API→launcher→Firecracker→vsock→解释器，涵盖科学库、JS/TS持久状态、结果、代次、超时、取消、断开后续查及不重放 |
| 显式模板选择 | 默认保留shell，cold/warm各10项，验证签名摘要/backend、预热cwd共享、双SDK、MCP owner能力、全局租户额度和资源返还 |
| 固定 E2B 门槛 | [28/34审计]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/e2b-audit.json`）通过，分母与28项门槛未改。五项代码操作的10份报告重新绑定rc74的真实cold/warm证据；采用项目显式适配层及原生Client，未宣称未经修改的官方SDK兼容 |

`linux-code` v5 包含项目内封存的 CPython、NumPy/pandas、Node.js、TypeScript、pip/npm 与库闭包。默认1024MiB、1 vCPU，640MiB只读磁盘单独计量；Python在VM ready前预热，warm reservation由管理员按签名模板与规格配置。Rust使用静态musl/mimalloc 3.3.2 secure=4，glibc解释器不宣称使用mimalloc。目标机安装运行无需下载语言库或安装容器。

前置失败均保留：[rc71](2026-11-06-linux-code-rc71.md)因stdin端点所有权回归暂缓，[rc73](2026-11-06-code-deadline-rc73.md)代码专项通过但默认shell清理失败。完整生产命令处理逻辑的QEMU复现了已发送Complete后控制连接reset的竞态；修复仅在有效终态后将reset视作关闭，仍要求helper正常退出、无截断数据和空cgroup。[ADR-0079](../adr/0079-terminal-supervisor-channel-reset.md)保留设计、自评审及修复前后证据。

rc74首轮默认双SDK已通过，MCP末尾因漏传检查器及其依赖失败；[首轮日志]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/osv-rc74-kvm.log`）保留。补齐验收工具后，以相同签名包和全新root运行五夹具，产品无需重编译；[最终原始日志]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/osv-rc74-r2-kvm.log`）及R2输入摘要保留。ARM首次构建的编译器来源探测受Docker socket沙箱权限限制，使用既有离线构建器复核后通过，失败输出经摘要归档后删除。

| 架构 | 测试签名包 SHA-256 |
| --- | --- |
| [amd64测试包]（未随公开源码上传，原路径：`../../dist/osv-sandbox-2026.11.06-rc74-linux-amd64.test-signed.tar`） | `777f14b73feea0e61a835c4e6366f7cd7bfcb0f1dd6cc7ed400b649f38ebb4c5` |
| [arm64测试包]（历史附件已缺失，原路径：`../../dist/osv-sandbox-2026.11.06-rc74-linux-arm64.test-signed.tar`） | `437f453ac4d8ede958a0231123867eb119f1279c842f9fd15fb47668960653e8` |

完整载荷见[候选记录]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/candidate-receipt.json`）。此前已完成的验证/阶段副本经摘要核对与归档，累计释放13,641,621,504字节，真实运行库、签名包及证据保留。服务器另清理七份已停服且载荷摘要一致的旧失败安装副本，释放8,993,816,576字节，保留原签名包与证据。验收结论在构建后更新仓库文档，已冻结包内手册不因这些结论重签。

[启动性能审计]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/rc74/startup-gates-audit.json`）仍未达到原cold/warm门槛；64MiB、长期稳定性、同配置mimalloc实际任务性能对照、其余语言/网络/gRPC/观测等需求和正式生产条件继续开放。未把本批功能通过等同于原40项完成。

[阶段汇总与证据摘要]（历史附件已缺失，原路径：`../../results/2026-11-06-supervisor-terminal-reset/phase-receipt.json`）。
