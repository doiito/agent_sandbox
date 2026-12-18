# 隔离预览宿主核心验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本批于11月6日开始、11月7日收尾，实现已签名Linux v6会话的独立HTTPS预览授权、HTTP流、WebSocket及生命周期。当前[rc74](2026-11-06-code-template-rc74.md)未改变，未构建或正式发布新离线包。SDK/MCP的预览授权包装和新候选同包验收继续开放。协议见[preview v1](../contracts/preview-v1.md)，设计与自评审见[ADR-0080](../adr/0080-session-port-relay-and-preview.md)和[评审](../reviews/2026-11-06-session-port-relay.md)。

| 检查 | 结果与边界 |
| --- | --- |
| 新预览/主进程测试 | 18个顶层、20个叶用例通过，覆盖实际TLS、应用HTTP/TCP与WS、实际API/UDS launcher；guest协议端为脚本夹具，不是VM |
| 真实浏览器补验 | [Chromium 145日志]（历史附件已缺失，原路径：`../../results/2026-11-06-preview/browser-r7.log`）及[单项race]（历史附件已缺失，原路径：`../../results/2026-11-06-preview/browser-race-r4.jsonl`）：新增1个顶层测试、6组实际浏览器检查通过；Cookie、DOM/Origin、200000字节WS及撤销。与上一行合计19顶层/21叶 |
| 定向race | [最终记录]（历史附件已缺失，原路径：`../../results/2026-11-06-preview/target-race-r2.jsonl`）：sandbox58顶层/205叶、主进程2顶层/2叶，共60/207，无跳过；含旧端口、v6/就绪及36个双SDK/MCP进程脚本场景 |
| 共享路径回归 | [记录]（历史附件已缺失，原路径：`../../results/2026-11-06-preview/shared-race-r1.jsonl`）：sandbox286顶层/564叶、MCP37/46、主进程3/3，共326/613；7个专用宿主/KVM检查跳过，未算通过 |
| 补充v5负例 | [记录]（历史附件已缺失，原路径：`../../results/2026-11-06-preview/capability-race-r3.jsonl`）：在原能力测试中补齐旧v5不声明预览且POST为501；仅修改这一测试，生产源码未变，没有重复整包回归 |
| 编译/静态检查 | [凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-preview/compile-r1.json`）：全部cmd以CGO关闭在amd64/arm64编译通过，全部cmd/internal包vet通过；未重建guest/镜像 |

每份授权使用调用者已知ID，origin另外随机生成；每session最多8活跃/32历史ID、全服务1024活跃。一次性bootstrap URL交换host-only Secure/HttpOnly Cookie并303到干净根路径，GET不重发secret。测试确认跨授权Cookie、错误Origin、未知Host和保留路径被拒绝，控制Bearer/内部Cookie/Proxy凭据不进入应用，同时保留普通应用JWT与host-only应用Cookie。应用扩域Cookie、覆盖内部Cookie和跨域授权响应头被过滤。

实际HTTP测试完整回传30000字节二进制body并复用同一原生连接，流式响应在完成前已到达客户端。双向上传测试在请求尚未结束时读到ready响应，再继续写入二进制body；前端与应用均启用HTTP/1 FullDuplex。复用连接上的应用收到请求后断开而没有响应，代理返回502，应用只收到一次该请求；没有靠HTTP自动重试隐藏未知结果。

WebSocket测试将200000字节的首个客户端帧与HTTP升级头合并发送，应用的首个服务端帧同样与101合并返回，两边都未丢数据，二进制回传一致。16MiB反向输出与不读取客户端形成真实背压，API停机在1秒功能期限内关闭两边、回收应用TCP并join双方复制。此时间只验证取消/回收，不是启动性能数据。

真实并发测试用16个HTTP请求占满授权请求额度，第17个为429，上游原生连接不超过8；独立撤销可终止所有运行/排队请求。另验证活跃及非淘汰历史额度、策略收紧后继续查询/撤销、pending native握手关闭并join、空闲上游回收、授权到期、session关闭和期限不延长。root单独拒绝未授权preview_id；关闭root的preview权限后普通原生端口仍可用。root审计包含preview ID，且不含业务payload或nonce。

生产入口增加可选preview配置与单独TLS 1.3浏览器监听，API仍要求原mTLS和Bearer。配置要求独立HTTPS DNS后缀、有效通配证书、可信私钥路径；doctor与生产路径检查接入预览TLS。主进程先绑定两个监听器，任一绑定失败回收另一个；取消路径调用共享handler清理，再等待两个HTTP服务退出。测试使用真实网络和受控取消验证，不把它当作新候选SIGTERM进程E2E。

初次输入摘要脚本错误地将不存在的可选go.sum当作必需文件，没有写出摘要文件；产品测试本身通过。模块仅依赖Go标准库。保留[纠正记录]（历史附件已缺失，原路径：`../../results/2026-11-06-preview/input-audit-correction.json`），修正后对201个实际文件建立快照并补跑定向race/编译；先前共享回归仅记为功能回归，不声称其执行前已建立摘要。此后只增加v5负向断言并单独验证，生产源码摘要一致。没有因验证元数据错误而重复整包回归。

真实Chromium通过一次性跳转、host-only HttpOnly Cookie及JS覆盖拒绝、控制凭据过滤而保留应用JWT、200000字节WS、跨来源DOM/document.domain放宽/fetch拒绝、单份撤销不影响另一来源，以及session关闭。Chromium仅固定信任本次临时预览证书的SPKI；生产证书有效期/CA/hostname由此前Go TLS检查另验，不声称浏览器已验证公共域名证书。首次显式使用的旧Chromium139连data页面基线也超时，切换本机Playwright1.58配套的145后基线正常；真实浏览器还要求测试应用支持WS分片/控制帧，补齐后通过，没有修改生产代理。原始失败日志保留。

[阶段凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-preview/phase-receipt.json`）保存完整日志、输入、归档和摘要。浏览器测试单独追加2个文件，最终203份输入与前201份生产源码保持一致，仅补跑该浏览器race，没有重复整包。没有新增第三方运行依赖；Playwright/Chromium只是已安装的验证运行时，不进入应用发布包。真实项目文件保存在项目，证书/临时应用仅用于验证。Rust/PID1未修改，先前双架构QEMU证据保留；本批aarch64仅编译，不宣称新功能包已在ARM或真实vsock/KVM通过。

后续完成双SDK/MCP预览授权接口及离线手册封装，再冻结新musl/mimalloc载荷与双架构包，执行完整CI、ARM包QEMU及指定验证机x64同包cold/warm/端口/预览/进程回归。NET-02、原40项其余功能、启动性能、64MiB、真实任务分配器A/B与长稳仍开放；E2B保持28/34，未将本接口冒充get_host兼容。K8s与域名证书按用户要求延期，一般安全基线之外的增强审计不作为本轮发布前置。
