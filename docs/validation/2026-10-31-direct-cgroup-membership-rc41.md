# 2026-10-31：rc41 实时成员验证候选失败记录

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

依据[ADR-0037](../adr/0037-direct-cgroup-membership-verification.md)及[自评审](../reviews/2026-10-31-direct-cgroup-membership.md)，rc41替换pristine路径的归属读取，保留代次、租期、绑定及持久化。**该候选未通过真实KVM初始池准备，不得作为功能或性能通过证据。**

| 制品 | SHA-256 |
|---|---|
| [x64离线包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.31-rc41-linux-amd64.test-signed.tar.gz`） | `9a4d5097d70baca55412af5a02e9fa2e8021fab4f857afb8cc9ef9ac6ebb7746` |
| [aarch64离线包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.31-rc41-linux-arm64.test-signed.tar.gz`） | `bfec44efa75cdea5b8c40336a2955e5c825a43398085b6ad5153f7176eff6705` |
| OSv manifest | `92d3536e9e3f93784cfae71dd5f54fcca13fab0443f224b28c8d406cd9a91642` |
| OSv harness | `6bfca0ac9db1442f84edba6394740d9cd63e741c9c063776dc9a333ef24047ac` |

[完整本地CI]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/ci-rc41.log`）退出0，包括Go test/vet/race、SDK/发布负例、Rust/C协议及33项启动诊断工具测试。[ARM64无网卡QEMU]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/arm64-qemu-rc41.log`）28项通过；ARM64 KVM按用户范围免验。[402文件构建快照]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc41-source-binding.json`）、[x64]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc40-rc41-amd64-comparison.json`）/[ARM64]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc40-rc41-arm64-comparison.json`）已验签比较保留，guest/kernel/VMM/SDK/库未变。

真实内核sleep夹具[七个断言]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/kernel-test-report.json`）覆盖空节点、直接成员、迁移、后代、threaded聚合与zombie，未覆盖KVM实际附属内核线程。不能扩大为真实VM模型已通过。

## 实机失败

服务器validation-host独立验签后，初始Linux池反复报告成员失配；serial已显示guest ready，约30s后初池超时，API因依赖失败未启动。没有进入29项warm功能或128次性能批次，OSv/SDK/base回归没有继续。原[失败归档]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc41-warm-failed-results.tar.gz`）及[launcher日志]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc41-warm-failed/results/launcher-journal.log`）保留；归档SHA-256为`f6c2884019794cae71eaef892850c7a050deaacfcfa8624627719be71f189f83`。临时VM、cgroup、TLS/auth和units已清理，[元数据]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc41-warm-failed/results/acceptance-metadata.json`）不宣称功能通过。

初版错误地要求所有成员PID都等于VMM PID。另用已通过rc40原包在新隔离根只准备池、观察两个ready VM，未发租户任务。[原始观察]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/vm-members-observation/results/member-observation.json`）显示每组均为Firecracker+一个`kvm-nx-lpage-recovery-<VMM PID>`：后者UID0、无用户exe、stat flags=2129984（含PF_KTHREAD），二者直接属于同一个domain。前后PID代次和审计无run.admitted/pool.claimed已独立核对，夹具也已清理。

Linux [KVM worker源码](https://github.com/torvalds/linux/blob/v6.1/virt/kvm/kvm_main.c#L5655)主动把worker加入创建者cgroup；本项目原moveKVMPITThread同样将PIT线程纳入VM预算。“一台VM等于一个宿主PID”的假设不适用于本项目，不能靠sleep或ARM64 QEMU证明。

## 修订约束

仍要求预期domain直接包含原VMM PID；其他成员仅接受内核stat证明PF_KTHREAD的线程。未知读取、非法列表、额外用户进程及threaded聚合根均拒绝，不按comm名称或UID建立白名单。worker继续计入原资源预算和完整退出清理。先新增真实同组用户进程负例及真实VM的新Go验证函数正例，再冻结修订候选、执行一次完整CI/双架构/E2E与总启动测量。rc41所有候选、源码与失败证据不覆盖，正式门禁保持未通过。
