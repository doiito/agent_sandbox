# prepare RPC 的 CPU 计数窗口

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0100](../adr/0100-prepare-exact-cpu-window.md)，同一 rc85 签名 guest/kernel/VMM 在新夹具完成 48 台唯一 VM 的 pristine ping、一次 prepare、绑定命令和销毁，全部成功。使用产品 `newManagerRuntime` 与 `newPristineVMBackend`，保留签名的 watch/port/proxy 功能及真实 scratch 模板，未修改产品、guest 或 CPU 限额。

三组轮换执行，每组 16 台 VM。在 ready ping 后分别请求等待 0、25、100 ms；主计时仅含 prepare RPC。CPU/线程计数读取在 RPC 两侧，不包含随后绑定命令执行。实际身份、seccomp、capability、TracerPid=0、CPU 2–5、NUMA bind:0、128 MiB / 1 vCPU 和 100000/100000 CPU 配额逐台验证。

| 请求等待 | ready 后实际到 RPC 的中位数 ms | prepare 中位数 ms | prepare 最大 ms | 限流计数增长请求 |
| --- | ---: | ---: | ---: | ---: |
| 0 ms | 1.082 | 0.788 | 1.117 | 0/16 |
| 25 ms | 26.382 | 0.810 | 1.895 | 2/16 |
| 100 ms | 101.414 | 0.834 | 1.129 | 0/16 |

48 次均未超过 8 ms。没有观察到增加 100 ms 等待带来稳定收益，故不为此给产品增加固定等待或放宽 CPU 配额。这是串行直连驱动的诊断，未包含真实 API/审计/整个 warm pool 的后台竞争，也不是正式千次分位数通过证据。

25 ms 组的两个请求分别为 1.713、1.895 ms，CPU 计数完整读取窗口分别为 2.575、2.757 ms，而 throttled_usec 累计增量为 8.000、3.997 ms。不能把累计计数增量直接等同于单次 RPC 的实际停顿时长，更不能仅凭这些值给正式长尾归因。宿主 `kernel.sched_schedstats=0`，详细线程等待不可用；分析将其标为 null，没有启用任何全局调度选项，也不把零值当作没有等待。

原业务/worker 归档、原 InvocationID、计划及候选/测试/工具摘要、48 个身份、时间窗口包含关系、CPU 限额与计数单调性和绑定命令均已独立核对。[全部原始窗口及分析]（历史附件已缺失，原路径：`../../results/2026-11-12-prepare-cpu-window/verified-analysis.json`）

构建前后核对原 rc85 的 969 个 Go 源码及依赖文件，overlay 未写入产品目录。原持久任务只执行一次，全部服务和 VM/job/cgroup、凭据、安装副本均已独立确认清理；全根引用检查无拒绝或命中。实际依赖、工具和证据仍在项目内。[宿主终态]（历史附件已缺失，原路径：`../../results/2026-11-12-prepare-cpu-window/host-post.json`）

下一步针对真实 API 的完整池环境对照后台补 VM 并发，并同时报告 warm 启动、等待池就绪的时间和供给吞吐，不能通过降低供给后只展示局部启动数字。当前启动门禁、资源/长稳及原需求继续开放。
