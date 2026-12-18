# 2026-11-05：宿主代码接口与双架构取消竞态验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

状态：宿主控制面定向验证通过；对应[ADR-0070](../adr/0070-owner-scoped-code-api.md)，[实施复核](../reviews/2026-11-05-host-code-api.md)。证据目录为[results/2026-11-05-host-code-api]（历史附件已缺失，原路径：`../../results/2026-11-05-host-code-api/phase-receipt.json`）。当前已发布基线仍为rc70，E2B保持23/34、要求28项尚未达到。

宿主新增上下文create/default/list/info/restart/remove及执行submit/page/cancel九条路由，经独立launcher短连接转发。请求携带已知ID、generation与原owner身份，执行断线保留记录且禁止重放。签名Linux v5 profile绑定解释器版本、脚本/运行时摘要、预启动语言和CPU最低特性；旧模板返回501。启动ready只检查初次冷启动或pristine/prepared交接，普通心跳允许上下文已被使用或重启。

20个新增顶层Go用例覆盖严格类型/空值、输入预算、保留JSON精度、分页终态、取消占位、准备身份、伪造结果、连接取消、签名、CPU/能力发现、执行ID保留、额度/租期、九路由owner和entrypoint策略、同步锁被占用时独立控制、旧模板及修改前后审计失败清理。`go test -race ./internal/sandbox ./cmd/osv-artifact-manifest -count=1 -timeout=180s`完整包通过（60.459s），`go vet`通过。此处真实Unix连接和HTTP handler覆盖宿主控制流，VM响应为测试夹具。

发现取消可以先于延迟提交到达，guest现为未知执行ID保留有界取消记录：查询为cancelled/failure=cancelled_before_submit，只有finished而无started；后来同ID提交拒绝，不执行源码。它共用原256执行ID及16条完成内容保留额度。为这个正式guest变更，重新执行同33输入、包含实际main处理器/监督helper/解释器的双架构QEMU，每架构16组共32组全部通过。包含取消占位、其他运行任务不被该取消影响，以及此前全部15组真实ext4、并发shell/inotify、语言持久化、超时和独立租期回收用例。

两架构无NIC、TCG、1vCPU/1536MiB；x64项目6.18内核，ARM匹配模块的Debian6.1.0-50内核。canonical脚本直接完成ARM模块闭包加载及磁盘次序，无本轮手工探测替代。运行和输入复核计时分别74,883.249ms及126,099.471ms，不当作启动性能。服务传输仍注入Unix，未接受真实vsock5003/KVM或64MiB。

Rust原生11+55=66项通过，5项需VM环境忽略；不可跨线程迁移的compile-fail doctest通过，all-targets/workload-validation clippy通过。两个默认helper及两个实际PID1 Rust测试ELF均通过静态musl+mimalloc3.3.2、secure4检查；Python/Node继续用各自运行时分配器，不宣称统一性能收益。

归档日志、输入、两个架构的helper和测试ELF、ARM wrapper/模块并复核摘要后，删除本轮两个已结束QEMU目录，清除1,709,195,677字节约1.592GiB生成副本；共享盘其他写入存在，不声称净空闲增长等于此值。两套真实runtime inventory在删除前后完整核验相同，项目内真实依赖及当前发行/回滚均保留。

未完成：两SDK/MCP、签名代码模板和最终离线候选、完整候选CI、指定x64服务器同包cold/warm与实际vsock、ARM新候选离线安装、启动性能和64MiB；完整40项保持开放。
