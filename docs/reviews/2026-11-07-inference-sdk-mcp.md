# 远程推理 SDK/MCP 实施前自评审

依据 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)及[主机接口结果](../validation/2026-11-07-inference-host-api.md)，本段接两端原生 SDK、类型定义和 MCP，不扩展旧 profile 的推理权限。

调用 ID 在任何 I/O 前固定；参数、能力、传输、HTTP 拒绝与响应校验错误都可区分是否已经尝试 POST，不自动重发。MCP 要求显式 ID，不让模型工具隐式生成后丢失查询线索。成功回执须匹配 task/调用/别名，账单须保留精确金额并重新计算预算和状态；浮点金额、溢出和伪造绑定要被拒绝。

仅支持明确 JSON 值并在等待能力响应前复制 payload，避免调用期间外部修改、NaN/自定义编码改变请求。限额按实际 JSON UTF-8 字节检查。已有 session 操作从 owner 能力进入，历史 bill 直接按 task 查，不把模板目录失效变成历史不可读。Node 的 AbortSignal 及请求超时会关闭 API 请求；Python 通过独立请求超时释放连接。已派发调用的账单仍可能先显示 reserved，随后由服务记为 uncertain，应继续查询。

定向测试先覆盖双语言行为、MCP 动态列表/owner/历史、错误身份/金额、取消和同 ID 不重发，再验证实际 mTLS SDK/MCP 请求经过 API/root/egress 的链路。此处 VM 仍可使用明确标注的结构体夹具；真实 guest/v7/同候选 KVM 留给后续完整候选。本段完成不关闭 API-04，不重跑整套 CI/KVM；新源变更只扩大到受影响层。每轮检查收尾保留证据并回收重复文件。

实施复查：金额在 Python 用精确整数、Node 用 BigInt 校验后仍按原规范字符串返回；成功结果及账单分别绑定 task/调用。共用 Go 接收校验器供 root、launcher 与 MCP 使用，避免任一入口信任未校验的计量。复查发现原账单不变量可把超限一个字节的响应标为 succeeded，已收紧为失败响应并补跨语言回归；金额仍按原规则计量。MCP 的账单工具使用已有有界观察通道，满工作槽时可查历史。实际 mTLS 夹具已验证大 JSON 转义、Python 超时、Node AbortSignal、MCP 取消以及新目录失效后的独立历史；冻结验收将复核同一输入。
