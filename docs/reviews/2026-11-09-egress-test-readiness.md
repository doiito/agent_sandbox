# 出口测试 socket 就绪判断自评审

范围：QA-03/QA-05 的验证夹具修正，不改生产出口、并发或请求期限。

rc78 ARM 真包已通过安装、实际 OCI CLI 和另外 49 组，出口组的 `TestEgressServiceConcurrencyCancellationAndAuditFailure` 报“upstream not reached”。完整失败及原 ELF 保留。原 ELF 单项五次、仅加日志副本单项50次和原出口组五次均通过，没有捕获原失败的底层 errno，因此**原触发归因尚不能直接确认**；不能用重复通过抹掉失败。

审查发现 `startEgressTestSocket` 只等路径出现，而 Unix bind 会在 listen 之前创建 socket 路径。该判断可以提前放行客户端，而客户端故意不重试 POST。先以真实 AF_UNIX bind、暂不 listen 的确定性用例证明旧谓词误报，再改为有界成功 connect 后就绪；不扩大三秒启动期限、不增加产品 POST 重试，不改变请求的一秒策略或并发一槽断言。

复核计划：原谓词下新内核反例必须失败；修正后该反例及原出口相关 race/ARM 通过。同一签名 rc78 包及所有产品输入保持不变，只重建受影响的测试 ELF并复验 ARM 完整包；保留首轮失败与诊断的局限。新 probe 连接只建立并关闭，不发送认证/业务请求，不消费模型或业务配额。包中新 CLI、实际 API/出口进程字节无需改动。

复核结果：旧谓词下确定性反例按预期失败；新反例和原出口共11项native race通过，同一ARM签名包的第二轮完整51组QEMU通过，见[rc78记录](../validation/2026-11-09-oci-rc78.md)。源输入修订单独绑定，产品请求期限、并发和两个签名包均未改变。首次失败底层原因仍未直接确认，完整失败和实际原程序继续保留。
