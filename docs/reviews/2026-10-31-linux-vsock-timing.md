# Linux vsock 分段诊断实施前自评审

日期：2026-10-31；依据 [ADR-0035 通信诊断计划](../adr/0035-startup-measurement-evidence.md)。同版 CPU 周期 A-B-B-A 完成并保留负结果，下一步仅定位传输，不改运行载荷。

| 风险 | 级别 | 控制与复核 |
|---|---|---|
| 直连与后台 health 并发，破坏测量或 guest 控制序列 | 高 | 新夹具启动前使用现有配置 health_interval_ms=30000；编排器在 prepare 前保存宿主单调起点，所有 ping 硬截止为起点+25s。首次入 ready 的 checkedAt 必晚于该起点，首次后台检查不会早于起点+30s；5s 余量，每段 socket 动态截止，越界即失败。整批全局 flock，PrivateNetwork，无租户提交；前后审计拒绝出现 run.admitted/pool.claimed |
| 探测错误或伪造结果被算成功 | 高 | 严格有界 CONNECT/结果帧，协议、唯一 job ID、ok、退出码、revision=2、pristine、空 binding、剩余寿命全部验证；未知结果停止，不重试；负例测试 |
| PID 复用、已领取/死亡 VM 或串到其他目录 | 高 | 沿用 owned_leases 的 PID/start ticks、lease/目录、UID/GID/seccomp/cgroup 校验；仅当前夹具 ready VM，每次前后核对，失配立即失败。长 UDS 使用已打开目录 FD |
| 采样扩大为无限资源/耗尽 guest 检查预算 | 中 | 最多两台 ready VM，各 128 正式+5 warmup，20ms 间隔；每 VM 133 次，低于 6000；总硬截止早于后台 health。采集后正常停机清理 |
| 把直连 ping 时延冒充完整 API 启动 | 高 | 报告明确 diagnostic、release_eligible=false、performance_gate_evidence=false；仅 UDS/CONNECT/write/result 四段，不含领取/准入/prepare/持久化；正式门禁不登记 |
| 为诊断改默认安全策略或引入依赖 | 中 | prepare 工具只接受有界、显式的测试 health 覆盖且要求 warm pool，在启动前写入；默认不变；仅 Python 标准库，运行源码/包/guest 不变 |

先完成本评审，再实现与定向协议/截止/失败留存测试，最后执行新隔离夹具。若 25s 窗口不足则保留失败，不能放宽成与后台探测并发；改用正常领取路径跟踪。

实施复核：6 项新测试与原测量测试合计 19 项联合通过；本地真实 socket 确认分段总和和错误握手不重试，未知结果/结果后 CPU 错误留存失败。指定服务器 256 正式 ping 和 10 warmup 全成功，结束于 prepare 起点后 14.05s，无前台审计重叠；没有复现正常领取的长尾。归档、独立重算及八份夹具零残留见[验证记录](../validation/2026-10-31-vsock-timing-rc38.md)。直连数据不计发布门禁，下一步回到正常领取路径跟踪；运行载荷无变化。
