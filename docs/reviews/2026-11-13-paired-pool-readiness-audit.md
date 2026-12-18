# 补池就绪审计成对提交自评审

2026-11-13，执行前审查[ADR-0111](../adr/0111-paired-pool-readiness-audit.md)。

| 风险 | 约束与验证 |
| --- | --- |
| 省略fsync或前台提前成功 | 仅合并同一补池的两条记录，完整write后一次fsync；前台单事件边界不变。阻塞sync时AppendPair不得返回，VM不得进入ready队列。 |
| created延后造成无主VM | boot返回前已有持久lease和owner；未提交前不可领取。定向检查该窗口的lease、取消回收；采用前以真实launcher崩溃和KVM对账验证。 |
| 部分JSONL或丢失失败被后续sync掩盖 | 一次write检查short write，错误粘性失效，不重试；不完整尾部拒绝重启并保留。检查两条完整事件身份及并发相邻顺序。 |
| 探测失败后缺created或伪造ready | probe/lease失败先记录created，再沿原销毁/discarded路径；成功才提交created/ready。失败不得调用租户prepare。 |
| 自定义recorder兼容与取消竞态 | 原接口不改；无AppendPair能力时逐条检查错误。sync返回后仍执行原ctx/closed/failed条件，失败和停机不发布VM。 |
| 局部计数当性能收益 | 只声称成功补池2→1次fsync；真实API ABBA判定完整warm、七阶段、HTTP、供给、RSS和失败，保留无收益结果。 |
| 实验污染已验收候选 | 项目内overlay与冻结原源码隔离；采用前不修改发行默认值或注册性能通过证据。回归按受影响范围分层。 |

结论：允许实现并定向验证固定双事件提交实验；当前没有新产品采用或性能通过声明。完整目标与一般安全要求保持。

组件复核：新增19条、受影响两包970条race及ARM无NIC QEMU38条通过记录，双架构静态构建通过。x64 control与原rc87二进制一致；原1242项产品程序和单独QEMU runner保持。成对提交仅保证成功确认前两条均持久，不承诺掉电物理原子；前缀/部分尾部按现有日志和owner恢复处理。真实API ABBA及新提交窗口KVM崩溃回收仍是采用前门禁，见[证据](../validation/2026-11-13-audit-ready-pair.md)。

真实API复核：532次全部成功、90项载荷/配置边界和全部领取VM的审计链核对，原任务未重放且四组独立清理通过；B合并p95回退到8.793ms、超8/10ms计数增加，按预定完整warm标准拒绝采用，未把p99局部改善或fsync计数当正式门禁通过。原始错误、源码、样本与签名候选保留，见[实际结果](../validation/2026-11-13-audit-ready-pair-api.md)。
