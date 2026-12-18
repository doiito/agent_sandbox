# 会话端口转发实施前自评审

日期：2026-11-06；范围：[ADR-0080](../adr/0080-session-port-relay-and-preview.md)；状态：guest、PID1、宿主帧通道、会话策略、launcher、HTTP及v6/就绪实施及自复核完成，SDK/MCP/预览和新同包验收待完成。证据见[guest组件](../validation/2026-11-06-guest-port-service.md)、[会话/launcher](../validation/2026-11-06-session-port-launcher.md)、[HTTP](../validation/2026-11-06-port-http-api.md)和[v6/就绪](../validation/2026-11-06-port-v6-readiness.md)。

| 发现 | 处理决定 | 复核证据 |
| --- | --- | --- |
| 单次 HTTP fetch 无法承担 TCP、流式响应和 WebSocket | 使用独立全双工帧协议；半关闭与终态分开 | guest真实二进制TCP和双架构各9组PID1通过；宿主帧通过；HTTP/WebSocket入口待接入 |
| TCP 地址由调用者输入会形成宿主/邻居代理 | guest 只拨同一 VM 的 IPv4 loopback；root 再校验端口权限 | 地址字段/错误端口负例及无NIC VM通过；root独立读取策略，默认拒绝、范围/模板限制及3128拒绝通过 |
| pristine/one-shot 或过期会话可能提前获得服务 | PID1 显式授权，原 binding 和期限；撤权不可重新开启 | 原生与两架构PID1的pending、错误binding、one-shot、TTL、撤权均通过 |
| 慢读、未完帧、数量上限和退出可能遗留 worker | 非阻塞 poll、固定缓冲、独立总/空闲期限、上限8、回收后归还物理槽 | 原生19项端口核心测试含真实TCP背压、独立取消、HUP、额度/ID复用、部分帧和回收；Go race通过 |
| 取消中断输出帧会把后续终态JSON混入应用DATA | 只在帧边界写FINISHED，中断帧关闭连接并按已知ID查询info | 真实小socket缓冲强制部分写，取消后无JSON拼接且1秒内回收；宿主不把截断当成功 |
| TLS CloseWrite 不等于应用 TCP half-close | SDK/API 使用显式 EOF 帧；FINISHED 前先关闭 guest TCP | guest及宿主双向半关闭/取消/计数通过；API和SDK待接入 |
| guest 网页与 API 或其他租户同源会共享浏览器状态 | 每授权独立 origin，独立预览入口；不透传控制凭据，隔离授权 cookie | 待宿主/浏览器入口及 WebSocket 检查 |
| 只按新连接入口权限检查可能忽略撤权或 session 关闭 | 根会话、预览授权和每条连接共享取消链；不占用命令锁 | 会话/launcher关闭、过期准入、错误tenant与无新准入策略时清理通过；预览撤销及同包kill/TTL待完成 |
| 中间测试通过可能被误算作正式能力/兼容 | 发布能力在全链路完成后声明；E2B固定分母和旧证据不变 | 待新候选冻结 CI、同包验收 |

本次保留普通认证、租户隔离、签名/摘要、资源与清理要求，不把增强漏洞扫描或独立安全认证加入前置门禁。

宿主会话实施前补充自评审：根服务重读相同auth策略，避免仅依赖API字段放行；默认关闭并固定拒绝内置3128，防止预览变成公开代理。租户槽不能随HTTP断开直接返还，ACK丢失需保留ID并确认guest终态；2秒内无法确认时销毁VM，销毁失败不返还。取消占位、并发open/cancel、额度饱和时清理、租户跨session额度、owner关闭和清理失败列为定向测试。launcher首行后的缓冲必须传入数据桥，防止合并发送的首帧丢失。上述补充已由16组39叶用例/race验证；sandbox包回归通过，7项专用环境检查跳过，范围见会话/launcher验收。

实施后自复核补齐：端口准入除检查manager的模板能力，还显式比较session/backend/签名摘要，并应用root端租户模板白名单。对应错误绑定、被移除模板的新连接拒绝及清理允许用例通过。v6正式profile与guest/host就绪证明尚未接入，因此没有公开能力或发布声明。

HTTP实施前自评审：使用HTTP/1.1 Upgrade及显式EOF帧，避免TLS物理半关闭导致反向流丢失；复用原reader保留body之后已读入的DATA。101前完成认证、owner/能力/策略和root准入，101后只写有界帧。速率/新建额度耗尽不阻塞查询取消。HTTP2、非法ID/端口/JSON/分块请求在拨号前拒绝。升级连接不能依赖普通HTTP Shutdown隐式清理，必须在root open之前登记并覆盖停机竞态；主进程等待清理完成。测试需使用真实HTTP/TLS连接检查合并首帧、双向背压、独立取消、未确认断线和pending/live停机；能力仍在完整profile/SDK/预览验收后声明。

HTTP实施后复核：上述27个HTTP叶场景和相邻HTTP/main回归/race通过，冻结171项Go输入。根open阶段采用不消费DATA的HUP观察，完成后以管道唤醒并join；合并首帧和pending停机均通过。普通测试的首轮编译错误修正后保留原日志。正式profile和真实vsock尚未验收；主进程的SIGTERM流程已编译接入，进程E2E待候选冻结；没有扩大组件测试结论。

v6实施前自评审：不能因协议升级丢失已有code/watch/proxy能力，也不能允许没有代码特性的profile携带code-runtime；应检查真正签名和修改后验签失败。就绪不能等同于ok或线程对象存在：过期、撤权、已退出监听不能报告；warm pristine需pending，tenant session需session，one-shot需无端口授权。统一后端交换覆盖所有cold/warm路径，避免只测一个帮助函数。验证按原生Rust、双架构实际PID1、Go签名/manager/交换/发现及受影响profile回归推进，完整CI与实际发布同包仍留到完整候选。

v6实施后复核：8种特性组合、旧profile隔离、真实CLI签名/项目加载器、65个实际后端交换场景和租户发现过滤通过，双架构实际PID1各9组验证完整元数据与授权状态。回归162顶层/392叶通过race，另补7个CLI子进程race；6个专用宿主/KVM测试跳过。SBOM和构建入口保留显式开关且缺省关闭，旧包未重签。既有超额夹具的EOF发送竞态修正后保留失败日志及全部断言。新生产载荷、SDK/MCP、预览及整包门禁仍未完成。

SDK/MCP实施前自评审：有界帧接口保留真正双向TCP能力，不隐式吞掉反向数据。禁止把SSL物理半关闭当作应用EOF；底层reader必须保留101后已缓存字节，流量仍受每方向计数和绝对期限约束。独立控制调用不能等待DATA锁；部分写/读或未知ACK绝不重放。计数仅代表交付传输而非应用消费。既有代码客户端硬编码v5，应同时接受合法组合v6并保留运行时校验。测试先覆盖实际TLS和异常路径，再补MCP连接退出、RPC取消和容量管理；新生产载荷与正式发布门禁留到完整候选冻结。

SDK/MCP实施后复核：发现普通RPC槽全部被端口read占用时，取消会被MCP并发门槛挡住，新增独立2槽清理通道；实际max_in_flight=1的现代/兼容进程验证工作槽拒绝后仍能取消。无人读取的到期/终态通道显式释放本地槽并清空传输引用，远端物理容量仍由root确认。36个实际mTLS链路场景、并发额度/历史上限/ACK丢失/坏终态、双SDK完整回归及79顶层/233叶race通过。Node句柄的普通错误枚举、inspect和JSON不输出凭据。首轮受限socket验证与零租期夹具失败保留，修正验证环境和夹具后未改产品门槛。207份冻结输入不变，x64/ARM编译和原有stdio/SIGTERM回归通过。结论限SDK/MCP组件；预览和新同包验收仍开放。

预览实施前自评审：随机origin与调用者ID分离，避免重新使用旧浏览器origin；控制记录32/session、活跃8/session及1024/service有界，响应丢失后不重发secret。一次性URL仅换host-only HttpOnly cookie，过滤内部cookie、控制Bearer、Proxy-Authorization和扩域Set-Cookie；普通应用认证仍可工作。这里不把HTTP响应过滤夸大为改变浏览器公共后缀规则，控制授权依靠__Host cookie及每grant摘要绑定。标准Transport会对某些复用连接错误自动重试，需请求级trace在再次取得连接前取消并在再次GotConn时关闭，测试确认应用只收到一次。HTTP/WS使用已实现的端口通道；撤销必须覆盖尚未ACK的open和空闲上游，也必须中断已劫持前端并join双方复制。先检查配置/TLS、授权与并发生命周期，再检查真实HTTP/WS链路；不得以控制接口通过替代整包功能验收。

预览宿主实施后复核：18个新增顶层/20叶通过实际TLS、应用TCP/HTTP、WS和生产API/UDS launcher夹具；guest协议端为脚本，边界明确。HTTP/1前端显式FullDuplex，上传未完成时先读到响应；连接复用后的未知请求只到应用一次，WS双方合并首帧及200000字节回传无丢失。16MiB慢读与16个在途请求的独立取消、pending拨号、空闲连接、session关闭及双监听器退出通过。60顶层/207叶定向race、共享路径326/613一次回归和双架构编译/vet通过；7个专用宿主/KVM项未运行。初次摘要记录因可选go.sum缺失未创建，修正为实际文件后补跑定向及编译，不重复整包；再单独补齐旧v5负例，生产源码未变。预览授权的SDK/MCP包装、真实浏览器/同包进程及新候选门禁仍开放，原性能要求未改变。

浏览器补验复核：Playwright配套Chromium145实际通过6组Cookie、来源、二进制WS和撤销检查，合计新增测试推进为19顶层/21叶。先验证data/直接应用基线，排除旧139不匹配；测试应用补齐浏览器WS分片，代理生产源码未变。测试仅以当前临时证书SPKI信任本地TLS，未扩大为公共域名证书证明。追加测试/脚本2文件形成203输入并单项race，未重复共享回归。真实浏览器本地行为已覆盖，SDK/MCP包装、新候选及同包进程验收继续开放。

预览客户端实施前复核：Python/Node新增一次创建及已知ID引用句柄，创建异常保留ID，GET不接受bootstrap secret，DELETE只报告授权状态；不因上下文退出自动重建或撤销。MCP的preview.create/info/revoke采用API会话拥有的授权，不注册为MCP数据通道，不在进程退出或RPC取消时自动回滚；info/revoke使用独立控制额度并跳过新建目录发现。响应绑定protocol、SID、ID、port、origin、期限及固定状态，创建URL只可指向返回origin的固定bootstrap路径。离线包纳入该使用手册并由原签名文件清单覆盖，验证创建未知/策略收紧/多MCP进程及真实mTLS到launcher链路。

预览客户端实施后复核：已知ID句柄和一次创建语义通过，丢失ACK不重放/不自动撤销，GET拒绝secret和修改绑定，纳秒期限正向负向通过。MCP普通槽占满仍可info/revoke，RPC取消不返回响应、不回滚会话授权；跨进程重连清理及现代/旧协议均通过真实mTLS/launcher链路。整包仍未生成，不把脚本guest算作vsock/KVM。打包手册由原签名文件清单覆盖，安装内容断言通过。原NET-02同包与性能/64MiB门禁保留。

rc75最终同包复核：两架构各44组实际helper QEMU与ARM包48组通过，x64七个独立夹具通过且每次核对79个安装文件。真实端口/预览cold/warm各28项包含双SDK、MCP二进制、跨VM/租户/来源、HTTP/WS及生产API SIGTERM。三项测试脚本修订处理签名协议版本、合法脚本启动与输出分帧；完整CI的产品/打包输入保持一致，五项已通过回归复用。就绪行实测使用1或2帧，最终有界累计通过。测试签名包不代表原40项发布门槛已全部达成。
