# 会话端口策略与 launcher 验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本批接续 [guest 和宿主帧通道验收](2026-11-06-guest-port-service.md)，完成 [ADR-0080](../adr/0080-session-port-relay-and-preview.md) 的会话所有权、租户策略、连接额度、清理确认和可信 launcher 转发。NET-02 仍在进行中，公开端口能力保持关闭；当前 [rc74 测试签名包](2026-11-06-code-template-rc74.md)不包含本批变更，未正式发布。

| 检查 | 结果与证据 |
| --- | --- |
| 最终定向 race | [16组、39个叶用例]（历史附件已缺失，原路径：`../../results/2026-11-06-session-port-launcher/logs/session-port-final-race-r2.log`）通过：策略11种配置、会话准入/取消/额度/未知结果/清理，以及 launcher peer/分发/数据/所有权/审计 |
| sandbox 包共享回归 | [结构化原始日志]（历史附件已缺失，原路径：`../../results/2026-11-06-session-port-launcher/logs/session-port-package-race.jsonl`）：race通过，69.578秒，254个顶层测试、437个叶用例通过，7项专用宿主/cgroup/KVM测试跳过。顶层和叶用例是不同统计口径，不能相加 |
| 回归范围与最后变更 | 包回归后，自评审补齐了端口 session/backend/签名摘要绑定及租户模板限制，仅修改端口准入和相应测试；最后受影响16组重新通过race。共享 auth、ServeLauncher、Session.Close 自包回归后未再修改。没有把这次组件回归当作最终冻结发布 CI |
| 编译与检查 | amd64、arm64 Linux 的 sandboxd、launcher、MCP 三个生产命令均在CGO关闭条件下编译通过，sandbox包vet通过；源码及检查日志见[阶段凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-session-port-launcher/phase-receipt.json`） |
| 既有 guest 证据 | 上一批双架构PID1各9组的全部guest输入摘要仍与当前源码一致，没有重跑未受影响的guest夹具；未据此宣称新增API/vsock/KVM整链路通过 |

租户 auth/v1 支持可选 `ports`，缺省关闭。例如 `{"allowed_ports":[{"from":8080,"to":8080}],"max_concurrent":8,"preview":true}` 允许端口8080、租户跨session共8个连接，并显式允许后续预览授权。端口范围须升序、不重叠、最多16段；租户额度为1..128。内置 egress proxy 的3128始终拒绝发布。旧单token默认策略不开放端口。

API进程不能通过请求字段授予根服务端口权限：启用端口的 launcher 从相同 `auth_policy_path` 独立读取策略，生产模式额外沿用可信root路径检查。每次open校验已有session所属tenant、实际backend与模板摘要、根策略的模板和端口限制；新连接同时占用租户全局槽和session槽。测试实际运行了 ServeLauncher 的策略读取路径，错误/缺少策略会拒绝启动。

每session最多8个活跃连接、256个连接ID，ID固定绑定端口且不可重放。cancel可先于open形成本地已取消占位。取消和查询不占用新建连接额度或命令锁；根策略拒绝新连接时，原owned session仍可清理既有连接。已过期、VM已退出、摘要缺失/不匹配、旧profile和后端未启用的情况均在拨号前拒绝。

FINISHED或独立info确认guest TCP关闭后才返还连接额度。open的请求可能已送达但ACK丢失时保留ID和额度；传输关闭后主动走独立cancel/info确认。2秒内无法确认时关闭原session并调用真实Go VM owner的Destroy；Destroy成功才归还未知连接额度。针对无控制回复和非法cgroup清理路径的测试证明：清理成功释放额度；清理失败保留租户和全局容量并触发原清理失败门禁。测试中的VMM没有实际启动，这里证明的是owner清理逻辑和账本，不是新候选真机清理。

launcher 使用独立协议、nonce回显和原Unix peer凭据检查。生产分发器向端口桥传入首行后原reader，合并发送的JSON+DATA+EOF不会丢失首帧。桥保留二进制、独立双向背压及应用半关闭；取消控制另开连接。原session关闭会中断端口，端口连接不能成为新owner。审计只记录连接ID、端口、身份、计数和状态；测试验证不写应用数据或nonce，审计准入失败时不拨号。

测试通过真实Unix socket、公共launcher分发器及实际ServeLauncher运行；guest对端由测试夹具实现。进入内部端口门的测试在内存中构造v6元数据，正式manifest验证器尚不接受v6，未验收真实v6签名或端口就绪证明。它们也不替代HTTP API、双SDK/MCP、HTTPS预览/WebSocket或同包KVM验收。

本批按“先设计、自评审、实施和定向测试，再对共享路径做一次包回归”的策略推进。归档168个Go输入文件和全部原始记录；删除已终止检查的重复日志副本，释放622,592字节，项目真实依赖、运行时、候选包与证据均保留。后续仍需接入签名profile及guest/host就绪证明、公共API、隔离预览、双SDK/MCP，再冻结新双架构离线候选执行完整CI、ARM包QEMU和x64同包cold/warm回归。原启动性能、64MiB和长稳等门禁保持，K8s暂缓，一般安全基线以外的增强审计不作为发布前置。
