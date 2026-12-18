# 独立监督程序的真实 API ABBA

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

指定服务器使用相同 rc82 宿主程序、已安装 Python SDK、正常 mTLS API、Firecracker/jailer、内核及限额，完成 combined/standalone/standalone/combined 四臂对照。两组 PID1 都使用 mimalloc C 3.3.2 secure=4，实际静态 C 库摘要相同，编译输入仅监督路径常量不同。两份签名镜像的文件清单只允许 agent 内容不同，公共 System helper 和其他文件一致。 [设计](../adr/0090-separate-workload-supervisor.md) · [自评审](../reviews/2026-11-11-separate-workload-supervisor.md) · [镜像比较]（历史附件已缺失，原路径：`../../results/2026-11-11-rc83-supervisor-api/image-file-comparison.json`）

四臂各有 8 个 fresh session，每会话预热 2 轮并正式执行 16 轮四操作，合计 2048 次正式 API 操作，全部成功。每种布局每操作 256 个样本。32 个会话均来自不同预启动 VM，128 MiB、1 vCPU、原请求上界 80，继续遵守 100 次限额。原 InvocationID、不可变输入、90 项安装 payload、实际签名、参考/agent/helper 摘要、session/VM/命令 ID、原始样本及分位数均已核对。 [独立分析]（历史附件已缺失，原路径：`../../results/2026-11-11-rc83-supervisor-api/verified-analysis.json`） · [最终复核]（历史附件已缺失，原路径：`../../results/2026-11-11-rc83-supervisor-api/final-verification.json`）

| 操作 | combined p50 / p99 ms | standalone p50 / p99 ms | standalone 变化 p50 / p99 |
| --- | --- | --- | --- |
| 最小 shell 命令 | 28.122 / 35.416 | 26.276 / 35.058 | −6.56% / −1.01% |
| 512 KiB 写入 | 97.840 / 108.512 | 98.453 / 110.508 | +0.63% / +1.84% |
| 512 KiB 读取 | 115.906 / 126.981 | 116.443 / 133.449 | +0.46% / +5.09% |
| 256 项目录列举 | 41.016 / 51.676 | 40.904 / 48.157 | −0.27% / −6.81% |

命令报告时长的 p50/p95/p99 为 combined 14/19/20 ms、standalone 12/18/19 ms。两份 standalone 的命令 p50 为 26.137/26.776 ms，combined 为 27.260/28.776 ms，方向一致。各臂 p99 仍有波动，其中 standalone B1 命令 p99 为 37.822 ms，B2 为 33.547 ms。文件读取 p99 的增加也完整保留，当前只认定本批稳定命令中位数改善，整体性能门禁仍开放。

## 新 VM 的首条工作负载

每个 session 创建后第一条 guest 工作负载是相同的 PID1 内存探针，未提前运行 helper/租户命令。SDK 完整耗时、命令报告时长和 cgroup CPU 前后计数另存于会话记录。每组有 16 个样本，combined/standalone 的完整 API p50 为 35.644/36.496 ms，增加约 2.39%；p99 为 39.928/40.295 ms。命令报告时长 p50 为 21/22 ms，cgroup CPU 使用量中位数为 12.099/12.649 ms，首次探针没有观察到 CPU 节流。小样本不足以归因缓存或估计稳定尾部，不能用已预热请求的收益代替首次执行。

guest PID1 的 VmHWM 中位数为 12.664/12.691 MiB，基本相同。所有 VMM 的 CPU/NUMA 允许集合与 quota 一致，观察的 OOM/OOM-kill 为零且 guest cgroup 未使用 swap。指定机为共享宿主，生产 doctor 因宿主 swap 未就绪。本批保持诊断身份，未登记为启动千次 SLO、完整生产基线或正式发布。

## 后续代码准备验证

按设计和自评审，在 ready 前以 16 KiB 栈缓冲有界读取固定监督程序，限制文件长度为 1 字节至 4 MiB，不执行程序或租户代码，文件在 cgroup 初始化前关闭，读取成本保留在 cold boot。此项针对首次代码加载这一待验证因素，尚未认定首轮差异由该因素单独导致。

修改仅涉及共享监督模块的 initialize 函数，其余监督实现逐字未变。x64 r3、ARM64 r4 均完成基础 13 组、正式管线 6 组及 1 次 helper 异常后的真实 VM 重启，新增空文件/超预算拒绝也通过。发布构建检查同步拒绝超出 4 MiB 的 helper。ARM64 r3 在沙箱内无法访问既有离线 C 编译容器，编译失败时尚无 initrd/binding/VM；日志保留，经批准访问容器后在新 r4 夹具完成。 [定向验证]（历史附件已缺失，原路径：`../../results/2026-11-11-rc83-supervisor-api/cache-read/acceptance.json`）

代码读取尚未进入新的 bundle、镜像或真实 API 性能对照。下一步构建并绑定新输入，保留冷启动与首条任务成本，完成新一轮有因的对照，再冻结候选运行一次完整 CI、双架构离线包、ARM QEMU 与指定 x64 KVM 受影响回归。当前离线包与完整功能基线仍为 rc82，完整启动 SLO、其余原始要求及正式发布继续开放。

## 副本回收

四份真实 API 夹具独立确认无运行服务、VM/job、cgroup、临时凭据或安装/参考副本。20 项参考文件逐项匹配项目保留资产，宿主引用检查通过后删除服务器参考与传输副本，回收 230,182,912 字节；本地经 287 个宿主进程检查及内容复核后删除传输包，另回收 36,601,856 字节。实际参考、agent/C 库、源归档与原始结果保留在项目。 [指定机复核]（历史附件已缺失，原路径：`../../results/2026-11-11-rc83-supervisor-api/host-post-acceptance.json`） · [本地回收]（历史附件已缺失，原路径：`../../results/2026-11-11-rc83-supervisor-api/transport-cleanup/receipt.json`）

代码读取改动的六套已通过夹具归档必要程序并核对保留资产，290 个宿主进程检查无引用后回收 12 处副本。扣除保留证据后估算净减少 76,013,568 字节。ARM64 r3 编译前失败的源码与日志仍保留，它没有启动磁盘或 VM，不计入六套通过数量。 [定向 VM 回收]（历史附件已缺失，原路径：`../../results/2026-11-11-rc83-supervisor-api/cache-read-cleanup/receipt.json`）
