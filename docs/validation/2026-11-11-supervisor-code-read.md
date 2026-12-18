# 监督程序代码读取的独立因素对照

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0090](../adr/0090-separate-workload-supervisor.md) 在 106 指定服务器完成 baseline / primed 的真实 KVM API ABBA。128 个 fresh VM 会话、2048 次正式四操作、1024 次预热操作和 128 次独立首条探针全部成功。首次探针的 VMM CPU 用时中位数减少约 10.9%，完整 HTTP 耗时中位数仅减少 0.44%；稳态四操作差异较小。这支持把有界读取保留为候选初始化步骤，尚未证明整体任务或启动 SLO 达标。[独立重算及原始数据摘要]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-code-read/verified-analysis.json`）

两组均使用独立 System supervisor、PID1 mimalloc C 3.3.2 secure=4、同一真实 C 链接库、编译器、优化、监督路径、helper、内核及资源限制。私有源码副本仅在 baseline 移除 initialize 内已标记的读取块；primed 使用当前正式源码。逐项核对 42 个构建输入，唯一源码差异是 workload.rs，实际链接库相同。v3 签名参考绑定布尔读取状态，全部 17 项定向参考检查通过。[构建来源]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-code-read/comparison-agent-build.json`）、[签名参考收据]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-code-read/reference-build-receipt.json`）、[实际签名及夹具准备预检]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-code-read/reference-preflight.json`）

顺序为 A1、B1、B2、A2，各臂 32 个新会话，每会话先直接调用 SDK 执行首条 guest 内存探针，再执行 2 轮预热及 4 轮正式 command / 512 KiB write / full read / 256-entry list。每种操作每组保留 256 个正式样本；首次探针每组 64 个。每会话请求上界为 40，既有 100 次预算未放宽。原始预热与首条探针独立保留，没有在首条探针前执行租户命令。

| 首条 guest_memory_probe | baseline | primed |
| --- | ---: | ---: |
| HTTP p50 / p95 / p99，ms | 35.818 / 39.313 / 44.946 | 35.658 / 38.590 / 41.746 |
| VMM cgroup CPU p50 / p95 / p99，ms | 12.670 / 15.013 / 16.599 | 11.291 / 13.305 / 14.869 |
| guest 报告时长 p50 / p95 / p99，ms | 21 / 23 / 28 | 21 / 23 / 24 |
| 观察到 CPU 节流的首条样本 | 0 / 64 | 0 / 64 |

首条 CPU 中位数在 A1 / B1 / B2 / A2 分别为 12.452 / 11.301 / 11.114 / 13.053 ms。HTTP 中位数分别为 36.060 / 36.092 / 35.545 / 35.627 ms，时序波动与组间中位差接近。每组仅 64 个首条样本，其 nearest-rank p99 等于本组最大值；不以该尾部差异推断千次启动门禁通过。该探针运行 shell 并采集内存，并非任意业务命令的普遍耗时。

| 正式完整 API，ms | baseline p50 / p99 | primed p50 / p99 | p50 / p99 变化 |
| --- | ---: | ---: | ---: |
| command | 25.675 / 33.863 | 25.590 / 33.432 | −0.33% / −1.27% |
| write_512k | 99.248 / 110.396 | 99.031 / 109.327 | −0.22% / −0.97% |
| read_512k | 116.846 / 127.534 | 117.036 / 126.616 | +0.16% / −0.72% |
| list_256 | 40.682 / 45.473 | 40.658 / 45.521 | −0.06% / +0.11% |

command 的 guest 报告中位数均为 11 ms，最大值为 18 / 39 ms，原始极值继续保留。guest VmHWM 中位数为 10,227,712 / 10,174,464 字节，观察到的 VMM RSS 峰值中位数均为 76,193,792 字节。此次每会话正式轮次少于[上一轮布局对照](2026-11-11-supervisor-api-abba.md)，不能跨轮把较低 HWM 归因于代码读取或分配器改进。

四臂原任务均单次执行、MainPID=0、输入未变化，下载的业务/worker 归档摘要与实际 plan、manager InvocationID 已逐项绑定。使用相同测试签名 rc82 包验证 90 项载荷，再替换经过签名的受控参考；不将参考视为新完整发布包。宿主生产 doctor 仍未就绪，原先共享服务器的 swap 条件未被消除，整体性能和正式发布继续开放。

当前源码的 x64/aarch64 静态 bundle 已保存在项目 `assets/allocators/mimalloc/artifacts/rc83-read-r1`，包含真实程序、C 库、链接映射及来源；两个架构的基础 rootfs 和代码/推理镜像均已生成并通过构建器的逐字提取复核。相同读取实现此前已通过[双架构各 19 组及一次崩溃重启定向功能检查]（历史附件已缺失，原路径：`../../results/2026-11-11-rc83-supervisor-api/cache-read/acceptance.json`）。完整新候选 CI、离线包、ARM QEMU、x64 KVM 回归和冷启动成本仍需验证，rc82 功能基线保留。

归档复核后，四个终态夹具均确认无服务、VM/job、cgroup、临时凭据或安装/参考副本，服务器仅删除本轮已用完的参考传输副本，回收估算分配字节 230,174,720。对项目内源码归档、真实 C 库/程序、20 个签名参考和八个原始业务/worker 包重新校验，宿主进程/映射/挂载检查无引用后，仅删除本轮 Cargo 缓存、重复源码树及本地传输包，回收估算 95,195,136 字节。真实依赖及失败记录未删除。[服务器清理收据]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-code-read/host-post-acceptance.json`）、[本地保留证明与清理收据]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-code-read/retirement/receipt.json`）
