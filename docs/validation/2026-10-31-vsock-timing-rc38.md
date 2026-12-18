# 2026-10-31：rc38 Linux pristine vsock 分段诊断

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

继[同版 CPU 周期对照](2026-10-31-cpu-period-rc38.md)后，按 [ADR-0035](../adr/0035-startup-measurement-evidence.md)和[实施前自评审](../reviews/2026-10-31-linux-vsock-timing.md)，对新隔离夹具的两台 ready VM 连续发送有效 pristine ping。256 个正式样本和 10 次 warmup 全成功；这组条件未复现公开领取路径中的 30–40ms 长尾，不能据此宣布通信根因已排除或启动目标已达到。

## 串行边界与结果

仍使用 SHA-256=`98861714674fd52646aa6d587ac1ca55c12d39891070e86280c037622829e152` 的 rc38 x64 离线包。新夹具启动前设置现有 health_interval_ms=30000，其他预算与安全机制保留；全程持全局 flock，API 使用 PrivateNetwork。编排器在 prepare 前记录宿主单调起点，所有直连探测硬截止为起点+25s。首次 ready 的 checkedAt 晚于该起点，后台检查不会早于起点+30s；不能放宽到与 health 并发。

实际最后一次探测结束于起点后 **14.054911s**，距离可能的首次 health 至少 **15.945089s**。每个 socket 阶段使用动态有界超时，结果后再次检查截止；过期、未知结果或实例代次变化立即失败，无重试。[审计]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/server/audit/audit.jsonl`）确认没有 run.admitted/pool.claimed。两台 VM 的 PID/start ticks、不同 pool key/UID、GID/seccomp/caps/cgroup 保留并在每次探测前后复核；每 VM 5 warmup+128 正式 ping，20ms 间隔，低于 6000 次检查预算。

| 传输阶段 | p50 / p95 / p99（ms） | 最大（ms） |
|---|---:|---:|
| UDS connect | 0.029 / 0.031 / 0.043 | 0.051 |
| Firecracker CONNECT 确认 | 0.459 / 0.488 / 0.556 | 0.863 |
| ping 请求写入 | 0.033 / 0.034 / 0.035 | 0.042 |
| guest 结果读取 | 0.382 / 0.440 / 0.781 | 0.829 |
| 四段总计 | 0.898 / 0.994 / 1.347 | 1.360 |

逐条阶段之和严格等于总计，分位数之间不能相加。响应校验 protocol、唯一 job ID、ok、退出码、revision=2、pristine、空 binding 与有界剩余寿命；没有写入租户任务或准备绑定。每次前后的 CPU 计数无逆序，256 个正式窗口均未观察到节流计数或时间增长。

[原始报告]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/server/results/vsock-timing/report.json`）、[原始 JSONL]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/server/results/vsock-timing/samples.jsonl`）、[独立重算]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/summary.json`）与[摘要索引]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/acceptance-metadata.json`）保留。归档 SHA-256=`e149eb3e8dda27011fbe42e1d3c5570b5fb4ef4a272867af53c4017ee03bd283`。独立分析验证 266 个 job ID 唯一、两实例观察、阶段/分位数、CPU 增量、前台审计缺失、配置与工具源码摘要。

安装包在启动前验签；[停止后文件补充摘要]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/runtime-after-cleanup.json`）与 CPU 对照的 rc38 文件一致，包括 VMM/jailer/宿主程序/内核/rootfs/manifest/SBOM。这是清理后保留文件的补充核对，不能冒充运行期间 maps 采集。本轮未改运行源码、包或 guest，无新增运行依赖；实际依赖仍在项目 assets/。

## 回归与解释边界

[6 项新工具测试]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/unit-tests.log`）覆盖协议/帧/绑定负例、真实本地 socket 分段与错误 CONNECT 不重试、health 覆盖边界、硬截止、代次变化、未知结果和成功 ping 后 CPU 观察失败不能伪通过；已接入 verify.sh。与原测量测试联合运行的 [19 项测试]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/combined-tests.log`）通过，语法/文档/空白检查通过。未改应用载荷，不重复 rc38 的完整 CI/KVM/QEMU 功能矩阵。

这是一组两台常驻 VM 的连续直连 ping，使用 20ms 间隔与延后的后台 health；与公开 API 的逐任务 fresh 领取、补池及进程/租约/策略验证不同，也未固定 CPU/NUMA/宿主噪声。这里的 0.898ms 中位数不包含准入、领取、prepare、持久化或客户端开销，不是用户要求的 warm 完整启动结果。正式 API 长尾仍待在原路径定位，不能删减安全步骤来“对齐”直连数据。

[最终清理]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/final-host-cleanup.json`）复核本轮和之前共八份夹具无 VM、cgroup、临时凭据或 systemd unit 残留。[强制门禁]（历史附件已缺失，原路径：`../../results/2026-10-31-vsock-timing/startup-gates.json`）仍为 target_met=false，退出 1；未登记诊断结果为生产通过。

下一步在正常 API 领取路径采集有界的系统调用时间线，区分 guest 等待与宿主检查/调度间隙。跟踪会改变时序，仅作诊断；读写及随机数缓冲区必须以原始地址显示，不能把 nonce、认证或租户数据写入日志。
