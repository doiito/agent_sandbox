# v6 签名 profile 与端口就绪证明验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本批接续[HTTP端口组件](2026-11-06-port-http-api.md)，接入Linux v6 profile、guest就绪元数据、cold/warm统一校验、能力发现及离线构建入口。源代码现支持显式v6；当前 [rc74测试签名包](2026-11-06-code-template-rc74.md)未改变，不包含新端口能力，也未正式发布。NET-02继续开放。

| 检查 | 结果与证据 |
| --- | --- |
| Rust原生 | [最终日志]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/logs/port-readiness-rust-tests-r2.log`）：library31、main56、文档编译失败用例1通过，6个VM专用测试在原生运行中忽略；[Clippy]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/logs/port-readiness-clippy-r2.log`）全部target、警告作为错误通过 |
| x64实际PID1 QEMU | [凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/amd64-r1/receipt.json`）和[串口日志]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/amd64-r1/qemu.log`）：9组通过，新增全量就绪字段和授权状态断言；实际生产helper、测试init ELF及源输入按摘要保存 |
| aarch64实际PID1 QEMU | [凭据]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/arm64-r1/receipt.json`）和[串口日志]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/arm64-r1/qemu.log`）：同样9组通过，ARM KVM按用户要求不列为前置 |
| Go/race定向回归 | [原始记录]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/logs/port-readiness-go-race.jsonl`）：162个顶层测试、392个叶用例通过，6个专用宿主/KVM测试跳过。覆盖v6及旧签名/profile、发现、代码/目录/proxy组合、后端交换、warm pool、会话与SBOM |
| 签名CLI进程 | [7个额外叶用例/race]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/logs/port-readiness-cli-race.jsonl`）通过：端口v6、代码/端口组合、旧v4/v5及非法特性/运行时。调用真实CLI主函数的子进程写出manifest与Ed25519签名，再校验修改后签名失败；项目实际加载器另验收v6有效/修改/旧协议负例 |
| 编译和构建工具 | amd64/arm64的sandboxd、launcher、MCP、manifest工具、SBOM工具在CGO关闭条件下编译通过，相关Go包vet通过；发布shell语法、模板Python语法/帮助通过。未构建新完整离线包 |

两架构均通过真实PID1、无NIC的loopback TCP，检查pending→session、准备绑定、一次性job撤权、错误binding、shutdown、租期到期和并行命令。就绪数据严格比较revision、协议、5004端口、IPv4 loopback目标、状态及所有额度。这里以Unix socket注入生产服务，不是实际vsock证明，也不替代新候选同包KVM。夹具内存256MiB，总耗时约5.68/4.68秒，均不是产品内存或启动性能数据。

宿主实际后端交换的65个场景覆盖cold ping、warm probe、session/job prepare及绑定后ping，拒绝缺字段、错误状态/目标/版本/协议/端口/额度和未知字段。所有检查从统一ExchangeSession进入，cold创建和warm池不会因只有ok而接受没有端口服务的guest。job成功准备后必须没有端口授权；它既不能报告session服务，也不能使用预热池的pending状态冒充授权。

v6仅限Linux，必须显式port-forward-v1，可独立组合已有code/watch/proxy，原v1..v5语义保留。代码能力继续要求固定code-runtime及CPU基线，非代码profile拒绝code-runtime。8种组合在一个测试内部检查，不记作8个独立顶层测试。真实签名和项目加载器检查确保特性改变需要重签；即使重签，旧协议也无法取得端口能力。

模板原始能力仅在签名v6、摘要和backend标志均有效时声明TCP端口，包含8条活跃连接、256个ID、16KiB帧、64MiB方向额度和300秒上限。租户发现结果复制并过滤白名单、剔除3128，独立返回租户连接额度；缺省/无可用端口时关闭能力并去除方法。尚未验收预览，发现中的preview仍为false。保存的原session能力不被过滤结果改写，因此收紧准入策略后仍可查询/取消。

离线构建新增显式 `RELEASE_PORT_FORWARD=1`，缺省0；检查所选musl/mimalloc产物中的端口模块和main源码摘要，与实际镜像helper一致后才传递签名特性。代码模板的`--ports`只在显式开启时选择v6；旧流程仍生成v4/v5。额外模板SBOM支持端口v6及代码/端口v6，并绑定镜像；代码模板继续绑定运行时清单。实际生产musl/mimalloc、镜像和完整包要在后续候选重建，当前不以脚本语法或单元测试代替载荷验收。

首轮原生测试保留了一次既有额度夹具的BrokenPipe：超额输出可以在客户端发送EOF前合法结束连接。修正夹具先完成输入半关闭，再验证恰好4字节和第5字节超额，保留原门槛与字节断言，未改变产品转发语义。最终原生、Clippy与双架构QEMU通过，原始失败记录仍在归档中。

[阶段汇总]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/phase-receipt.json`）保存177个Go/构建输入、两个实际QEMU源快照与ELF、原始日志及全部摘要。[清理记录]（历史附件已缺失，原路径：`../../results/2026-11-06-port-v6-readiness/retirement.json`）在进程终止、摘要归档后删除两份可重建QEMU目录及重复日志，释放28,770,304字节；真实库、运行时、内核、旧签名包和证据均保留。

后续继续原生Python/Node SDK及MCP、独立origin的HTTPS HTTP/WebSocket预览与授权回收，然后冻结新离线候选，运行完整CI、ARM包QEMU、x64同包cold/warm/vsock和进程SIGTERM回归。原启动性能、64MiB、长稳等门禁保持；一般安全基线之外的增强审计不作为发布前置，K8s暂缓，域名证书验收仍按用户决定延期。
