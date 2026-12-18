# HTTP路由错误契约功能验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按[ADR-0086](../adr/0086-versioned-http-error-envelope.md)与[实施前自评审](../reviews/2026-11-10-http-error-contract.md)，补齐控制API未知路径404、错误方法405的JSON信封，保留标准库Allow、认证先行、v1旧字段和v2版本边界。新增公开Go错误类型及[离线schema](../contracts/http-errors-v2.schema.json)。实际业务处理器获得原始ResponseWriter，路由拒绝向原OTLP观察记录真实状态。

这是API-01的错误契约推进，未实现gRPC或完整请求/响应schema。rc80签名包没有改变，现行完整KVM功能基线仍为[rc80](2026-11-10-kvm-rc80.md)；本次源码须纳入后续冻结候选做完整CI、ARM离线包与指定机同包验收。

[阶段合并收据]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/acceptance.json`）关联原失败、native race/编译、两架构实际进程和ARM串口，逐项核对程序与日志摘要、测试后源码差异及回收归档。

## 先失败再修复

[旧代码收据]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/before/receipt.json`）记录266项输入未变、编译成功，7个新顶层回归及扩充原OTLP状态断言共8组按预期失败。45个注册路由的错误方法全部暴露纯文本405；未知路径为纯文本404，`/v2`认证错误还缺code；原OTLP未知路由缺HTTP状态。原始JSONL、实际测试ELF字节和源快照保留，不把预期失败改记为产品通过。

生产差异仅新增错误类型/路由翻译器、接入原mux，并共用`/v2`版本边界；已有业务错误码不改。只检查空pattern的内部生成handler，404/405之外的标准重定向仍交给mux执行；正常业务仍由ServeHTTP设置Pattern/PathValue，不用测试ResponseRecorder包装线上通道。

## 本轮实际结果

| 检查 | 证据与边界 |
|---|---|
| 完整受影响sandbox包race | [366个顶层、912个命名用例通过]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/after/receipt.json`），267项输入无变化；包含SSE、端口Hijacker/101、preview和OTLP既有回归。8项KVM/宿主环境或子进程辅助入口明确跳过，不冒充KVM通过 |
| 路由/信封 | 全45条注册路由逐条比较原ServeMux的405/Allow；验证认证先于分类、v1/v2边界、HEAD、CONNECT、重定向、escaped wildcard和backend零调用 |
| schema | 项目既有固定jsonschema依赖离线验证5份实际错误响应、未来未知code正例及7个反例，不检索外部schema |
| 真实mTLS网络 | 实际HTTP/1.1与HTTP/2验证404/405/Allow、HEAD无线body及缺客户端证书拒绝；OTLP实际序列化导出404/405失败状态及有界路由，敏感哨兵未泄露 |
| 守护进程与编译 | [受影响main包race、vet和5个静态ELF]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/build/receipt.json`）通过，含x64/aarch64 API及进程探针、ARM测试程序；271项输入无变化。没有新增运行时动态依赖 |
| 实际x64 API进程 | [生产配置、require-production、UID/GID65534]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/native-process/receipt.json`）完成两种HTTP协议共10次实际请求，认证/错误/Allow/HEAD均符合契约；launcher调用0，SIGTERM后正常退出。新编译ELF，不称已签名安装包验收 |
| 实际ARM QEMU | [无NIC、1024MiB/2vCPU]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/arm-qemu/receipt.json`）完成7个顶层路由/OTLP组，无失败/跳过；随后实际ARM API以UID/GID65534运行生产配置，两协议10次请求及退出通过，launcher调用0。schema Python反例只在native验证；这不是ARM KVM、整包54组或性能证明 |

实际API摘要：amd64为`630beaedb1070fecdab8d22a0afee9ebdcdf1511a9d27e688f4770a9e8753420`，arm64为`d300ef11a7580404b072aa84f0f43f783b0f87abed9121bec00e97251d2ca383`；ARM测试ELF为`a0a1b0b4be0fa1df25e3a864c1f32a18aec378b39d887699fc3fe71f5bbc63e9`。[原始串口]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/arm-qemu/qemu.log`）保留实际ARM进程观测。生成验证凭据不属于应用依赖，私钥不进入源码/程序证据归档。

完成后回收本轮4个验证目录、23个文件。两份独有native race ELF及公有配置/init按内容归档并逐项核验，当前5个静态程序、真实依赖和原始失败/通过日志保留；宿主进程无引用、无权限遗漏后删除QEMU副本及4份临时私钥。扣除程序归档后，分配块估算占用减少82,554,880字节，约78.7MiB，元数据占用另计。这是本轮新建后回收的副本，不冒充对旧磁盘基线的额外收益。见[回收收据]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/cleanup/receipt.json`）与[实际程序/输入索引]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/cleanup/retained-inputs.json`）。

## 回归策略与开放项

本轮改动通用dispatch，因此一次执行完整受影响Go包race、main包race/vet、双架构编译和定向ARM功能；未重复Rust/镜像构建、独立registry、旧rc80全部KVM或性能批次。文档追加只检查链接、86份ADR和原40项矩阵。后续候选冻结后才执行一批完整CI与同包昂贵回归，不用当前native结果代替。

整理契约目录时发现README仍写rc52的12/34和门槛应失败，与现有矩阵不符；按具体差异执行一次[现有证据离线审计]（历史附件已缺失，原路径：`../../results/2026-11-10-http-error-contract/e2b-documentation-audit.json`），当前28/34门槛通过，未访问上游或新增兼容分数，修正文档并保留历史引用。

额外一次路由查询的开销尚未取得完整启动/吞吐证据。原warm 2/5/10ms、cold/snapshot、千次样本、64MiB完整科学任务、真实mimalloc任务A/B、长稳和其他原需求继续开放；一般安全之外不增加发布前置，K8s/公网续证继续按用户要求暂缓。
