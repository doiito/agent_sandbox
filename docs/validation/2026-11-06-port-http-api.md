# 认证双向端口 HTTP API 验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本批在[会话/launcher组件](2026-11-06-session-port-launcher.md)上接入HTTP双向端口API和停机管理。原生协议见[port tunnel v1](../contracts/port-tunnel-v1.md)，设计与自评审见[ADR-0080](../adr/0080-session-port-relay-and-preview.md)和[评审记录](../reviews/2026-11-06-session-port-relay.md)。NET-02仍未完成，rc74测试签名包不包含本批变更，未正式发布。

| 检查 | 结果及证据 |
| --- | --- |
| 新HTTP场景 | 8组、27个叶用例通过：实际mTLS、二进制双向、两种半关闭顺序、合并JSON body后的DATA、认证/owner/模板/策略拒绝、丢失FINISHED、pending/live停机、清理绕过新建策略/速率、HTTP2/分块/长度拒绝、慢读时独立取消 |
| 组件并发回归 | [37组、82个叶用例/race]（历史附件已缺失，原路径：`../../results/2026-11-06-port-http-api/logs/port-api-race.jsonl`）通过，无跳过，包含HTTP、launcher、会话/策略及相邻功能 |
| HTTP/main共享回归 | 按8份HTTP/main测试源文件选择[41组、64个叶用例]（历史附件已缺失，原路径：`../../results/2026-11-06-port-http-api/logs/port-api-http-regression.jsonl`），全部通过race，无跳过；[输入和命令]（历史附件已缺失，原路径：`../../results/2026-11-06-port-http-api/logs/port-api-http-regression-inputs.json`）冻结171个Go输入，[凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-port-http-api/logs/port-api-http-regression-receipt.json`）确认全过程未变。两批统计有重叠，不能相加 |
| 构建和检查 | sandbox/main包vet通过，amd64与arm64的sandboxd、launcher、MCP三个生产命令在CGO关闭条件下编译通过，无新第三方依赖 |
| 原guest证据 | 当前Rust与QEMU输入仍符合上一批两架构各9组凭据。新HTTP测试的guest对端为脚本夹具，不能替代真实VM/vsock/API的同包验收 |

测试实际经过HTTP TLS1.3客户端/服务端，测试CA验证服务端证书且强制验证客户端证书，未带客户端证书时拒绝握手。正常Bearer和owner边界沿用原API路径；101前完成root准入，三项身份回显；101后的二进制数据经过真实Unix socket与生产launcher分发/帧桥。两种半关闭测试各传输200000字节，包含NUL和非UTF-8内容。

背压用例在客户端不读取时发送16MiB，超过实际TLS/TCP/Unix缓冲；另一新建连接因租户额度满被拒绝，独立认证DELETE仍在1秒内返回已确认取消并回收。控制对端等待原guest传输关闭后才回复终态。这里证明的是真实HTTP/Unix背压和宿主管理，guest TCP的实际行为沿用先前PID1/QEMU验证，尚不等于新整包真机结果。

API登记覆盖root open尚未回复的窗口。Shutdown拒绝新登记，取消pending/live并join处理；迟到的Hijack无法重新登记。生产main按“通道Shutdown→普通HTTP Shutdown→主程序等待结束”的顺序编译接入。测试验证handler pending/live行为，尚未做新二进制SIGTERM进程E2E，留在候选冻结后的进程验收中。

实施中补齐root握手期间的断线观察：旧创建探针会读一个字节，可能消费合并DATA，因此端口使用不读数据的epoll HUP/RDHUP观察。握手结束通过唤醒管道退出并join，避免固定等待一个轮询周期；pending API停机及合并首帧用例验证取消与数据保留。帧桥统一用于API与launcher，继续拒绝重复EOF/EOF后DATA及越界长度；异常关闭不拼接HTTP错误或伪造FINISHED。

本批组件通过的测试在内存构造v6能力；正式签名manifest验证器仍不接受v6，能力发现不声明端口支持。guest/host就绪证明、正式v6、双SDK/MCP、独立origin的HTTPS预览/HTTP/WebSocket及授权撤销仍开放。之后冻结新双架构离线候选，执行完整CI、ARM包QEMU、x64同包cold/warm与进程回归。原性能/64MiB/长稳门禁、一般安全标准、K8s暂缓与证书延期决定保持。

[阶段凭据与证据摘要]（历史附件已缺失，原路径：`../../results/2026-11-06-port-http-api/phase-receipt.json`）保存源码、原始记录和前置测试编译失败日志；最终测试已修正并通过。[清理凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-port-http-api/retirement.json`）删除217088字节重复验证记录，真实库、运行时、签名包和归档证据保留。
