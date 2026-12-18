# Linux 空输入预封存定向验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

用户随后将目标改为p99≤15ms并要求先发布。实验已[归档并恢复原两文件]（历史附件已缺失，原路径：`../../results/2026-11-17-empty-input-preseal/release-first-rollback/receipt.json`），没有启动其真机/API对照；以下为保留的实验资格，不是当前发布实现。

[ADR-0127](../adr/0127-empty-input-preseal.md)及[实施前自评审](../reviews/2026-11-17-empty-input-preseal.md)之后，实现仅修改`linux-guest/src/main.rs`和`pristine.rs`。pristine在ready前设置空输入0555并封存；空输入prepare仍检查空目录、绑定/TTL、实际挂载保护标志及权限，复用封存状态。有输入时保留保护标志解除只读，沿原写入和0444/0555权限路径重新封存后才ACK；写入失败恢复只读并保持Poisoned/Poweroff。legacy路径、功能、池资源、配额、等待和计时契约保持。

[本地资格收据]（历史附件已缺失，原路径：`../../results/2026-11-17-empty-input-preseal/r1/local-qualification.json`）通过：完整受影响agent普通检查68项成功、8项忽略；沙箱中Unix socket/进程权限导致的原失败日志保留，宿主同组普通检查通过。两个需要真实挂载的ignored检查均已在实际无NIC QEMU中执行，两架构各5项普通pristine检查及2项真实挂载检查通过。没有把忽略计作通过。

真实控制覆盖预封存后非空输入写入/只读内容校验；子进程由seccomp拒绝mount，先证实拒绝生效后空输入prepare仍成功，证明这条路径无需remount；有效输入在4KiB tmpfs写入64KiB而失败时，实际恢复只读且没有Prepared绑定，状态终止。x64使用项目发布内核；ARM首轮使用发布microvm内核没有有效串口验收输出，保持失败，随后仅用同一测试ELF及项目已有ARM QEMU内核补未通过的ARM组，x64成功组未重跑。ARM验证仍无网卡，KVM豁免保持。

[实际发布ELF构建]（历史附件已缺失，原路径：`../../results/2026-11-17-empty-input-preseal/r1/release-programs/receipt.json`）两架构通过，均为musl静态agent，mimalloc C3.3.2/secure4及实际`libmimalloc.a`、头文件/源码锁、编译溯源和许可留在项目`assets/allocators/mimalloc/artifacts/empty-input-preseal-r1/`。`/tmp/osv-empty-input-cargo`仅为可删除的编译/测试缓存；新实际程序和必要库不依赖它。普通GNU测试不作为musl allocator验证；musl测试ELF另有静态/版本检查和实际QEMU执行记录。尚未证明整个工作负载的mimalloc性能收益。

随后[四个实际镜像]（历史附件已缺失，原路径：`../../results/2026-11-17-empty-input-preseal/r1/images/assets-receipt.json`）构建及ext4/完整ELF闭包核对通过：双架构shell各64MiB、Python/Node code各640MiB，保留全部现有功能及推理SDK。实际镜像分别留在项目`assets/offline/candidates/empty-input-preseal-r1/`和`assets/runtimes/linux-code/images/empty-input-preseal-r1/`。旧rc92签名包、stage及有效基线保留。

当前实验产品身份为`e592674cd2bfbbc8e34d4df6141f332e11c373aec2a5b6d5257f0a9ba564591e`、1355项；除了上述两文件，其余原完整CI输入的产品部分逐项相同。原两文件在`build/validation/empty-input-preseal-r1/baseline/`保留，可精确恢复。完整新候选CI/离线包、真实guest/API功能控制和性能对照尚未完成；不把上述目标层的成功扩展成整体候选接受。

下一步为签名实验镜像的实际guest/绑定/只读输入与故障控制，合格后只执行预定一次A/B/B/A及供给/HTTP观察。采样不降低原门槛、不重放成功业务；没有收益则恢复原实现。原rc92正式Linux warm p99=14.245ms仍失败，当前不发布，原40项及其余未完成范围保持。
