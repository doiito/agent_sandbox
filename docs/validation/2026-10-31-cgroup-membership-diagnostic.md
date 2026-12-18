# 2026-10-31：cgroup 归属接口对照

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据[ADR-0035诊断扩展](../adr/0035-startup-measurement-evidence.md)与[实施前自评审](../reviews/2026-10-31-cgroup-membership-diagnostic.md)，本轮只新增内核接口测量工具，应用仍为已验收rc40，不重编译或重复完整功能矩阵。启动工具[5项定向测试]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/tools-tests-v2.log`）通过，已加入后续CI。

## 设计与实际执行

在指定服务器validation-host持全局flock、新建独占父节点，将自己创建的固定sleep型Python进程放入受限domain叶。对同一PID交替读取原 `/proc/PID/cgroup` 和预期叶节点 `cgroup.type`+`cgroup.procs`，每对前后检查PID start ticks及精确归属。按A1(无本脚本变更)-B1(有界创建/回收)-B2-A2，各1024对，每对间隔2ms；A阶段仍可能受宿主其他活动影响，不称绝对无cgroup变更。

压力worker独立进程，每次仅创建一个128MiB上限/禁swap的临时cgroup，触碰32MiB自有进程内存，确认退出后删除；频率≤10/s，最多64轮/10s，整批45s、外层60s看门狗。实际B1/B2各41轮，均由测量结束的stdin EOF停止，未触碰上限。只在本父节点启用已可用控制器，不写根控制器或宿主swap/CPU策略。

首轮v1使用≤20次/s，A1/B1完成、B2只完成933对时worker达64轮上限，整批正确失败并清理。[失败归档]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/attempt1-failed.tar.gz`）、[原报告]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/attempt1-failed/results/report.json`）及[source v1]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/source/sha256.json`）保留。v2只降低压力频率、增加worker结束原因留存，1024对/阶段、资源/时间硬界不变；新根完成整批，未追认首轮通过。

## 完整结果

[原报告]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/attempt2-complete/results/report.json`）、[4096对原始JSONL]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/attempt2-complete/results/samples.jsonl`）、[独立重算]（历史附件已缺失，原路径：`../../results/2026-10-31-cgroup-membership/summary.json`）绑定脚本、支持库、原始文件与归档摘要；所有尝试成功，顺序/样本数/PID代次一致。

| 阶段 | 原接口p99 / max（ms） | type+成员p99 / max（ms） | >10ms：原 / 成员 |
|---|---:|---:|---:|
| A1 | 0.134 / 45.593 | 0.210 / 0.291 | 4 / 0 |
| B1 | 36.614 / 49.142 | 0.220 / 0.628 | 35 / 0 |
| B2 | 38.099 / 53.767 | 0.221 / 0.611 | 32 / 0 |
| A2 | 0.124 / 42.150 | 0.203 / 0.594 | 5 / 0 |

合计原接口76次>10ms，成员接口0次；原接口中位数约0.09ms，新接口约0.15–0.17ms，后者读取两份文件。新接口没有更好的中位数，优势是本批未出现同级长尾。该实验不使用strace，说明慢read可在普通读取中复现；没有VM/API工作负载，不能代替完整启动时延和生产性能门禁。

Linux stable [v6.1.159源码](https://github.com/gregkh/linux/blob/v6.1.159/kernel/cgroup/cgroup.c#L5902)显示原读取取得cgroup_lock；成员迭代路径不同。结果与全局层级竞争假设一致，但没有直接观测所有锁持有者或Debian所有补丁，不能声称解释了每一条启动慢样本。普通domain、PID重复及threaded根聚合语义见[内核文档](https://docs.kernel.org/admin-guide/cgroup-v2.html)；成员列表必须结合确切类型/代次等校验。

两个诊断父cgroup均已删除、自有进程均退出；报告保留失败与清理状态。实际运行依赖没有变化，工具和证据保存在项目目录。下一步按[ADR-0037](../adr/0037-direct-cgroup-membership-verification.md)设计更严格的实时归属验证，经自评审、定向测试和新候选完整CI/双架构/KVM回归后再测总启动；正式2/5/10ms与其他生产门禁继续开放。
