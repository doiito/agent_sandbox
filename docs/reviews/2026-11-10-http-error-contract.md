# HTTP错误契约实施前自评审

设计：[ADR-0086](../adr/0086-versioned-http-error-envelope.md)。顺序：先设计与本次自评审，再增加旧代码失败回归、实现和验收；结果另行追加。

| 发现 | 严重性 | 实施处理与复核要求 |
|---|---|---|
| catch-all路由会掩盖ServeMux的405，手工枚举方法易遗漏HEAD/CONNECT/escaped path | 中 | 保留原mux，识别空pattern的内部handler，读取其实际状态/Allow，不加catch-all；测试与原mux逐例比较 |
| 给全部ResponseWriter加包装会破坏Hijacker/Flusher和原始协议信道 | 高 | 实际业务路由获得原writer，仅内部路由错误使用独立丢弃writer；运行既有端口、preview与SSE回归 |
| 直接调用`Handler`返回的业务handler不会设置wildcard/Pattern | 高 | 非空pattern仍由`mux.ServeHTTP`执行；测试escaped wildcard和实际session错误归属 |
| 内部path清理重定向也可能返回空pattern，不能都改成404 | 中 | 只替换实际404/405，其他状态仍交给mux；检查未知路径重复斜杠与CONNECT |
| 认证后才判路由才能保持未知路径不泄露能力 | 中 | secure在最外层，匿名与配置缺失必须先返回401/503；业务runner调用数为0 |
| 错误说明或telemetry包含URL/凭据会泄露输入 | 中 | 路由错误使用固定说明，仅记录有界方法/路由/状态；query/body/token作为哨兵检查 |
| 只在源码中描述schema不足以约束线上响应 | 中 | 项目内离线validator验证实际响应及缺字段/额外字段/类型反例；不下载schema引用 |
| 额外路由查询仍有成本 | 低 | 保存实现选择；不把单位测试当性能达标证据，最终原性能门禁不放宽 |

实施前结论：设计可实施。一般安全要求沿用现有认证和数据边界，不增加增强安全审计发布前置；当前无用户确认依赖。

## 实施后复核

旧代码8组按预期失败并保留证据；修复后完整受影响包race通过366个顶层/912个命名用例，8项环境/辅助入口明确跳过。45条注册路由逐条比较Allow，原SSE、端口及preview回归通过；实际mTLS两种HTTP协议、离线schema反例和OTLP状态/敏感哨兵通过。main包race/vet、双架构静态编译、实际两架构非root API进程及ARM无NIC QEMU7组通过，输入未变。见[完整记录](../validation/2026-11-10-http-error-contract.md)。上述高/中发现已按本轮范围复核，额外查询成本保留给原性能门禁；新签名候选完整CI/同包KVM及gRPC/完整schema仍待完成。
