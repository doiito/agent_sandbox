# 原生代码双SDK复核

2026-11-05，按ADR-0071先完成原生异步接口；E2B同步取消责任和MCP保持独立未完成状态。

两个SDK均无新增外部依赖。session.code使用该session的实际backend/签名摘要查能力，校验v5、code_contexts和kernel v2，再按tenant可见语言准入。请求超时同时传入初次能力查询，避免code请求有界而发现请求仍使用长默认超时。

上下文返回不可修改快照，restart/remove/execute发送其generation；get/list不根据缓存冒充真实状态。错误归属和过期代次不刷新重试。创建/重启的starting/stopping和取消/删除的ACK只表示过渡，文档要求查询实际状态，不能当作ready或清理完成。

提交前生成执行ID，网络或ACK异常附带执行句柄，不重放、不自动取消；创建异常亦保留自动生成的上下文ID。跨session句柄构造拒绝，所有执行回包核对session/context/generation/language/id。原生句柄查询只观察既有工作，符合ADR-0070的后台语义；不能据此接受E2B同步run_code。

分页检查连续序号、唯一初始started、末尾finished、状态/身份、结果预算及base64，明确处理取消占位和内容淘汰；完成状态不跳过剩余事件。Python保留大JSON整数，Node标准JSON number精度限制公开；二进制输出保持base64。空字符串和false不会因省略逻辑丢失。

Python新增12项、全59项通过；Node新增12个命名用例、全40项通过；固定TypeScript编译器的正/负声明样例通过。两个SDK源码在本地测试，传输使用HTTP响应夹具；实际新代码模板、同包KVM/离线、SDK对真实VM、E2B/MCP均未验收。guest/宿主本轮源码未改，不重复32组QEMU或完整宿主CI；候选冻结后统一验收。仍不增加23/34兼容分子。
