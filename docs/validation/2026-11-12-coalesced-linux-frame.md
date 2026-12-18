# Linux 结果帧合并写入：定向功能通过，实际 API 后不采纳

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

后续[真实 API ABBA](2026-11-12-coalesced-frame-api.md)未证明实际收益，已保留实验并精确恢复 rc86 原源码。本文记录实验实现的定向验证，92 项计数属于实验源码；恢复后的原实现另通过 88 项及原 6 项环境检查忽略。当前功能基线仍是 rc86。

按 [ADR-0106](../adr/0106-coalesced-linux-result-frame.md)及[自评审](../reviews/2026-11-12-coalesced-linux-result-frame.md)，修改 Linux guest 的内部 `write_result`：在一个 Vec 中构造原前缀、原 JSON 与换行，再调用 write_all/flush。没有新增依赖或协议字段，也没有修改 CPU 限额、审计或 lease 持久性。原完整功能发行基线仍为 rc86 测试签名包，新 ELF 尚未进入完整候选。

## 实现与实际验证

| 检查 | 结果与范围 |
| --- | --- |
| 旧实现失败复现 | [原测试结果]（历史附件已缺失，原路径：`../../results/2026-11-12-coalesced-result-frame/r1/old-test-result.json`）显示完整接收的 Writer 被调用 3 次；新单写断言失败，其余 3 项错误/短写测试通过。旧源码及加入测试后的源码均保留。 |
| 新帧写入 | 4 项定向检查通过：正常小帧/中文/转义/64KiB 结果与原编码逐字节相同，完整接收时单次调用；短写/Interrupted 正确重试；BrokenPipe/WriteZero 不继续追加，保留 flush 行为。 |
| 受影响 guest 原测试 | Linux guest 库 31、主程序 60、文档 1 项通过，主程序原 6 项环境专用检查保持忽略。原 Unix 文件/会话/流式/控制协议用例复用同一新实现。该计数含新增 4 项，未将重复定向检查重复计数。 |
| Clippy | 首次仅因测试夹具对 &str 使用冗余 into 而失败，原日志保留。证明仅去掉该测试表达式的转换后，重跑受影响 4 项和全部目标 clippy 均通过，没有重复完整已通过的 guest 测试。 |
| 双架构静态构建 | 锁依赖、断网构建 x64 与 aarch64 musl ELF，readelf 核对架构、无动态解释器；mimalloc 源锁与二进制检查均确认 C 3.3.2 / secure=4。新 ELF、ARM 测试二进制与回执保存在项目目录，/tmp 仅作编译缓存。 |
| ARM 无网卡 QEMU | 新 ARM 测试二进制实际运行 7 组/14 项：4 个帧写入用例、5 个 pristine 状态用例、协议校验及会话 ping/畸形/过期/超限帧。正常退出，输入未变。属于本改动的定向功能验收，没有冒充旧整包 59 组或 ARM KVM。 |

证据目录：`results/2026-11-12-coalesced-result-frame/r1/`。[构建]（历史附件已缺失，原路径：`../../results/2026-11-12-coalesced-result-frame/r1/build-receipt.json`）、[增量检查]（历史附件已缺失，原路径：`../../results/2026-11-12-coalesced-result-frame/r1/fix-receipt.json`）、[QEMU]（历史附件已缺失，原路径：`../../results/2026-11-12-coalesced-result-frame/r1/qemu-receipt.json`）。

x64 ELF SHA-256：`463edcae935d7406a99864a21f31283f1113ea99a95a5b843ceee450ed53e944`；ARM ELF：`e2f74cb2ad5759d423778a41c23016c00d94fcd2cd1bc7cbe79e3ce2d52e58b6`。函数采用可注入 Writer 以验证行为，生产调用仍是原 File；正常小帧一次 write 不代表 stream 大帧具有内核原子性。

## 原始调度数据的新结论

本轮也仅复用原 rc86 时间线完成[跨边界分析]（历史附件已缺失，原路径：`../../results/2026-11-12-rc86-tail-scheduling/r1/summary.json`），没有新增 KVM 请求。133/133 个 vCPU 窗口的运行/未运行分区完整、有序且不重叠，进程归属沿用原 PID/start ticks/clone 证据，comm 仅用于归属之后的角色标记。

| 原正式请求索引 | 请求写入至首段发布结束 ms | vCPU 被调度运行 ms | vCPU R 状态未运行 ms |
| --- | --- | --- | --- |
| 20 | 11.638 | 8.643 | 2.995 |
| 42 | 19.558 | 16.500 | 3.058 |
| 80 | 6.018 | 0.498 | 5.520 |
| 86 | 8.544 | 0.534 | 8.010 |
| 105 | 5.253 | 5.253 | 0 |

索引 80/86 的同 rq throttle/unthrottle 与未运行区间接近，但 20/42/105 仍有较长的被调度运行区间。该运行时间包括 KVM/宿主中断等，不能解释为 guest 有效计算；R 状态也可能仍受带宽限制，不等同已经具备调度资格。部分 CPU 外的 CFS 回调与 rq 全局 cgroup 归属仍未知，不认定统一配额根因或据此改默认周期。[内核带宽说明](https://www.kernel.org/doc/html/v6.1/scheduler/sched-bwc.html)描述了被限流线程在带宽补充前不能运行的语义。

[审计顺序分析]（历史附件已缺失，原路径：`../../results/2026-11-12-rc86-tail-scheduling/r1/findings.json`）显示，索引 44 的 claim At→write=11.799ms，但前一条审计 fsync 在 At 前已经结束，重叠为 0；这不支持把该例全部称为等待前一条磁盘持久化或后台补池审计。保留调度/Go 执行间隔等未知因素，不弱化 fsync。

## 后续与门禁

定向验证只证明固定写入次数减少和受影响功能保持。后续实际 KVM API 对照已完成：旧函数 warm 为 3.301/7.167/9.205ms，新函数为 3.346/8.720/20.300ms，每函数 256 正式样本。未证明收益，按原门禁不采纳并恢复原实现，不推进该实验的完整新候选回归。原始结果与失败均保留，详见[实际对照报告](2026-11-12-coalesced-frame-api.md)。

正式千次基线仍为 3.341/8.281/14.481ms，5/8/10ms 门禁未通过；原四条必要性能路线、40 项需求、资源/长稳、整体 mimalloc 收益与正式发布条件保持开放，K8s 继续暂缓。
