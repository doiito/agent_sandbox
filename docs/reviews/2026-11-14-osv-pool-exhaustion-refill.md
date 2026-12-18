# OSv池空与补池故障实施前自评审

2026-11-14，审查[ADR0120](../adr/0120-osv-pool-exhaustion-and-refill-faults.md)。

必须实际执行OSv Python任务，不能拿Linux结果或共享调度器推断OSv已验收。OSv没有session，两个sleep任务应只提交一次并保存原连接；原job返回前的owner及原HTTP结果共同证明持有。两个warm任务消耗burst后，在第二个refill token前证明同profile供给为空；global/租户配额4、active2不能混成quota满拒绝。第三次请求只执行一次，严格控制窗丢失就失败。

原连接结果读取必须限制大小，HTTP错误、无效JSON、holder ID/标记/manifest不匹配均失败；不能将等待两个12秒holder结束算成请求延迟。第三次之后已有任务仍存活，最后两个原job成功且VM退出，避免仅看到busy或cold结果而遗漏伤害其他租户。

补池故障复用已验证的pidfd/cgroup/内核日志和限额恢复结构，只替换实际OSv profile与Python恢复任务；必须保留其他ready VM存活及恢复后known-ready领取。时间/日志界限、原pids.max恢复与全局flock保持；旧父pids.events=0的误判不再引入。

准备器只启用已合格的明确OSv四槽组合，原产品及镜像不变。先完成定向反例，再一次真机；已通过原25项/完整CI不重复。当前只读输入、实际加载签名到期及镜像代次仍开放，不能用本批通过填满18项或发布门禁。
