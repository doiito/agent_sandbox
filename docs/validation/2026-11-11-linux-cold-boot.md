# Linux 冷启动键鼠探测的归因与修正

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

Linux cold 在 rc82 的千次真实 API 测量中为 689.767 / 734.764 / 765.008 ms（p50/p95/p99），中位数和 p95 超过 cold 门槛。[ADR-0093](../adr/0093-linux-cold-boot-initialization-probe.md)先定位启动等待，[ADR-0094](../adr/0094-headless-linux-ps2-probing.md)随后在 Firecracker Linux 固定参数中加入 `i8042.nokbd=1 i8042.noaux=1`，保留串口及原协议、限额和隔离。当前源码已实现，正式发布验收仍开放。

## 真实 KVM 诊断

使用已通过功能验收的 rc83 签名包，每次安装逐项核对全部 90 个载荷。实际内核 SHA-256 为 `a00c1f68304e83ae4e0b5afe88972ad23fda52ed1a40335611aa18faa95d1b10`，内嵌 IKCONFIG 中有 i8042/键盘支持。先以原 jailer、128 MiB/1 vCPU、新 workdir 和无网卡启动一台 pristine VM，开启有界详细串口日志；ping、prepare、绑定命令和清理均成功。

原详细日志包含一个 444.867 ms 的连续空档，结束于 PS/2 键盘注册。`initcall_debug` 没有产生可分析的函数耗时记录，故不能把该空档称为某函数的精确执行时间。第一次详细日志的 1030.061 ms 就绪耗时也含串口输出影响，不属于正常性能样本。[原始分析]（历史附件已缺失，原路径：`../../results/2026-11-11-linux-cold-boot/baseline-analysis.json`）、[实际内核配置]（历史附件已缺失，原路径：`../../results/2026-11-11-linux-cold-boot/kernel-config.json`）

在完成自评审和参数修改后，冻结一个新的静态诊断二进制，串行运行四种模式，每种一个不同的新 VM。baseline 仅在诊断实例移除新增两个参数；两种日志级别分别对照，其他 guest、kernel、资源和操作保持。四种模式均完成实际 pristine ping、一次准备和绑定命令，均清理原进程与 cgroup。

| 模式 | VMM 启动到已验证就绪 ms | 详细日志中的键盘注册 |
| --- | ---: | --- |
| 原参数，详细日志 | 1099.055 | 有，之前连续空档 420.413 ms |
| 关闭键鼠探测，详细日志 | 589.338 | 无；该键盘等待消失 |
| 关闭键鼠探测，正常 quiet/loglevel=3 | 327.133 | 正常日志不用于判定注册状态 |
| 原参数，正常 quiet/loglevel=3 | 699.348 | 正常日志不用于判定注册状态 |

正常日志对照观察到 372.215 ms（53.2%）的缩短，详细日志对照支持无用键盘探测是主要冷启动等待来源。这四个样本是归因诊断，绕过公开 API，不能计算或宣称千次分位数通过；同样不能替代资源、长稳或 mimalloc 真实收益证据。原始归档、候选/内核/镜像/工具摘要、worker 输入和 InvocationID、四个 VM 唯一性及仅两个参数差异均已独立核对。[独立对照分析]（历史附件已缺失，原路径：`../../results/2026-11-11-linux-cold-compare/verified-analysis.json`）

## 验证范围与失败保留

静态 x64 KVM 测试编译成功，7 项受影响的后端 staging、执行输入、watch/proxy、能力和协议检查在宿主通过。首轮受限执行环境有两项因 Unix socket 的 setsockopt 权限被拒绝而失败；5 项成功，完整原日志保留。未修改产品或断言，宿主重跑相同 7 项后全部通过。[首轮环境结果]（历史附件已缺失，原路径：`../../results/2026-11-11-linux-cold-compare/backend-tests.jsonl`）、[宿主结果]（历史附件已缺失，原路径：`../../results/2026-11-11-linux-cold-compare/backend-tests-host.jsonl`）

四模式工具首次上传因既有 SSH 控制连接失效而被拒绝，远端任务尚未启动。通过隐藏输入和管道使用已授权凭据重建 SSH 后，继续上传同一冻结包；两个 durable job 各仅执行一次，没有重放已完成任务。[传输失败]（历史附件已缺失，原路径：`../../results/2026-11-11-linux-cold-compare/delivery-r1-transport-failure.json`）

两套 fixture 最终独立复查均确认服务 MainPID=0、无 VM/job/cgroup、重复安装副本和临时凭据，原始结果保留；未修改其他服务、宿主 swap 或 CPU 策略。实际依赖、测试二进制和来源仍保存在项目目录。[最终宿主检查]（历史附件已缺失，原路径：`../../results/2026-11-11-linux-cold-compare/host-post.json`）

本轮没有重新构建 guest 或完整发行包，也没有重复完整功能矩阵。下一步将单次持久提交与无键鼠参数合入同一冻结宿主候选，用正常 mTLS API 验证 cold/warm 并补足正式样本，再集中完整 CI、双架构离线/QEMU 与指定机 KVM 回归。当前完整功能基线仍是 rc83；warm 门槛为 5/8/10 ms，cold 为 400/600/1000 ms，正式性能和原总目标保持开放。
