# rc71 Linux 代码模板与离线包验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

代码专项已通过；rc71 整体验收因旧交互 stdin 回归失败，不能替换 rc70 验收基线。后续[rc74](2026-11-06-code-template-rc74.md)已依据[ADR-0077](../adr/0077-supervisor-pipe-ownership.md)修复并完成同包验收，rc71自身的失败记录保留。K8s 依用户要求[暂缓](../adr/0076-defer-kubernetes.md)。

两架构使用项目内封存的解释器/ELF 闭包，生成独立 `linux-code` v5 只读 ext4，完整提取并核对文件、模式、链接和依赖。Rust guest 使用静态 musl/mimalloc；glibc Python/Node 不宣称使用 mimalloc。代码模板默认 1024 MiB、1 vCPU，Python 预热；盘大小 640 MiB 与 VM 内存分别配置。

| 项目 | 证据与结果 |
| --- | --- |
| 完整 CI | [receipt]（历史附件已缺失，原路径：`../../results/2026-11-06-linux-code-images/ci-receipt.json`），439 项冻结输入未变；Python77、Node60及TypeScript、Go/race/vet、Rust/clippy/musl与进程协议检查通过 |
| 内层签名/BOM | [5 个模板配置]（历史附件已缺失，原路径：`../../results/2026-11-06-linux-code-images/artifact-verification-receipt.json`）通过签名、镜像摘要与固定官方 CycloneDX schema 检查 |
| ARM 离线包 | [无 NIC QEMU 48组]（历史附件已缺失，原路径：`../../results/2026-11-06-linux-code-images/arm64-qemu-receipt.json`）通过；安装夹具 6144MiB，用于包和解包副本，不是产品内存或 ARM KVM 证明 |
| 共享 guest | [此前各16组代码服务验证]（历史附件已缺失，原路径：`../../results/2026-11-06-linux-code-images/guest-functional-binding.json`）的全部输入/运行时摘要一致；该阶段使用 Unix 注入，不等于 vsock |
| x64 代码 KVM | [冷/warm 同包工作流]（历史附件已缺失，原路径：`../../results/2026-11-06-linux-code-images/kvm-r2/kvm-receipt-r2.json`）通过；每路径 Python33、Node32、MCP25，合计180项，真实 API→launcher→Firecracker→代码 vsock→解释器 |
| 默认 shell 回归 | API 27项、session26项及14个VM的基础隔离/资源与清理检查通过；Python旧SDK在目标提前关闭stdin时仍收到成功ACK，阻止候选验收 |

代码专项包括 Python/NumPy/pandas、JS、TS、持久状态、富结果0/false/精确整数、用户异常、上下文隔离/代次/删除、取消占位与不重放、同步命令期间独立代码/owner查询、超时终止确认。MCP两版协议均验证了断开后原执行仍可查询、显式取消及上下文移除后保留终态日志。cold/warm 使用同一包，两个夹具均已回收服务、VM和凭据，并删除已验证的安装副本。

固定 E2B 方法表仍34项、要求28项；五项代码操作的10份双语言报告已依据真实cold/warm结果归档，[审计]（历史附件已缺失，原路径：`../../results/2026-11-06-linux-code-images/e2b-audit.json`）历史行为证据达到28/34。该计数不能覆盖本轮 stdin 回归，也不是当前候选整体通过的证明。采用项目适配层及原生Client，未宣称未经修改的官方SDK兼容。

| 架构 | 测试签名包 SHA-256 |
| --- | --- |
| amd64 | `4b193afa74f4e104bf8b39be267a7ae3d8e7c54311542b33359313fe8c9df3da` |
| arm64 | `613db9a7aaa2635cad8019d17c8ca2c4888864298079c951b05dd7b041514afb` |

完整载荷见[候选记录]（历史附件已缺失，原路径：`../../results/2026-11-06-linux-code-images/candidate-receipt.json`），原始[代码KVM日志]（历史附件已缺失，原路径：`../../results/2026-11-06-linux-code-images/kvm-r2.log`）、[默认回归失败日志]（历史附件已缺失，原路径：`../../results/2026-11-06-linux-code-images/regression-failed.log`）。启动性能、64MiB、正式签名/来源、宿主生产基线和有效域名证书仍未通过；原40项需求保留。
