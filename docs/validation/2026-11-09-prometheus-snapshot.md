# Prometheus任务计数锁修复

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按[应用接入设计](../design/otlp-api-integration.md)先修复已有问题：旧`writePrometheus`在持有任务计数锁时向HTTP writer输出jobs及直方图，慢读者因此阻塞任务完成计数。修复为短锁内复制独立的map、原始bucket和duration，锁外排序/输出；额外记录快照起点及采集时间，供后续累计OTLP指标使用。Prometheus名称、标签和直方图的累计输出格式不变。

先在旧实现运行同一慢writer反例，确认[失败]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/r1-before/receipt.json`）：writer阻塞在jobs头部后，后台`recordJob`无法在250ms观察期限内完成。此期限用于识别锁依赖，不是性能SLO；没有修改或放宽观察期限。修复后该用例验证并发记录确实完成且计数为2，另一用例验证快照map/bucket互不别名、累计起点不变及计数/直方图一致。

最终[冻结199项输入]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/r2/inputs.json`），保存[源码快照]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/r2/source.tar.gz`）。

| 检查 | 结果 |
|---|---|
| native race | [4项通过]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/r2/native.json`）：2项新快照测试，以及既有认证Prometheus和helper后端API端到端用例；无失败/跳过 |
| vet | [sandbox、API命令及OTLP探针通过]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/r2/vet.json`） |
| 双架构API构建 | [amd64]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/r2/native.json`）及[arm64]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/r2/arm.json`）静态ELF，无interpreter |
| ARM功能 | [同4项]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/r2/arm64-root.log`）在无NIC、1024MiB、2vCPU的QEMU TCG通过；[收据]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/r2/qemu.json`） |

所有检查的冻结输入前后未变。本轮只做影响范围内的验证，不重建未变化guest；没有宣称完整候选CI、KVM、启动分位数或性能收益通过。OTLP组件[独立验收](2026-11-09-otlp-core.md)与这份快照源码修复均未进入rc78；实际API三信号接入、后续完整离线候选和指定机验收仍需完成。

验证结束后，实际测试ELF和两个静态API程序的原始字节按摘要归档，再删除QEMU及展开程序副本；原始输入、测试输出和旧实现失败证据保留。[阶段收据]（历史附件已缺失，原路径：`../../results/2026-11-09-prometheus-snapshot/phase-receipt.json`）、[共同回收记录]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-core/cleanup/receipt.json`）及[程序对象索引]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-core/cleanup/retained-inputs.json`）可用于追溯实际执行字节。
