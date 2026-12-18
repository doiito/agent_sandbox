# 持久代码worker核心功能验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本文记录R12历史验收。后续[空闲异步与输出归属](2026-11-05-idle-async.md)已以R3同源码双架构70组补齐后台Task持续执行，修正display别名策略及Node旧后台异常归属；原R12日志和源码快照保留，不改写为新语义的证据。

日期：2026-11-05；对应[ADR-0067](../adr/0067-persistent-code-worker.md)、EXEC-01/02与API-02前置工作。生产Rust管理库已实现常驻线程、持久上下文和有界执行记录，同一冻结源码在x64与aarch64无NIC QEMU通过32组实际验证。当前发布基线仍为rc70；完整语言语义、独立guest服务、launcher/API、SDK/MCP及pristine warm交接继续实施，固定E2B仍23/34，原40项和资源/性能条件仍未全部完成。

## 实现与真实路径

[code_context](../../linux-guest/src/code_context/mod.rs)由单个常驻actor线程创建并持有最多4个真实解释器Process，调用线程只通过有界命令队列交互。Process保持不可跨线程迁移，PID/进程/后代由原正式cgroup/subreaper监督器管理；测试也执行默认生产构建的/sbin/agent-init。验证器作为guest PID1调用实际Manager/Client，没有用mock或外部短命线程代替worker。

上下文有ID、generation、语言、cwd和可观察状态；默认上下文按语言保留。重启完整回收旧进程后递增generation，删除的ID不复用。执行ID在VM生命周期内去重，最近16个完成记录保留有序事件，其余保留元数据并明确报告事件已淘汰。代码、帧、环境、MIME/JSON、输出、事件、上下文及执行数量均受限。

取消优先尝试保留语言状态。Python使用已验证的SIGINT与selector唤醒；Node先通过专用管道取消异步等待，并报告当前cell的evaluating/event_loop阶段。只有明确仍处于REPL求值阶段才使用信号，避免对编译/等待阶段盲发SIGINT；无响应则在原500ms宽限后停止上下文并要求显式重启。强制停止、删除、重启和Manager关闭必须等实际cgroup/ECHILD清理；正常持久上下文本身仍继续存活。

actor通过poll等待全部语言/监督fd与stdio，命令和关闭由CLOEXEC eventfd唤醒，期限限定等待时间；不使用固定1ms空轮询。done之后再次排空stdio，再提交finished，避免刚刷新的旧输出进入下一执行。空闲期或用户后台任务的原始stdio仍是进程流，不宣称线程级输出隔离。

## 冻结矩阵

[阶段回执]（历史附件已缺失，原路径：`../../results/2026-11-05-code-worker/phase-receipt.json`）与[矩阵]（历史附件已缺失，原路径：`../../results/2026-11-05-code-worker/matrix.json`）索引R12两架构的binding、receipt、源码快照、原始日志及实际二进制。每架构16组，合计32组：

| 范围 | 实际覆盖 |
|---|---|
| 上下文与状态 | 默认Python、函数/变量持久，两个Python上下文隔离，cwd与临时环境恢复，JS/TS声明与await，语言错误、富结果、真实异步文件，四上下文配额和不支持语言拒绝 |
| 独立控制与取消 | 一个上下文CPU循环时另一个继续执行并可列举；Python CPU取消及await超时后原状态可读；JS/TS各连续三轮CPU/await/普通Promise取消后复用 |
| 生命周期与失败 | 繁忙重启/删除、旧generation拒绝、脱离进程组的后代回收、保留另一个正常上下文、ID不复用，输出洪泛及忽略SIGINT后的failed/显式重启 |
| 事件与边界 | 无效帧、重复done和旧cell display拒绝，二进制stdout/stderr，真实pandas HTML，连续18次唯一输出、有序终态、事件淘汰/游标拒绝/不重放，256次执行上限，关闭join后零组 |
| 硬寿命 | timeout_ms=0的无限执行仍因15秒硬寿命停止；在调用shutdown之前先确认全部工作负载cgroup和入口PID已不存在，防止shutdown本身掩盖过期清理缺陷 |

两架构均为TCG、无NIC、单vCPU、1536MiB；x64 PC/max、实际项目6.18.56+内核，ARM virt/cortex-a72及项目6.1内核。ARM KVM按用户要求免验；最终发行包的ARM功能、x64同包KVM仍另行验收。R12工具记录x64约132.35秒、ARM约272.36秒，包含整组任务及资产复核，不是warm启动数据，也不是64MiB证明。

科学库在ARM TCG下实际遇到默认60秒超时，日志保留KeyboardInterrupt及pandas导入堆栈。最终科学任务显式设置180秒，普通默认仍60秒，专门的超时和15秒硬寿命测试保持原条件。不能把这次功能通过解释为ARM性能达标。

两个最终默认helper均通过静态musl与mimalloc3.3.2/secure4检查：

- x64：`3bb8a02502ac33ac2822442d3d16f5c1dabc788385c207568127446312d38bc1`。
- aarch64：`6c80afc936c569d8a54e70f0fb641cacefd6bf4523233937e50b7965e3860a81`。

native Rust为管理/解析4项加原agent54项通过，4项专用环境用例忽略；不可跨线程迁移doctest通过，含验证器的all-targets clippy -D warnings通过。普通命令及主执行源码未修改，不重复不受影响的Go/API矩阵；完整新候选CI在公开功能冻结后执行。

## 发现、修复与保留证据

早期版本的Node信号监听切换丢失await中断；直接拦截emit的候选仍失败，已弃用。管道取消需先ACK，且必须明确解释器执行阶段，不能仅凭固定等待时间发信号。旧Python display闭包复用了循环变量，也已改为每cell独立闭包并校验序数。所有失败轮次保留源码、二进制和原始日志，没有降低连续取消后的状态保留断言。

另一项真实竞态是先读stdio再读done时，恰好漏掉两次读取之间刷新的输出，导致旧RUNNING标记进入下一执行。修复后增加完成前排空，并为每次执行使用唯一进入标记与连续唯一输出验证。事件解析仍验证全部已读帧，重复done不能先发布成功。

准备阶段曾出现宿主磁盘页读取阻塞：两份验证进程在/proc显示D状态及folio_wait_bit_common，分别读取实际pandas源码和libkrb5；I/O pressure同时很高。使用原进程继续等待，未重复启动，恢复后两份原始句柄均正常完成。没有改变宿主全局配置或用跳过实际库校验换取通过。

## 边界与后续

当前证明worker管理和所列核心语言行为，不等于完整E2B、公共代码服务、会话授权、SDK/MCP、代码模板发布、pristine ready或warm领取已经完成。Python空闲期后台async任务等语言语义还需在API契约验收前补测和处理，不能用变量持久代替完整语义；接口设计见[ADR-0068](../adr/0068-session-code-control.md)。完整40项、其他语言/JVM/native/WASM、64MiB、快照与生产启动门槛继续开放。

真实解释器、loader、库、CA及来源锁位于项目assets/runtimes/linux-code；本阶段仅清理已结束且归档的验证根目录/cpio与日志副本，当前发行和回滚包保留。本阶段共删除21份已结束验证目录和19份已归档小副本，16,410,217,959常规文件字节约15.28GiB；删除前无观察到的选定路径进程引用/挂载，删除后实际库封印、归档摘要和全部选定路径不存在均复核通过。精确清单见阶段回执，不把共享磁盘空闲变化当作本项目清理净收益。

```bash
python3 scripts/test-linux-workload-qemu.py --architecture amd64 --contexts \
  --work build/validation/code-contexts/worker-amd64-new
python3 scripts/test-linux-workload-qemu.py --architecture arm64 --contexts \
  --work build/validation/code-contexts/worker-arm64-new
```
