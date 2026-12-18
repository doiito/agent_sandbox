# rc82 分配器真实 API 对照

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 ADR-0039 的同源码、同资源 ABBA 设计，使用 rc82 已安装 Python SDK、实际非 root API、root launcher、Firecracker/jailer 和 Linux guest。System、mimalloc secure=4、mimalloc secure=4、System 四臂各完成 8 个 fresh session，每会话 2 轮预热和 16 轮正式任务。每轮执行命令、512 KiB 文件写入、完整读取校验和 256 项目录列举，共 2048 次正式 API 操作，全部成功。每个分配器的每种操作有 256 个正式样本。 [设计](../adr/0039-static-mimalloc-musl-guests.md) · [自评审](../reviews/2026-11-11-rc82-startup-benchmark.md)

两种 agent 使用相同 39 项 guest 输入、Rust 编译器、musl libc 和原优化设置。mimalloc 参考镜像逐字取自 rc82 包，System 镜像的文件清单仅 `/sbin/agent-init` 不同。项目中的另一份基础 rootfs 摘要不同，因此本批使用签名包内的实际基线。每臂原 90 项安装 payload、参考摘要、签名身份、worker 原 InvocationID 和输入未变均已核对。参考签名私钥在本地生成后删除，公开参考、实际 agent、镜像及来源保存在项目 assets。 [构建收据]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/reference-build-receipt.json`） · [镜像文件比较]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/image-file-comparison.json`）

mimalloc 参考来源中的 controlled_change 文本误继承了 System 的说明，allocator 字段、实际 agent 摘要、镜像与已记录 C secure=4 构建身份核对一致。已为该说明字段补充勘误，并修正后续生成工具。历史签名参考与测量原始字节继续保留。 [来源说明勘误]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/reference-provenance-clarification.json`）

| API 操作 | System p50 / p99 ms | mimalloc secure=4 p50 / p99 ms | 本批 p50 / p99 变化 |
| --- | --- | --- | --- |
| 最小 shell 命令 | 25.559 / 33.589 | 28.200 / 55.379 | +10.3% / +64.9% |
| 512 KiB 写入 | 96.723 / 106.379 | 97.124 / 107.336 | +0.4% / +0.9% |
| 512 KiB 读取 | 117.478 / 129.052 | 116.855 / 127.630 | −0.5% / −1.1% |
| 256 项目录列举 | 40.633 / 46.347 | 40.947 / 49.049 | +0.8% / +5.8% |

变化按 mimalloc/System−1 计算，正值表示耗时增加。统计覆盖 SDK 调用至完整响应和 SDK 验证，逐行原始样本、顺序、命令 ID、session/VM 唯一性、文件/目录结果检查、最近秩分位数及各臂数据已独立复核。 [独立分析]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/verified-analysis.json`）

guest PID 1 的 VmHWM 中位数由 System 的 2.70 MiB 增至 secure=4 的 12.68 MiB。两组均为 128 MiB guest、1 vCPU，存活期间观察的 cgroup OOM/OOM-kill 为零且未使用 swap。VMM RSS 和 cgroup memory.peak 的观察值也在原报告中保留，各自的采样口径有明确字段。32 个会话来自不同预启动 VM，关闭后确认原 PID 代次退出及目录回收。

本轮所有 VMM 的 CPU 允许集合为 0–47，NUMA 内存允许集合为 0–1，使用共享宿主。命令 B1/B2 的 p99 分别为 70.690/34.849 ms，各臂尾部存在波动。四臂生产 doctor 均未就绪，宿主启用了 swap。本批为诊断任务比较，普通 mimalloc 后续也须保留各臂、失败和内存数据。当前结果尚未显示整体加速，BUILD-01 的真实任务性能要求继续开放。 [原启动门禁](../contracts/warm-start-gates.json)

首轮远端计划源码有换行转义错误，在提交任务前失败。修正并重新核对已传输文件后，A1-r1 因准备工具覆盖共享公钥，在 launcher 初始化时被原有 Python 模板验签拒绝。改为默认参考模板的独立 public_key_path，新增多模板公钥回归，7 项定向测试通过并接入 verify.sh。之后以新的固定 r2 ID 完成原四臂分母。原失败任务、日志和输入继续保留。 [计划错误]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/prepare-plans-observation.json`） · [A1 原始诊断]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/a1-r1-startup-diagnosis.json`） · [定向测试]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/fixture-tests-r3.log`）

五个夹具最终确认无运行服务、job、cgroup 和临时凭据。原失败安装的 90 项 payload、独立参考和远端输入逐项匹配保留制品，宿主引用检查通过后回收，按独立 inode 估算释放指定机 1,597,775,872 字节，约 1.49 GiB，属于本轮新建测试副本。首次收尾检查把原失败 unit 的 failed 终态当成仍在运行，已按 MainPID=0 和实际资源复核修正。项目实际依赖和参考资产保留。 [最终宿主及回收收据]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/host-post-acceptance.json`）

普通 mimalloc（secure=0）已按同一 39 项输入、编译器、musl libc 和优化设置构建 x64 静态 agent，SHA-256 为 `b30bc507c553cdb21b8c4fe826cfd5c97e53d242a592fd44ccc5c8a2827cb941`。feature tree、实际 C 配置 30302/secure=0/no_thp、静态 ELF 和 4 项实际 allocator 测试通过。agent、C 静态库和来源保存在项目 assets。其后完成独立 2048 次真实 API 操作与 1024 次启动路径诊断，命令回退与后续优化见[普通配置实测](2026-11-11-rc82-allocator-default.md)。 [普通配置构建收据]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/ordinary-build-receipt.json`） · [实际测试]（历史附件已缺失，原路径：`../../results/2026-11-11-rc82-allocator-api/ordinary-allocator-tests.log`）

本批修改测量工具和诊断参考，复用 rc82 的完整 CI、双架构包、ARM QEMU 58 组及指定机功能基线，执行新增定向 CI 与上述实际 KVM 任务。完整 warm SLO、生产就绪、其余原始功能和正式发布仍待完成。 [rc82 功能基线](2026-11-11-native-grpc-rc82.md)
