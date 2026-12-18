# rc86 Linux warm 千次采样：请求全成功，尾延迟未达标

按 [ADR-0104](../adr/0104-rc86-formal-startup-order.md)及[执行前自评审](../reviews/2026-11-12-rc86-formal-startup-order.md)，原 rc86 签名包在指定机完成一次 **1000 个正式请求 + 5 个预热请求**。使用原准备器、startup_benchmark、正常生产 doctor、CPU 2–5/NUMA0 实际放置、128MiB/1vCPU、100000/100000 CPU quota/period、max_booting=2 和原七阶段计时；没有重复完整 CI/功能回归或重建候选。

## 实际结果

证据目录：`results/2026-11-12-rc86-startup/r1/linuxwarm/`。独立 `verified-analysis.json` 核对原始请求/分位数、计划/源码/候选/配置/宿主摘要、进程代次、实际内核/镜像/宿主程序与限额、唯一 VM、持久审计和清理。

| 指标 | p50 | p95 | p99 | max |
| --- | --- | --- | --- | --- |
| warm_start ms | 3.341 | 8.281 | 14.481 | 22.797 |
| HTTP ms | 177.376 | 215.256 | 229.558 | 299.831 |
| ready_wait ms | 155.202 | 281.104 | 338.198 | 406.758 |
| preparation ms | 0.816 | 4.206 | 9.568 | 20.132 |
| admission ms | 0.496 | 1.379 | 6.368 | 14.567 |
| ownership ms | 1.188 | 1.643 | 2.824 | 11.272 |
| audit ms | 0.205 | 0.349 | 0.647 | 12.399 |

1005 个唯一 VM 与 1005 个唯一 job，正式请求 1000/1000、预热 5/5 成功；无超时、拒绝、冷回落、补池失败或异常丢弃。原 idle TTL 按设计淘汰了 2 个未使用实例，未放宽 TTL。完整批次 paced 速率为 3.043439 次正式请求/秒，包含预热、等待、验证与持久样本落盘，不是饱和吞吐。

53 个正式请求 >8ms，其中最大阶段为 preparation 35、admission 12、ownership 4、audit 1、readiness 1；37 个 >10ms，其中 preparation 26、admission 7、ownership 2、audit 1、readiness 1。最慢请求 22.797ms 中 preparation 为 20.132ms；完整请求 ID、VM ID 与阶段保存在独立分析中。阶段最大值不是阻塞根因证明。

预连接的原包 [ABBA](2026-11-12-preconnected-api-abba.md)仍提供同配置对照收益证据；本次千次结果证明 p95=8.281ms、p99=14.481ms 仍超出 8/10ms 目标。不能用短窗合并的 7.554/9.700ms 代替本次结果，也不重复测量直到变绿。

## 原始状态与清理

原任务 `rc86-linuxwarm-formal-r1`，InvocationID `3a781892583447e19d0c194542c18c24`，终态 succeeded/MainPID 0，输入未变、未重放。请求成功与性能达标分别记录：`passed=true` 表示证据/请求核对通过，`single_route_latency_limits_met=false`。

原候选 SHA-256：`7b31440491b1e780a4593afd29fb64249f681cb535ed0cbaf5d41549d906a1aa`。业务归档 SHA-256：`260dd30bedb8f046fd1e356ce03e2894dcfa10a86619388d2d9ecbca4cc161b2`。`host-post.json` 独立检查 624 个进程，无目录/FD/挂载引用；服务终态、VM/workdir、专属 cgroup、已验证安装副本和临时凭据均退出，swap 仍禁用，宿主全局策略未改。

## 后续约束

按 ADR-0104，暂缓同候选 Linux cold 和 OSv warm/cold 的千次重测；三路线仍是必要门禁，不复用 rc85 数据冒充通过。下一步细分准备与准入中的真实等待，再决定产品或放置优化，保留原持久归属、审计、租户/取消/配额和完整计时，不加固定等待或放宽资源。

源码确认 admission 从 launcher 的 `startupStarted`（`run.admitted` 之前）计至进入 `warmPool.acquire`；池内资源预留在后续阶段。preparation 包含原共享 prepare RPC，已提前的 CONNECT 不再是该候选领取时的操作。不能仅凭阶段名把全部尾部归因于池锁、CONNECT、挂载或 CPU 配额。

当前完整性能门禁、一般发布条件及原 40 项其余未完成要求继续开放；功能基线仍为 rc86 测试签名候选。
