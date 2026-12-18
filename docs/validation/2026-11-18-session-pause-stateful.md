# 原生暂停：代码上下文、监听与端口的实际 KVM 资格

日期：2026-11-18。依照[验收设计](../design/SESSION-PAUSE-STATEFUL-ACCEPTANCE.zh-CN.md)及[实施前自查](../reviews/2026-11-18-session-pause-stateful-acceptance.md)，实际cold/warm各45项、共**90项检查和6个新VM会话通过**。继[基础接口88项资格](2026-11-18-session-execution-interfaces.md)后，本批补齐此前未验收的有状态场景。完整新发布包、CI和正式性能资格继续独立跟踪。

## 绑定输入

API、特权launcher与SDK保持前一批通过本地1360项race、双架构编译、ARM QEMU92项和实际接口KVM的原字节；API真实以非root身份运行。使用已发布Linux代码模板的原内核、代码镜像和解释器，只重新绑定指定架构v1.16.2引擎对、SBOM与隔离测试签名。x64/ARM64均通过实际载荷摘要与签名验证，旧引擎及错误架构引擎拒绝，v8代码运行时、guest inference和agent能力字段逐项保留。真实依赖保存在项目目录，未新增产品运行依赖；ARM KVM按用户要求不做，本批不新增ARM实际暂停资格。

每条路线使用独立生产配置、TLS/租户、网络命名空间和原作业InvocationID。warm采用reject，准入前观察code profile就绪，并逐个确认三个会话的实际startup_mode；无cold回退。显式429 busy的未准入拒绝允许在有界时间内再次尝试创建，单独计数；未知传输结果、执行、暂停、恢复均不重发。此过程不是性能采样。

## 已通过的实际场景

- Python、JavaScript和TypeScript在guest内保存变量，暂停/恢复后原context ID、PID、generation及内存值均保持。执行中的Python代码先产生可观察输出，再暂停；恢复后查询原execution ID，只执行一次。暂停时的新代码、需要guest的代码查询/取消按约定拒绝。
- 原inotify监听先确认真实事件；暂停期间本地日志可读、本地停止和原宿主期限生效，新监听及文件写入拒绝。恢复后原监听ID和游标继续收到新事件，已停止监听不复活。
- guest Python上下文中的后台线程提供真实loopback TCP回显，暂停前后使用同一个连接和服务PID做二进制往返。暂停时取消会及时关闭宿主传输，端口控制返回session_paused而不伪造guest确认；暂停超过两秒活动回收预算后owner仍存活。恢复后读取原连接的真实终态及双向精确计数，取得确认后可打开新连接。
- 带代码、监听与端口的暂停会话在两秒内关闭；另一会话先建立三类资源再缩短TTL并暂停，到期后无法恢复、原监听失去owner、宿主端口流关闭。替代会话创建成功，租户与物理容量回收。
- 独立读取原进程/lease绑定的VMM状态为Paused，并确认单vCPU在100ms观察窗内累计运行时间不增长。每条路线的91项原包载荷和所有候选程序/SDK/签名输入在验收后再次核对未变；测试VM、服务、cgroup、凭据及重复安装已独立核验回收。

## 原始失败与测试修正

第一轮探针存在Python编译限制，AST解析未覆盖，尚未执行用例；改为实际compile并核对嵌入的guest程序。第二轮前23项通过，随后后台主命令与文件通道争用合法返回429；回显服务改为代码上下文中的后台线程。第三轮前35项通过，原始审计确认刻意关闭宿主流后的guest终态为failed/connection_lost，双向计数各2048字节；原探针只等待cancelled，因此失败。

最终检查接受真实completed、cancelled或仅限刻意关闭对应的failed/connection_lost，严格核对原ID、精确计数和容量回收，其他错误码仍拒绝。保存最后一次端口观察。三份原失败作业均保留为失败，没有以最终成功覆盖或重放原InvocationID。最终一次新作业cold/warm全部通过。

入口：[实际Python探针](../../scripts/e2e-python-session-pause-stateful.py)。收据：[双架构签名准备]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-stateful/prepare-r1/receipt.json`）、[原端口终态诊断]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-stateful/kvm-r3/port-terminal-diagnosis.json`）、[实际cold/warm KVM]（未随公开源码上传，原路径：`../../results/2026-11-18-session-execution-stateful/kvm-r4/receipt.json`）。

## 发布边界

公开默认暂停开关仍关闭，已发布v2026.11.17未更新。这批不验证持久快照、E2B pause/connect、OSv暂停、ARM KVM、长稳/密度或新引擎的正式千次性能。完整新双架构包需要全部模板统一签名绑定及其自身功能、5/9/15ms性能、一般安全和CI门禁。历史证据与文档缺失仍如实登记，原40项需求保持。
