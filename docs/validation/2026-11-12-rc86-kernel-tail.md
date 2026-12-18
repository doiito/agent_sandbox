# rc86 原包内核时间线：133 个请求关联通过，正式性能继续开放

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0105](../adr/0105-bounded-kernel-tail-trace.md)及[执行前与增量自评审](../reviews/2026-11-12-bounded-kernel-tail-trace.md)，先完成无 VM 控制，再在指定机用原 rc86 签名包运行不跟踪/跟踪两组，各 128 次正式请求和 5 次预热。候选、原测量器、CPU 2–5/NUMA0、128MiB/1vCPU、100000/100000 quota/period、max_booting=2、正常生产 doctor 保持。未修改产品、guest、持久性或资源限额，没有重跑不变产品的完整 CI/功能回归。

## 原始证据与质量

- [控制验收]（历史附件已缺失，原路径：`../../results/2026-11-12-rc86-tail-diagnosis/control-acceptance.json`）：r3 完整通过，81 条事件验证 offset/fsync、Unix 发送、128 字节读取和线程归属，零丢失/miss，全局控制前后完全相同。r1 的文本 append/seek 失败、r2 的 syscall 展示格式断言失败分别保留，没有追改任务结果。
- [主 r1 失败核对]（历史附件已缺失，原路径：`../../results/2026-11-12-rc86-tail-diagnosis/main-r1/failed-analysis.json`）：266 次 API 请求成功，但 16MiB/CPU 缓冲覆盖及 128MiB 文本截断使整次诊断失败。原数据/源码/任务保留，不与后续样本合并。
- [主 r2 API 核对]（历史附件已缺失，原路径：`../../results/2026-11-12-rc86-tail-diagnosis/main-r2/verified-api-analysis.json`）：266 个唯一 job/VM、4 个服务代次、零失败/超时/拒绝/cold miss，两组规范化配置相同，原程序/验证源码 1241 项未变；90 项安装载荷前后均验证。
- [完整请求关联]（历史附件已缺失，原路径：`../../results/2026-11-12-rc86-tail-diagnosis/main-r2/trace-association-complete.json`）：1,703,561 条事件、280 个相关线程，133/133 个跟踪请求通过审计逐行 byte offset、文件 FD、VM PID/start ticks、clone 归属和连接关闭边界关联。四 CPU overrun/commit overrun/drop 均为 0，五探针 miss 均为 0；文本 199,066,781 字节，未触及 384MiB 上限。

mono/UTC 校准 offset 变化 460ns，保守转换误差界 2888ns；文本时间精度 1µs。132 个请求可定位首段回复发送开始；第 105 个正式请求分为 16 字节短前缀、392 字节正文和末尾字节，短前缀入口被长度过滤，只使用其返回事件给出发布结束边界，未编造首字节开始。相关两个分位数的正式样本为 127，其余为 128，计数均在证据中明确保留。首次 132/133 的分析也保留；补充关联只分析原数据，没有重跑业务。

## 观测结果与解释边界

| 同原包观测组 | warm p50 / p95 / p99（ms） | paced 次/秒 |
| --- | --- | --- |
| A 不跟踪，128 正式样本 | 3.235 / 8.748 / 14.397 | 2.929092 |
| B 跟踪，128 正式样本 | 3.467 / 11.813 / 22.402 | 2.942667 |

B 相对 A 的中位数增加 7.17%，p95/p99 增加 35.04%/55.60%。该顺序 A/B 没有把跟踪开销与时序噪声因果分离，不能把 B 分布当作原程序正式性能或把差异称作优化收益。paced 包含等待与验证，不是饱和吞吐。

[独立发现汇总]（历史附件已缺失，原路径：`../../results/2026-11-12-rc86-tail-diagnosis/main-r2/tail-findings.json`）保留全部 13 个 >8ms 正式请求：preparation 最大阶段 9 个，admission/ownership/audit/readiness 各 1 个。

| 可核对的现象 | 实际证据 |
| --- | --- |
| 多数准备长尾在回复发布前 | 9 个 preparation 主导尾部中，8 个从请求写入至首段发布结束占准备阶段至少 75%。请求至发布结束 p50/p95/p99=0.571/5.495/11.638ms，最大 19.558ms。该区间包含 guest/VMM/传输等待，不能等同 guest CPU 时间。 |
| 回复已发布后的宿主读取通常较短 | 发布结束到首个成功读取结束 p50/p95/p99=0.032/0.086/0.254ms，最大 1.525ms。 |
| admission 存在真实持久等待 | 第 6 个请求 admission=12.094ms，精确关联的审计 fsync=11.940ms；不能归因于后续池锁。 |
| audit 还有写入前等待 | 第 44 个请求 audit=15.685ms，审计 At 到 write=11.799ms，随后 fsync=3.837ms；前段包含串行审计等待及调度，未把它全部称作磁盘时间。 |
| 仍有准备区间不在已测 RPC 内 | 第 18 个请求 preparation=6.642ms，请求写入至最后读取仅 0.707ms；剩余 5.935ms 尚不能直接分配给挂载、JSON 或锁。 |

部分目标 VM 线程附近观察到同 rq 指针的 CFS throttle/unthrottle。CPU 2–5 之外的周期回调未被该实例覆盖，未证明全部 rq 的 cgroup 归属，不能据此认定 CPU 配额是统一根因。此前 [rc38 同 CPU 份额周期对照](2026-10-31-cpu-period-rc38.md)也没有消除长尾；本批不盲目重复该干预或修改默认值。下一步先从已有数据补齐跨请求边界的 vCPU 调度区间，区分审计串行等待与调度；确需新增事件时再做有界专项。

## 任务、清理与门禁

主 r2 原任务 `rc86-tail-trace-main-r2`、InvocationID `635339a2edd44c4a888cf3f26eed5434`，单次成功、MainPID 0、输入未变、未重放。候选 SHA-256 `7b31440491b1e780a4593afd29fb64249f681cb535ed0cbaf5d41549d906a1aa`；业务归档 SHA-256 `3b8643ddb5b66febc3dc47f2a7902a236c5e229b0e356fe97204872c6a5d990d`。

[独立事后检查]（历史附件已缺失，原路径：`../../results/2026-11-12-rc86-tail-diagnosis/main-r2/host-post.json`）确认两套服务/VM/cgroup/临时凭据/已验证重复安装副本及自有跟踪实例/探针均退出，目录零进程引用，swap 保持禁用。原全局 tracing_on=1、nop/local 及完整全局快照保持。主 r1 也独立清理通过；其唯一原证据留在已验证压缩包，删除零引用的解压重复 trace 回收 134,221,824 allocated bytes，未删除运行依赖。

当前 [rc86 正式千次](2026-11-12-rc86-linuxwarm-formal.md)仍为 3.341/8.281/14.481ms，未达到 p95≤8/p99≤10ms；契约 evidence 仍为空、target_met=false。其他三必要路线、隔离/恢复、资源/长稳、整体 mimalloc 实际收益、原 40 项未完成要求和正式发布条件保持开放，K8s 继续暂缓。
