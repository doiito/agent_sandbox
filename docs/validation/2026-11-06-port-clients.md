# 原生端口双 SDK 与 MCP 组件验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

接续[v6签名与就绪证明](2026-11-06-port-v6-readiness.md)，本批实现Python、Node的原生双向端口客户端，以及MCP持久通道和退出管理。两SDK继续零外部运行依赖；MCP复用项目Go帧校验器。当前[rc74测试签名包](2026-11-06-code-template-rc74.md)未改变，不包含本批端口能力，NET-02和正式发布仍未完成。

| 检查 | 结果与证据 |
| --- | --- |
| Python完整回归 | [日志]（历史附件已缺失，原路径：`../../results/2026-11-06-port-clients/python-all-r1.log`）：92个测试通过，含11个新增端口测试及v6代码能力回归 |
| Node完整回归 | [日志]（历史附件已缺失，原路径：`../../results/2026-11-06-port-clients/node-all-r1.log`）：71个具名测试全部实际执行；固定TypeScript编译器校验声明及正负调用用例通过 |
| sandbox端口定向race | [原始JSONL]（历史附件已缺失，原路径：`../../results/2026-11-06-port-clients/sandbox-race-r1.jsonl`）：42个顶层测试、187个叶用例通过，无跳过。包含已有guest宿主帧、会话策略、launcher、HTTP、v6/就绪及新增HTTP客户端和SDK/MCP进程链路 |
| MCP全包race | [原始JSONL]（历史附件已缺失，原路径：`../../results/2026-11-06-port-clients/mcp-race-r1.jsonl`）：37个顶层测试、46个叶用例通过，无跳过，覆盖既有协议/代码工具及7个新增端口管理测试 |
| 真实mTLS/进程链路 | 包含于sandbox的TestPortSDKMTLSAPIAndLauncher：Python和Node各8组，MCP现代/兼容协议各10组，共36个实际脚本PASS标签；经过生产API和实际UDS launcher，guest端为脚本夹具 |
| 原有stdio子进程 | [汇总]（历史附件已缺失，原路径：`../../results/2026-11-06-port-clients/mcp-stdio-r1.log`）：14项通过，含官方schema、mTLS/bearer、代码、取消、EOF及SIGTERM/阻塞stdout；API为一次性mTLS mock，非VM |
| 双架构与静态检查 | [编译凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-port-clients/compile-r1.json`）：CGO关闭的amd64/arm64全部cmd编译及受影响sandbox/MCP包vet通过；207份冻结输入在测试和编译后摘要不变 |

Python和Node提供`session.ports.open()`及无需打开的`connection(port,id)`，句柄的write、close_write/closeWrite、read_frame/readFrame、info、cancel和close遵循[同一合同](../contracts/port-tunnel-v1.md)。每次写入1..16384字节，每次读取一帧，独立读写直接传递背压；收到应用EOF仍须读取FINISHED，且另一方向可继续发送。没有无界后台输出队列，也不隐式累积整个响应。绑定、帧长度、方向、状态、错误码和终态字节计数均检查；截断/缺失终态不当成功。

open先保留已知ID，错误携带连接句柄，不重试POST或DATA。info/cancel不等待DATA锁、不依赖重新发现新准入能力；cancel-before-open阻止迟到拨号。握手及总期限独立，总期限包含握手且在无人读写时也关闭本地通道。close只关闭本地传输，guest清理仍由root的原确认/销毁门禁执行。Node错误携带的句柄不参与普通错误枚举，句柄inspect/JSON只包含ID与端口，避免输出控制凭据或TLS对象。

MCP新增7个端口工具，通道由单个MCP连接持有，最多8条活跃传输和256个本地ID，原ID不复用。已确认终态、总期限或本地close释放本地传输容量；不会据此擅自返还guest物理额度。pending/live退出、RPC取消、输出失败和进程EOF均关闭通道，读写中断不重放。info/cancel/close有额外2个有界控制RPC槽。实际进程测试将max_in_flight设为1，以第二个工作RPC收到并发拒绝确认工作槽已满，再验证取消仍可执行；现代与兼容协议均通过。

端口调用独立于新VM目录发现：open读取原session绑定能力并仍经过root准入；info/cancel保持原认证与ID绑定。已有v6但停止新准入的模板仍可发现owner工具。代码客户端原先只接受v5，本批补齐合法v6组合，并继续验证代码运行时；旧v5代码行为通过完整回归。

实际TLS链路覆盖204800字节任意二进制回传、两种EOF顺序、缺失FINISHED后的查询、独立取消、静默总超时、取消占位。另以16MiB反向输出和不读取的SDK/MCP创建真实背压，夹具确认生产者尚未写完时独立取消在1秒内完成。pending握手超时及MCP取消通过已知ID继续确认；MCP进程退出后独立API确认其原通道终态。这些时间断言只约束取消/清理功能，不是原启动性能门禁。

新增Go HTTP客户端复用相同帧校验，拒绝错误101身份/Upgrade/HTTP版本及不支持双向的body；普通请求期限和发起RPC取消只影响握手，成功通道由独立期限拥有。其测试在已取消发起context且超过普通HTTP请求期限后继续完成双向EOF和FINISHED。MCP管理测试另覆盖并发额度、256 ID上限、无人读写的期限回收、阻塞方向与独立控制、ACK丢失后不重放及错误控制证明。

首轮Python socket关闭验证在受限沙箱中因shutdown被拒而挂起，停止该验证进程后，在允许本地socket操作的环境通过；保留超时线程栈。新增TLS夹具最初使用root的零租期，能力刷新后正确被API判为过期；修正夹具的有效root租期，没有放宽产品校验。初次Go编译的导入/夹具类型遗漏及原始失败日志同样保留。最终冻结后所有测试进程已结束。

[阶段凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-port-clients/phase-receipt.json`）记录源码、日志和编译摘要。本批未新增第三方运行库、未构建新镜像/离线包，也不把脚本guest当作真实vsock/KVM。Rust/PID1源码未改，先前双架构QEMU证据保留；新生产musl/mimalloc载荷、ARM包QEMU和x64同包KVM要在完整候选冻结后验收。隔离HTTPS预览及WebSocket仍待完成，E2B仍为28/34；原启动性能、64MiB、真实任务分配器A/B和长稳等门禁不变。K8s和域名证书按用户要求延期，一般安全基线之外的增强审计不列为发布前置。
