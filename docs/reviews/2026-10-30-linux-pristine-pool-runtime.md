# Linux pristine pool 实施前自评审

日期：2026-10-30；依据 [ADR-0032](../adr/0032-linux-pristine-pool-runtime.md)。

| 风险 | 严重性 | 控制与验证 |
|---|---|---|
| 两个请求领取同一 VM 或用后回池 | 高 | 队列移除与 ready→claiming 原子化，唯一 owner，prepared/active 只到销毁；并发与跨租户 KVM |
| pool 占满 active 导致领取死锁 | 高 | 补池仅物理预留，领取独立 active；全部槽为 idle 时仍可领取 |
| 回收后的槽被 refill 抢占 | 高 | 先登记前台 demand，抑制新 refill，释放确认后才预留，竞争测试 |
| 慢 boot/错误 profile 拖死调度 | 高 | 非阻塞预留、有界并发/令牌桶、各 profile 退避；不持 pool 锁做 IO |
| 健康检查与领取并发发送协议 | 高 | 共用实例控制锁，检查 deadline 与领取等待有界；不可疑回池 |
| TTL/签名窗口随预热失效 | 高 | 单调时钟剩余寿命、guest 独立校验、领取重查签名/代际，过期淘汰 |
| 健康 ping 耗尽 guest 会话请求预算 | 高 | pristine 检查与租户请求分别计数，保留检查上限与 600 秒硬寿命；准备成功后仍有完整的租户请求预算 |
| 旧 v3 guest 通过 ping 却不支持独立预算 | 高 | `pristine_revision=2` 能力证明纳入 host 校验；无修订或旧修订 fail closed，不仅凭协议字符串启用池 |
| prepare ACK 丢失后重复注入或换租户 | 高 | 不重试 prepare、失败销毁；每次请求和响应同绑定，状态提交后才交付 |
| shutdown 与 worker.Add/启动登记竞争 | 高 | 先停止调度器，再等 loop 退出和 workers；owner 注册表继续覆盖 staging，失败不归还预算 |
| 模板/策略指针变化导致池键失真 | 高 | Manager 深拷贝配置、不可变 profile 键；不支持在旧队列中热改模板 |
| 指标误报毫秒启动或未落盘即执行 | 高 | 持久准入之前取起点，包含健康、准备和归属/audit 提交；实际路径与原始样本绑定候选 |
| jailer 尚在迁移 cgroup 时被误判为逃逸 | 高 | 先等待 pristine readiness，再核对 lease/PID/cgroup 的最终归属；rc33 启动失败证据保留，修复后的真实 KVM 诊断通过，公开 API 验收另行记录 |
| 审计其他路径失败但池尚未写入事件 | 高 | 补池维护和每次领取都检查 recorder 错误锁存；空闲池回收，已领取任务正常收尾；定向与 race 验证 |
| 预热 staging 时间未纳入最大寿命 | 高 | 领取使用 guest 和固定 owner deadline 中更早的边界；宿主租期从 prepare 前开始，测试拒绝已老化的实例 |

实现和验证期间生产性能门禁保持未通过；新增配置默认关闭不算 LIFE-04 完成。
