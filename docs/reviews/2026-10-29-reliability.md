# 第一轮自评审：任务取消与结果边界

设计基线：ASSESSMENT、ADR-0001～0004、REQUIREMENTS、TEST-STRATEGY；检查对象 `ce9a428` 的现有通路。日期：2026-10-29。本评审由实现作者执行，不是独立安全认证。以下发现先于本轮修复/验证记录。

| 发现 | 级别 | 证据与影响 | 计划修复与验收 |
|---|---|---|---|
| RV-01 | High | LauncherClient.exchange 只在 ctx 有 deadline 时 SetDeadline；HTTP context 取消并不关闭已连接 socket。客户端断开后仍耗用 VM 和并发配额直至 TTL。Timeout 字段也未用于 Run。 | context 取消关闭连接，设置有限缺省 timeout；进程集成断言取消后及时终止 VM/回收目录/归还容量。 |
| RV-02 | High | Linux Exchange 在 CONNECT ack/read result 阶段依赖 SetDeadline；cancelExchange 并不能打断已经阻塞的 read。 | 每次连接随 ctx 取消关闭，ack 与 result 有界；伪 vsock server 在 ack/result 挂起时验证取消即时生效。 |
| RV-03 | High | manager 从 VMM 串口和 vsock 混合 buffer 提取结果，串口可伪造结果或占满 buffer 导致真实结果丢失。 | Linux/control channel 从 Exchange 单独提取结果，串口诊断有界且不能影响结果权威；对抗用例证明串口成功+控制通道失败不能被接受。 |
| RV-04 | Medium | NewSingleTokenAuthenticator 空 token 会构造空字符串摘要，Authenticate 拒绝空 bearer 但返回配置错误不清晰。 | 空配置返回 nil 并以 503 fail closed；保留未授权与未配置的区别及回归。 |
| RV-05 | High | linux-guest 在主进程返回后直接 join pipe 线程，后台子进程可能持有 pipe，导致等待 host timeout；setsid 后代可逃离进程组。 | 单任务 guest 结束时清理全部用户后代，pipe drain 必须有 deadline；列 EXEC-01 后续专项，不把 host 最终 kill 算正常执行完成。 |
| RV-06 | High | audit 仅执行后 fsync，磁盘故障时任务已经运行；doctor 不持续检查 manifest 窗口；长时间存活可能越过有效期。 | 前置持久审计和运行时制品有效性门禁；列 OBS-02/SEC-05，必须在生产最终验收前修复。 |
| RV-07 | Release gate | 历史文档只有摘要，当前指定 host swap 已启用，原证书过期；缺 ADR/RTM/CI。 | 当前证据重新生成；原证书验收按用户要求延后；不将诊断通过计作生产 ready。 |

本轮先处理 RV-01～04 和相应自动化，RV-05/06 保持开放并继续推进。修复完成后追加用例、命令与结果；不得把计划表作为通过证明。

## 修复复核

RV-01：LauncherClient 对没有 deadline 的请求同样设有限超时，并用 context.AfterFunc 关闭连接。`TestLauncherClientInterruptsBlockedResponse`、`TestLauncherCancellationReapsVMAndReleasesCapacity`、真实 HTTP 断连测试及单 slot 真 KVM 后续请求/零残留通过。

RV-02：vsock 的 ack/result read 随 context 取消关闭 socket；ack 用有界 ReadSlice 并检查合法端口。ack/result 两种挂起的取消测试均通过。

RV-03：控制通道结果与串口 buffer 分开保存/校验；串口诊断仍受总输出限额。串口伪造成功而通道失败、通道返回 guest_error、串口 flood、通道挂起等定向回归通过。真实 Linux API 返回 job ID/协议绑定结果，OSv 当前串口通路仍未晋级生产。

RV-04：空 token 配置返回 nil authenticator，受保护 API 返回 503；回归通过。

RV-05/06 仍开放。新增观察 RV-08：launcher unit 的 Type=simple 不表示 socket 已 ready；移除自动重启的测试 fixture 首次启动时 API 先于 socket 退出。现有生产 unit 的 Restart=on-failure 可恢复，但仍需补启动就绪/超时的专项设计和回归，不能把串行手工启动当作此问题已解决。

完整结果和测试范围见[本轮验证记录](../validation/2026-10-29.md)。复核不覆盖尚未实现的 OSv vsock、完整生态、长稳或独立安全审计。

RV-05/06/08 的后续修复和剩余范围见[第二轮自评审](2026-10-29-supervision.md)；上述开放状态保留首轮时点。

## 配置根信任补充评审（RV-09）

发现：`LoadConfig` 严格解析 JSON，但未验证生产配置文件路径及文件所有权；`osv-sandboxd` 仅按文件内的 `production` 字段决定是否进入非 root API→launcher 模式。正式 systemd unit 未使用强制生产模式参数。若配置路径或文件意外对低权限主体可写，攻击者可替换信任锚、策略，或把 API 切回进程内 manager。严重性：High；该发现独立于签名镜像内容校验。

修复设计：按 [ADR-0002](../adr/0002-host-enforced-isolation.md) 验证生产配置的原始绝对路径逐级无符号链接、root 所有且不可被组/其他用户写；正式 API unit 传 `-require-production`，配置内字段变为 false 时启动即失败。launcher 已显式拒绝非生产配置，仍须共同执行路径信任验证。定向测试覆盖受信 root 路径、可写配置、可写父目录、符号链接及强制模式拒绝；最后复核 unit 语法和项目 Go 测试。测试结果在实现后追加，不把上述设计计为已通过。

复核：实现路径验证和 `-require-production`，正式 API unit 已带该参数。Go 定向测试及项目 `cmd/internal` 测试、vet 通过；指定服务器 4/4 拒启/unit 校验通过，证据见[配置根信任记录](../validation/2026-10-29-config-trust.md)。此修复关闭低权限路径替换可改变生产配置的入口缺陷；配置文件更新仍须由 root 受控发布，动态重载不在本轮契约。
