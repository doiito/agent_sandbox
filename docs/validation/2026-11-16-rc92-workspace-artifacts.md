# rc92 归档与 v8 兼容功能验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

状态：当前包完整功能、两后端池管理和四路线正式采样已核验；Linux warm p99 未达标，正在诊断，未登记新发布门禁。保留测试签名候选，原始 40 项目标尚未关闭。汇总见[功能回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/functional-acceptance.json`）。

## 修复与构建

rc91 的基础回归发现 Linux v8 的 HTTP 推理能力被旧版本判断过滤；端口和 preview 层也有同类遗漏。rc92 让签名能力与 HTTP 共用推理/端口版本规则，保留 Linux v8 的既有组合能力，OSv v8 继续拒绝。增加了真实 HTTP 端口二进制升级、preview 能力和推理私有策略组合回归，定向 race 与完整 CI 均通过。

[构建回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/candidate-r1/receipt.json`）绑定 3,904 项输入，构建后及完整功能验收时均无变化。复用已核验的双架构静态 mimalloc guest 与实际镜像，新增修复只影响 Go 能力判定和相应测试。依赖、镜像与工具均在项目目录，安装运行无需联网下载。

| 架构 | 包内文件 | 包 SHA256 |
| --- | --- | --- |
| amd64 | 91 | `e1a775359473dba19172556002098ed083a118af3e236f539a0a0a8dfa70fe9c` |
| arm64 | 75 | `02f13bc25d066fbd9a58a65e585484f98aa8fa31b0d8fe9dc862c6febb39cf8e` |

48 项原生 gRPC 与 HTTP 操作保留原 45 项 ABI，E2B 分母仍为 34。OSv 只读输入继续使用已验收的 v7 镜像；新归档能力由 Linux 基础/code 两种 v8 签名模板提供。

## 当前包功能证据

| 验收 | 结果 | 证据 |
| --- | --- | --- |
| x64 实际离线安装、非 root API/独立 grpcio | 91 文件全部核对，UID/GID 65534、mTLS/HTTP1.1/HTTP2、48 项描述符与退出清理通过 | [本地回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/rc92-installed-amd64-r1/receipt.json`） |
| ARM64 实包，无网卡 QEMU | 原 62 + 新 3 = 65 组全部通过，进程退出 0 | [ARM 回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/rc92-arm-r1/receipt.json`） |
| 原基础 KVM | 原 15 套、516 项全部保留并通过，44 项原生 gRPC 通过 | [逐项核对]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/kvm-r1/kvm-reconciled.json`） |
| OSv 只读输入，当前包 cold/warm | 两夹具 49 项、21 个唯一 job/VM，包含上限、实际只读拒绝、隔离、取消/超时与回收 | [同包核对]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/kvm-r1/kvm-reconciled.json`） |
| Linux 归档，基础/code × cold/warm | 四夹具、8 个唯一会话；每夹具 36 项主检查、6 项 Node 与 9 项 gRPC 检查通过 | [归档回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/kvm-artifacts-r1/verified-analysis.json`） |
| 独立回收 | 上述 17 + 4 = 21 个夹具的服务、cgroup、宿主引用、owner 锁、安装副本和凭据核对通过 | [基础清理]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/kvm-r1/host-post-kvm.json`）、[归档清理]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/kvm-artifacts-r1/verified-analysis.json`） |

原基础用例对照 rc81 的名单和顺序，另对一项端口能力标签的更名作显式等价映射，映射记录在机器回执中；原断言扩展为接受 v8，分母和功能语义未减少。原推理探针中新增过的 gRPC 账单/防重放检查保留，没有用较早源码覆盖这些检查。

归档检查覆盖真实 Go→vsock→Rust→workspace，安装包内 Python/Node、现代/旧版 MCP 与三项 native RPC 均参与。二进制/Unicode、多块与整体 SHA256、确定性、缓存不可变、单文件/空目录、配额、EOF/范围、跨租户、链接/FIFO/保留名、tar 开销预算及删除/关闭/TTL 全部通过。此批边界夹具明确使用 96 MiB scratch；普通基础、池和启动测试维持原配置。

ARM 的安装/控制组件与实际 guest 文件系统检查在 QEMU 中执行，真实 Firecracker 全链路由 x64 KVM 证明；ARM KVM 按用户决定不做。文件变化检测采用 inode、size、mtime/ctime 与目录集合比较，归档不承诺原子快照；实际返回字节由摘要覆盖。早期容量/时间戳夹具问题和 rc91 的真实兼容回归保留在[上一阶段](2026-11-16-rc91-workspace-artifacts.md)及[交接回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/rc91-handoff.json`）。

## 发布门禁

当前包的 [Linux 29 项基础检查及真实 pids 拒绝/补给恢复]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/linux-pool-faults-r1/verified-analysis.json`）、[OSv 原 24 项池检查和新增只读输入检查]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/osv-pool-current-r1/verified-analysis.json`）均已通过独立核对和清理。Linux 首次清理观察碰到后续 OSv 任务持有验收锁，只在其结束后重做同一只读观察，没有重跑业务；本地核对器按当前 3,904 项冻结清单验证，原冻结核对器保留。

Linux/OSv 各 [18 类当前池场景]（历史附件已缺失，原路径：`../../results/2026-11-16-rc92-pool-case-coverage/r1/receipt.json`）已完成逐项证据映射；池耗尽、真实补给失败/恢复、A/B 镜像轮转和签名过期均通过并独立清理。OSv 的 TTL 项验证一次性任务 deadline 回收，不声称支持 OSv session。Linux 轮转汇总原有旧脚本字节相等假设已修正：新增四条响应记录赋值之外，AST 与原合格脚本一致，原断言及实际 A/B 和旧会话拒绝响应均独立核验；[修正回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/linux-signed-postcheck-correction-r1.json`）保留原程序与任务。

当前包[四路线正式采样](2026-11-16-rc92-four-route-startup.md)均已结束，每条 1000 正式加 5 预热，共 4020 个唯一 job/VM、零任务失败；[本阶段回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/pool-formal-phase-r1.json`）绑定全部分析和独立回收。Linux warm 为 3.131/6.012/14.245 ms，p99 超过 13 ms；OSv warm 为 2.483/3.400/3.805 ms，已达 5/9/13 ms。Linux/OSv cold 的 VMM 到首次就绪分别为 265.818/337.053/371.153 与 60.701/82.262/104.592 ms，均达原 400/600/1000 ms。完整 HTTP 另存，不与启动时间混称。

正式控制器因 Linux warm 的门槛未过，在启动独立补给观察之前按前置条件退出 1；四条业务任务本身均成功，未重放。当前机器门禁没有登记，旧 rc90 证据保留历史身份。另按[固定诊断方案](../reviews/2026-11-16-rc92-tail-diagnosis.md)完成未跟踪/跟踪各 128+5 次采集，独立回收及原始区间分析均已通过；[诊断回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/tail-diag-r1/findings.json`）绑定 133 个完整关联窗口、15 个 launcher 线程代次、932 次同步及 83 次实际跨 CPU 返回，全部跟踪零丢失/overrun/miss。两个诊断组的局部分位数不替代正式失败。

当前功能通过不等于已发布，也不关闭其余原始需求或声明 mimalloc 的整体性能收益。K8s、ARM KVM、过期域名证书继续按用户调整延期。已确认无用产物累计回收约 2.2 GiB，其中新增回收的 [rc91 打包副本]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/cleanup-r1/receipt.json`）逐文件与保留的签名包核对，并检查当前冻结输入无依赖及宿主零引用；真实依赖与当前镜像保留。

测试期间又按完整重建摘要、当前输入无依赖和宿主零引用证明，删除四个已验收的测试标记镜像，回收 833,372,160 字节（约 795 MiB）。[清理回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/cleanup-r2/receipt.json`）保存对应补丁、基础镜像和重建方式，实际依赖及签名候选保留。

当前包 Linux warm 首轮正式千次任务全部成功，但启动 p50/p95/p99 为 3.131/6.012/14.245 ms，p99 未达到 13 ms；14 个超过门槛的样本完整保留。独立核验与清理通过，[尾延迟核对]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/linuxwarm-tail-analysis-r1/receipt.json`）显示其中 9 个主要集中在 guest 准备阶段；CPU 观测覆盖整个请求，不能据此认定因果或归因于归档/mimalloc。当前不登记新门禁，不重采到绿；其余原路线继续形成完整基线。

又逐文件核对保留签名包中的 182 项载荷、冻结清单无依赖和宿主零引用后，删除已结束测试的 rc91/rc92 两份本地安装副本，回收 2,620,346,368 字节（约 2.44 GiB）。[本地安装副本清理回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/cleanup-r3/receipt.json`）保存恢复入口；已成功的原本地验收记录保持，当前 rc92 stage、全部候选包、真正依赖和凭据证据仍保留。本轮两批新清理合计约 3.22 GiB。

发布路径另发现[历史证据绑定缺口]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/release-gate-binding-review-r1.json`）：现有正式 builder 未将已验证的历史候选强制绑定到待发候选。当前冻结测量期间未改该产品脚本，正式发布前必须补齐并验证过期证据拒绝；当前候选未发布。

[离线宿主回复等待分析]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/tail-diag-r1/host-reply-waits-r1.json`）复用原合格区间引擎和线程代次，在原始 trace 上进一步核对三条 >9ms 跟踪请求。index28 的 19.765ms 启动中，回复结束到首次读取开始的 11.386ms 窗口含读取线程 11.360ms 的 R 状态离 CPU；index124 的对应 7.892ms 窗口中，相关读取线程处于运行上下文，尚不能对应到具体 Go goroutine。另一个请求为其他离 CPU 状态。三个窗口均覆盖 CPU2–5 全部切换链；不同类型的等待不能统一归因为 guest、CFS 或 mimalloc，需要进一步观察控制面实际线程放置/配额及 Go 运行时，再选择受控干预。该追加步骤只读原始数据，没有新增业务请求。

诊断分析全部结束后，逐字节核对保留业务压缩归档、285 个宿主进程零引用，再删除 164,003,840 字节的解压 metadata trace 副本。需要重新分析时运行 `python3 build/validation/rc92-tail-diag-r1/retire-trace-copy.py restore`，不会重跑原任务。本轮新清理累计 3,617,722,368 字节（约 3.37 GiB）；[阶段回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/continuation-receipt-r1.json`）保持正式 4000 与独立诊断 256 的不同分母。

全部冻结输入核对与诊断结束后，只更新 README、需求矩阵 FILE-02 和 ADR-0122 的状态，前后正文及摘要见[文档元数据回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts-v8-compat/documentation-r1/receipt.json`）。原始候选、实际代码、依赖和启动政策未因该操作改变；3904 项无变化的结论属于修改文档之前的验收时点。文档链接、122 ADR 和 40 个需求 ID 检查通过。
