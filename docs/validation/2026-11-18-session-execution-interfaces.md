# 原生会话暂停接口：本地、ARM 与产品 KVM 资格

日期：2026-11-18；[ADR-0133](../adr/0133-native-session-execution-interfaces.md)及[实现自查](../reviews/2026-11-18-native-session-interfaces.md)。新增 HTTP/gRPC、双 SDK 与 MCP 的本地、ARM QEMU及实际产品同候选cold/warm KVM资格通过；完整新发布门禁继续。

## 实现与边界

新增 POST `/v2/sessions/{id}/pause`、`/resume` 及 protobuf `PauseSession` / `ResumeSession`，完整契约由48增加到50条，原方法和字段编号保留。独立 launcher RPC、Session 状态机和 owner 控制沿用[上一轮已完成的实际 cold/warm KVM 资格](2026-11-18-session-execution-lifecycle.md)。API 使用已有会话的绑定能力；严格拒绝请求体/查询选项，验证返回会话和模板，RPC 期间不占用 API 生命周期锁。状态与续期继续按单调 revision 更新，关闭优先。

只有 Linux、已签名的指定架构 v1.16.2 Firecracker/jailer 对、backend socket 开关和 `vm_execution_control=true` 同时成立时，候选才公布 `pause_resume`；默认 false。已发布 v2026.11.17 保持原状态。新原生执行暂停仍保留 live VM、TTL 和资源，不表示持久快照或 E2B pause/connect。

Python/Node 原生 Session 增加 pause/resume 和可选 metadata revision，接受 paused 的 Info/续期。动作不自动重试或反向恢复；丢失回复时查询 Info。MCP 使用已有 owner 的绑定能力及独立两个控制槽；动作没有反向或销毁回滚，长命令和端口管理不占用这两个槽。

## 已完成验证

- 受影响的8个 Go 包 **1360 项命名 race 检查通过**，vet通过；包括 HTTP 绑定能力、跨租户、严格输入、关闭竞争、丢失确认可查，以及真实 TLS protobuf 与 MCP 独立调度。
- Python SDK **116 项**、Node SDK **95 项命名检查**及 TypeScript 声明通过。原生 live pause 与仍不支持的 E2B pause 分开验证。
- HTTP canonical/schema、独立正反例和 gRPC 生成/绑定检查通过。新增从已公开正式包按摘要提取的 **48 方法 descriptor**；原45方法 ABI pin 保持，并同时验证48方法公开基线兼容。初次附加基线调用被工具的初始 pin 拒绝；修正为附加 `release-baseline` 后，单独 race 验证原 pin 不可替换，重新执行契约检查通过。运行时/SDK字节未变化，复用已通过的大组回归，没有重复运行1360项。
- x64/ARM64 共 **12 个静态程序**编译通过，包含 API、launcher、MCP 与三个测试程序。
- ARM64 完整系统 QEMU **92 项定向检查通过**：sandbox81、gRPC1、MCP10；真实 KVM 环境测试一项明确跳过。没有网络适配器，仅启用 guest 内 loopback 验证 TLS gRPC；官方 VMM/jailer 版本探测通过。复制的 QEMU stage/initrd 已核对后回收，验证内核、实际程序与依赖保留在项目。

收据：[原始集中回归]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/local-r1/race.json`）、[接口/契约本地资格]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/local-r2/receipt.json`）、[ARM QEMU]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/arm-qemu-r1/receipt.json`）、[临时副本回收]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/arm-qemu-r1/staging-retired.json`）。

## 实际产品 cold/warm KVM

相同API、launcher、MCP程序、签名v1.16.2引擎/模板和双SDK字节，通过两条实际路线共**88项检查、8个会话、26次执行控制确认**。每条路线为原生mTLS protobuf gRPC12项、Node6项、Python/MCP26项；另有独立VMM/vCPU观察，不计入这44项。API真实运行于非root身份，launcher保留其需要的特权身份。

- Python启动的交互命令先在guest内保存变量，暂停后由Node连接相同会话、恢复并发送原stdin，原命令输出与内存值保持；恢复后的新vsock文件读取通过。
- 暂停状态跨越API心跳，Info/续期和单调版本正确；跨租户操作、暂停期间新guest操作及占用的租户容量均按预期拒绝。
- MCP暂停回复未经调用方消费便退出后，独立Info仍确认已知暂停状态；同一MCP进程的普通工作槽被同步命令占用时，独立pause/resume仍成功，原命令随后完成。
- 空闲暂停会话关闭在两秒内完成；暂停TTL到期后不能恢复，租户/物理容量回收后可创建替代会话。独立读取同一进程/lease的Firecracker状态为Paused，单个vCPU在100ms观察窗内的累计运行时间不增长；此观察不充当性能SLO样本。

原始夹具失败均保留：首轮SDK父目录缺失在提交作业前修正；随后程序目录受umask影响导致非root服务无法执行，显式0755后通过。第三轮cold全部通过，warm因误用不支持的`on_miss=wait`在启动时失败，未将整个作业改为成功。保留该cold结果并仅补测warm，改用受支持的`reject`，在每次准入前观察池就绪，不允许miss后回退cold。成功cold业务没有重跑。所有原失败/成功夹具的服务、VM、cgroup、安装副本与凭据最终独立核验已回收。

收据：[原始cold路线]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/kvm-r3/cold-route-qualified.json`）、[新warm路线]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/kvm-r4/receipt.json`）、[合并产品资格]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/product-qualification-r1/receipt.json`）、[独立最终回收]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/product-qualification-r1/independent-final-cleanup.json`）。验证入口为[真实gRPC探针](../../tests/native-execution-kvm/main.go)、[Python/MCP](../../scripts/e2e-python-session-execution.py)与[Node](../../scripts/e2e-node-session-execution.mjs)；探针额外编译了x64/ARM64静态程序，没有新增产品运行依赖。

## 未完成的门禁

E2B 历史审计依赖的旧包和原始记录曾被并行清理删除；原始检查失败保留，不改为成功，也不重建空收据。现已按精确摘要恢复**2份原包与46/56份原始记录**，独立恢复任务不重放旧VM。其余10份代码报告仍待恢复，现行E2B历史门禁未通过；固定分母34和要求28保持不变。[精确匹配观察]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/historical-e2b/scan-r2/scan.json`）、[完成恢复]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/historical-e2b/restore-r1/receipt.json`）与[原始失败]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-interfaces/local-r1/e2b-scope.json`）分别保留。

后续[端口、监听与代码上下文实际暂停回归](2026-11-18-session-pause-stateful.md)已补齐cold/warm共90项、6个会话，使用同一批生产程序与SDK。当前完整CI还受历史证据与文档链接缺失影响，未宣称新发布候选通过；这些功能资格不替代完整包与性能验收。正式发布需重新构造完整双架构包，统一引擎签名绑定并执行其自身性能门禁。原40项要求完整保留。
