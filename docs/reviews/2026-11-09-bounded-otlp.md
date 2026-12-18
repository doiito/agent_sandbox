# OTLP实施前自评审

对应[ADR-0085](../adr/0085-bounded-otlp-observability.md)。先设计/评审，再实现组件和集成；OBS-01完整范围保持开放。

1. 观测阻塞业务：当前Prometheus写出跨网络持有jobs锁。集成时先复制快照；OTLP前台只做小型有界复制与非阻塞入队。队列锁不跨IO，collector慢或失联不能占模型/VM槽。用慢writer/满队列并发反例复核。
2. 偷换可信度或丢审计：OTLP是允许丢弃且计损的观测传输，root审计仍持久、失败闭锁。API记录、root确认与guest自报分源；不能把API trace或partial success当作root审计已存。
3. 伪造协议通过：按官方proto JSON映射，特别是ID十六进制、int64/uint64字符串、整数枚举、累计时间与非累计bucketCounts；三信号均通过独立collector，不能仅对自写JSON接收器宣称互操作。
4. 隐私和凭据泄露：属性严格有界，集成白名单不收raw请求、argv、输出或provider URL。TLS验证、无跨域跳转/环境代理；外部body/错误信息只归类不打印；Bearer/key文件权限及长度检查。测试用秘密哨兵不得出现在导出或错误里。
5. 重试放大或错误确认：只重试规范允许的遥测失败，有限次数/总期限/退避；partial success一律不重试，保留拒绝数量。各信号独立记账，不能以HTTP200一概认定全收。
6. 关闭竞态：关闭与入队线性化，先排空HTTP再最后flush；截止后取消worker且不声称全部送达。并发Record/Close、慢服务/大响应/取消及worker退出均需要真实进程/网络验证。

首阶段交付为可用于三信号的生产组件与独立解码证据；API/指标/可信来源接入、完整发行与指定机仍在后续阶段，没有因此关闭完整需求。固定依赖、测试程序和来源留在项目；结束的重复二进制、测试目录和临时私钥按引用检查回收。

首轮native及ARM/QEMU均在取消计损断言失败，原始结果保留。带计数诊断的12次race运行中7次通过、5次失败：全部只发出1次实际请求、无重试，3个已准入事件和1个队列拒绝事件全部计入丢失；差异仅是取消后的队列事件被回收还是已取出编码。旧断言错误地固定要求发送失败批次恰好为1，未覆盖合法调度。修订前复核：保持原取消/退出期限和满队列非阻塞断言；增加无效、满队列、已关闭、已准入未编码四类明确计数，并在单日志信号夹具中验证 `accepted = unencoded + signal.dropped`、拒绝原因与总数分别精确一致。不能通过忽略失败或放宽期限代替总量守恒。

官方Collector互操作首轮因夹具叠加宿主OpenSSL配置生成重复CA扩展而拒启，改为显式最小配置。下一轮实际mTLS正反例、4个指标点/2条日志/2个span全部送达且Collector正常退出，但成功批次分类断言失败：产品将空partialSuccess对象误记为警告。对照[固定0.165.0官方HTTP exporter](https://github.com/open-telemetry/opentelemetry-collector/blob/v0.165.0/exporter/otlphttpexporter/otlp.go)按非空errorMessage或非零rejected数识别警告；修复只改变统计分类，不改变确认/重试，非空警告和实际拒绝仍不重试。下一轮同时保存接收端的空请求原始响应，核实空对象语义。独立输出中的asDouble必须按protobuf double解码；JSON合法十进制表示不保证等于精确uint64，不可用Python整数字面值比较替代float64语义。原asInt与histogram uint64字符串仍逐字验证，不放宽精度要求。
