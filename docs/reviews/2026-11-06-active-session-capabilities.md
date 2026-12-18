# 活跃会话能力入口复核

2026-11-06，支撑MCP代码工具的前置修正；设计与实施前自评审见ADR-0074。

GET sessions/{id}/capabilities不重新调用已过期模板的CapabilitiesFor。缓存创建时已认证模板能力，在tenant过滤之前深拷贝，响应再次深拷贝并应用当前入口策略。已有会话仍有运行时合同，不意味签名已过期的新VM获准创建。

每次响应先通过真实独立launcher session-info确认状态，并对fresh info验证原ID/backend/digest；不能用currentSessionInfo回传的API旧快照代替这个证明。前期实现检查发现该helper只刷新租期字段，因此改为直接获取新info，核验后才刷新API租期。请求取消不关闭owner，legacy控制忙返回429，失联或绑定改变关闭API owner。该变化没有改变root/guest的租期、签名或工作负载归属。

不可用目录条目只保留已有代码会话的profile、code语言/limits与session标志，Available仍false、one-shot/新VM准入仍不能通过。其他模板的既有不可用语义不变。能力描述支持范围，不冒充解释器当前idle或实际执行成功。

新增五项Go顶层用例覆盖：新准入停止后能力保留及新VM拒绝、深拷贝/当前语言策略、跨tenant、backend/digest/id变化/launcher死亡、真实Unix且两控制锁被占时独立查询、取消不杀owner、legacy忙后恢复，以及不可用目录的已有代码合同。相关会话/代码/watch/模板带race通过（14.610s），vet通过。双SDK各新增2项，错误owner/backend/digest/认证拒绝和不查询新准入均验证，Python77项、Node60命名用例及TypeScript通过。

本地行为使用真实Unix及API/owner夹具；并未启动新的VM，不声称签名到期的真实KVM链已通过。guest源码与已封存32组QEMU一致。MCP九项代码工具继续实施；完整候选CI/新代码模板/同包双架构仍待，E2B23/34保持，完整40项开放。
