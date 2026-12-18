# 2026-10-31：rc42 实时 cgroup 成员验证与回归

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

[ADR-0037](../adr/0037-direct-cgroup-membership-verification.md)和[实施前自评审](../reviews/2026-10-31-direct-cgroup-membership.md)已完成修订实现及本轮功能验收。pristine检查固定预期cgroup v2目录，前后类型须为domain，完整成员列表必须包含原VMM PID；其他成员仅接受内核stat证明PF_KTHREAD的worker。未知读取、额外用户进程、伪造名称、threaded聚合、非法/截断/超界数据均拒绝。原PID代次/活状态、lease/租户、签名、寿命、精确prepare ACK、持久化、清理确认和预算保留不变。

这解决[rc41失败](2026-10-31-direct-cgroup-membership-rc41.md)中错误排斥合法KVM worker的问题；worker继续纳入原CPU/内存/pids预算及销毁，不因UID0或名称而被跳过。rc41制品、源码、CI/QEMU和实机失败全部保留，未改写成通过。

## 候选与绑定

| 制品 | SHA-256 |
|---|---|
| [x64离线包]（历史附件已缺失，原路径：`../../dist/osv-sandbox-2026.10.31-rc42-linux-amd64.test-signed.tar`） | `ab6d19f3421e2d0bf9047af1ff2cb68a60a38c74d2ea46ef447c8f538043c7b3` |
| [aarch64离线包]（历史附件已缺失，原路径：`../../dist/osv-sandbox-2026.10.31-rc42-linux-arm64.test-signed.tar`） | `e8c0c8fe939582838bba4d771c1a7cbfe9531db945c7516fc414d205e0c69d41` |
| OSv manifest | `89e26b062669aa9e6a85f645df93195600673064e2ece6e0f76b0504c0b2480c` |
| OSv诊断harness | `31d8e537f1d5fc3493c36901da247d43695e65459a8a752b21479012f51ef25d` |

[完整本地CI]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/ci-rc42.log`）退出0，包括Go test/vet/race、Rust test/clippy、C协议sanitizer、SDK/发布安全负例及33项启动诊断工具测试。新Go组覆盖内核worker判别、伪造comm、缺VMM/额外用户进程、类型变化/ENODEV、读界限、目录固定/符号链接和错误读取无FD泄漏。[ARM64无网卡QEMU]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/arm64-qemu-rc42-final.log`）28/28，包括真实包验签/安装、包内SDK、mkfs库闭包、guest协议和宿主边界；ARM64 KVM按用户范围免验。

[源码快照]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-source-binding.json`）保存403文件及资产摘要；[独立验收绑定]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/acceptance-metadata-rc42.json`）核对152个运行相关源码/资产、实际API/launcher/manifest/SDK、配置、脚本、原始结果及CI/QEMU摘要。[x64]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc41-rc42-amd64-comparison.json`）/[ARM64]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc41-rc42-arm64-comparison.json`）已验签比较确认guest/kernel/VMM/SDK/库未变。运行依赖继续位于项目assets，无新增第三方运行库。

## 实际内核与完整应用验收

修订先通过[八项真实内核断言]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/kernel-source-v2/kernel-test-report.json`）：空节点、外组、普通后代、threaded根聚合、未回收zombie和额外用户进程均拒绝，正确直接成员可接受。随后同一修订Go程序在[两个真实ready Firecracker及两个合法内核worker]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/kernel-source-v2/vm-verification/results/member-observation.json`）上通过直接函数正例。[证明绑定]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/kernel-proof-binding-rc42.json`）核对这些程序源码与rc42构建源码一致。sleep子进程正例没有被用来替代KVM worker模型。

指定服务器validation-host使用全局flock串行、无外网路由夹具验收：

- [Linux warm池]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-linux-warm/results/warm-pool.json`） **29/29**，覆盖job/session、预启动ID、绑定/输入隔离、取消/TTL/死亡、补池故障、owner/崩溃/对账及清理。
- [OSv共用池]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-osv-functional/results/osv-warm-pool.json`） **25/25**，[原冷路径]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/osv-cross-process-rc42.json`） **33/33**；OSv仍为产品生产准入前诊断。
- 同安装包[Python]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-base/results/python-sdk.json`）/[Node]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-base/results/node-sdk.json`） SDK、[job API]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-base/results/api-e2e.json`） **28/28**、[session API]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-base/results/session-api.json`） **26/26**、[14台VMM宿主检查]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-base/results/host-inspection.json`）、[owner停止]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-base/results/vm-owner-shutdown.json`）和[launcher崩溃]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-base/results/launcher-crash.json`）通过。

不是每次工具修改都重跑全矩阵：接口诊断只做5项工具测试；rc41运行时候选一次完整CI/双架构后在实机失败即停止后续批次；修订先做真实正反例，再对rc42一次完整CI/双架构/E2E。未修改guest资产，不重建不变guest。

## 无跟踪启动诊断

每后端5次warmup+128次正式任务全部成功，无cold miss/拒绝/超时。逐条重算七阶段总和、JSONL摘要、job/VM唯一性及预启动代次/UID/GID/seccomp/cgroup/TracerPid=0。[Linux原始报告]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-linux-warm/results/phases/report.json`）、[OSv报告]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/rc42-osv-phases/results/startup/report.json`）、[独立重算]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/phase-summary.json`）及[Linux]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/linux-phases.csv`）/[OSv]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/osv-phases.csv`） CSV保留。

| 毫秒 | Linux p50 / p95 / p99 / max | OSv p50 / p95 / p99 / max |
|---|---:|---:|
| 完整启动 | 4.539 / 5.437 / 6.341 / 17.079 | 3.705 / 4.738 / 5.347 / 13.909 |
| readiness | 0.335 / 0.399 / 0.627 / 0.756 | 0.336 / 0.476 / 0.657 / 2.158 |
| preparation | 1.355 / 1.670 / 1.815 / 2.074 | 0.682 / 0.907 / 0.972 / 0.998 |

两后端均无readiness>10ms；rc40分别有5次/1次。本批Linux总启动p99较rc40的37.494ms降低到6.341ms，但p50从4.145ms增加到4.539ms；OSv p50从3.511增加到3.705ms，p99从4.970增加到5.347ms。新增类型/worker核对有成本，宿主共享调度噪声也存在；没有交错控制的rc40/42 A-B-A，不能完整归因或宣称所有分位数更快。

两后端各有1次完整启动>10ms。Linux最慢17.079ms中admission占12.210ms；OSv最慢13.909ms中selection/ownership分别4.421/6.705ms。剩余成本集中到准入、选择/持久提交和原子prepare等阶段；下一步须分离具体持久化、检查和调度成本，不据单个阶段名字认定磁盘或锁根因。总启动口径和所有fsync不变；阶段分位数不能相加。128次仍是定位批次，不替代1000合格样本或生产宿主基线。

## 门禁与清理

[启动强制门禁]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/startup-gates-rc42.json`）退出1、target_met=false，完整2/5/10ms目标及cold/snapshot、安全/长稳门禁未通过。未登记诊断数据为正式证据。固定E2B显式适配层[10/34]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/e2b-matrix-rc42.json`），索引更新到rc42，原rc40索引/20份报告备份，28/34目标仍未达到。

[主夹具清理]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/final-cleanup.log`）核对四份应用夹具及相关jail UID零残留；[扩展核对]（历史附件已缺失，原路径：`../../results/2026-10-31-direct-cgroup-membership/final-extended-cleanup-rc42.json`）确认十一份应用/失败/诊断夹具无VM目录、cgroup、临时凭据或units，并确认此前观察的四个VMM及四个内核worker原PID代次均已退役。首轮接口实验失败和rc41失败均保留。

当前仍为测试签名dirty-test候选。服务器swap/CPU/NUMA基线、OSv产品生产准入、正式密钥/发布切换、完整性能与安全/长稳尚待完成；测试CA不替代已过期域名证书，域名TLS按用户要求延期。本记录不表示整个项目或生产发行完成。
