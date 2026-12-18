# 启动测量实施前自评审

日期：2026-10-31；依据 [ADR-0035](../adr/0035-startup-measurement-evidence.md)。上一目标轮为实质进展：rc37 共用池完成 Linux/OSv KVM 与 ARM64 QEMU 功能验收。

| 风险 | 级别 | 控制与复核 |
|---|---|---|
| 将完整 HTTP 或 cold 总准入时间冒充启动指标 | 高 | warm 使用已定义 server startup_duration_us；HTTP/补池等待分别记录；cold/snapshot 未测不得标通过 |
| 只保留 warm 成功或删除慢样本 | 高 | 逐次 JSONL 持久化；失败、cold miss、拒绝与 warmup 单列；无重试未知任务结果 |
| 结果来自新 VM、复用 VM 或 helper | 高 | 真实进程 hardening/lease/PID/cgroup；审计关联预启动 ID；跨样本 VM ID 唯一与用后销毁；定向负例 |
| 宿主 swap 或诊断 OSv 被性能数字洗成生产通过 | 高 | 默认拒绝；--diagnostic 显式标记、保留 doctor；release_eligible=false，不修改门禁索引 |
| 统计忽略失败或小样本被当成大样本 | 高 | 报告尝试数、成功数与完整失败；最近秩分位数，minimum_samples 独立布尔；统计测试 |
| /proc 采样被说成精确峰值，等待补池吞吐被说成容量 | 中 | 字段与说明标注 sampled/observed/paced；完整计时口径，不宣称饱和容量 |
| 测量工具影响全局宿主或遗留凭据/VM | 高 | 独立既有夹具与 flock；不修改全局策略；finally 结束观测并沿用 owner cleanup，最终清理核对 |
| 测量日志泄漏 token/nonce/私钥 | 高 | 回调只传递内存凭据，输出白名单字段，不保存请求头/完整请求、nonce 或证书私钥 |

先采集诊断基线，再依据证据优化运行代码；不为达到阈值删除持久审计、签名、健康或归属检查。

实施复核：5 项定向测试覆盖最近秩统计、慢成功样本保留、绑定/VM 重用/活实例拒绝、审计半行、429 与 warmup 失败留存，以及未显式诊断时拒绝未就绪端点。测量工具使用原 rc37 运行载荷，未改服务/guest 或重跑无关 KVM 功能套件；千次批次与单次 strace 严格分开。夹具准备最初缺 e2e-api.py，准备退出与首测无 API 均保留日志；补齐文件、核对已安装二进制并确认服务启动后才开始计入样本。

Linux 独立 trace 观察到四次租约 fsync 合计 1.342 ms，准入/领取审计 fsync 合计 0.819 ms；该单次 trace 有额外观测开销，不计性能样本，也不能据此将全部长尾归因于磁盘。下一步先拆分 admission/领取/健康 RPC/prepare RPC/归属/审计阶段，再依据证据优化，维持原安全与持久化语义。
