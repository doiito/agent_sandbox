# 2026.11.17 发布闭环与后续原始范围

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-18；目的：将已完成的正式发布与仍未完成的原 40 项需求分开记录，保留原方案及历史失败。

## 当前发布的实际证据

[公开版本](https://github.com/doiito/agent_sandbox/releases/tag/v2026.11.17)的源码提交为 `1a612a5a6c2521eb2687b6545a94521a2da0ebad`，公开回读确认一个无祖先的干净提交、对应分支/标签及九个附件的远端 SHA256。早前撤下的引用和草稿不是本次发布；删除引用不证明托管方孤立对象/缓存已清除。

| 交付 | 已检查的实际范围 | 私有原始证据 |
| --- | --- | --- |
| 功能与 CI | 一次冻结候选完整 canonical CI，x64 21 组真实 KVM 夹具，原 516 项/44 native gRPC 项、OSv 只读输入 49 项及四产物夹具；失败的测试目录白名单/遗漏工具参数与各原 invocation 保留 | [候选]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/candidate-r2/receipt.json`）、[KVM]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/kvm-r1/kvm-reconciled.json`）、[产物]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/kvm-artifacts-r1/verified-analysis.json`） |
| 双架构离线 | x64 非 root mTLS/native RPC；aarch64 实际无网卡 QEMU 65 组，未执行 ARM KVM；依赖留在项目 | [x64]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/release-installed-amd64-r1/receipt.json`）、[ARM]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/release-arm-r1/receipt.json`） |
| 启动 | 四路线各 1000 正式 + 5 预热；4020 个唯一 job/VM，全成功；正常 doctor、固定资源/原计时与独立清理 | [四路线]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/four-route-summary-r1/receipt.json`）、[登记门禁]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/startup-gate-r1/receipt.json`） |
| 补池 | 四路线各 32 次、共 128 个不同消费者；同一候选与规范化配置，含前台/观察开销的可用性上界，未计 worker 函数入口耗时 | [独立补池]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/refill-availability-r1/verified-analysis.json`） |
| 正式构建/安装 | 两架构 91/75 项实际载荷与候选逐字相同，签名和正式源码身份核对；安装、原子切换、重复切换幂等。首轮缺少快照 SDK 源文件的失败记录保留，补齐原七个源文件后重新构建 | [正式 r2]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/formal-build-r2/receipt.json`）、[安装]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/formal-install-r1/receipt.json`） |
| 隐私与发布 | 7307 项来源/载荷/附件及嵌套内容检查，实际密码仅隐藏输入、不落盘；九个允许附件；公开源码/校验和/发布说明和全部远端摘要回读 | [最终隐私]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/final-privacy-r1/receipt.json`）、[发布]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/publication-r1/receipt.json`）、[公开回读]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/publication-readback-r1/receipt.json`） |
| 空间回收 | 先后约 8.8 GiB 已核对且无进程/挂载引用的重复/失败 stage 和测试安装；正式包、真实依赖及原始证据保留 | [旧副本]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/cleanup-obsolete-r1/receipt.json`）、[本批副本]（历史附件已缺失，原路径：`../../results/2026-11-17-public-release/cleanup-qualified-copies-r1/receipt.json`） |

| 路线 | p50 / p95 / p99（ms） | 当前门槛（ms） |
| --- | --- | --- |
| Linux warm | 3.057 / 6.377 / 12.531 | 5 / 9 / 15 |
| Linux cold | 270.853 / 340.421 / 372.063 | 400 / 600 / 1000 |
| OSv warm | 2.396 / 3.419 / 3.928 | 5 / 9 / 15 |
| OSv cold | 61.153 / 78.905 / 89.152 | 400 / 600 / 1000 |

warm 为持久准入至 guest 接管完成的七阶段时间；cold 为 VMM 启动至首次就绪。完整 HTTP、cold 准入与补池等待分别记录。两后端使用各自工作负载，这不是同一 Python/JS 业务的成本或密度比较。正式 x64 包 SHA256 为 `c6aeaa703910e536646f67ee35e6bdaa1f24301211db46c79d3674c5f7b4ce29`，ARM 为 `eef68f2610f2c4afee6e26cc53ec40073b1b4776aafe93a7a494d0dfed5faf33`；本批签名制品到期时间为 2026-12-07 00:00 UTC。

## 未被本次发布证明完成的原要求

- LIFE-03：暂停/恢复、持久快照、时钟/熵/设备/vsock 恢复；按 ADR-0130 先推进执行冻结，快照范围保留。
- OSV-01/02、EXEC-01/02：传输 reset/持续压力、其他 OSv 语言与科学工作集 64 MiB、更多 cwd/流式交互能力，按实际后端能力逐项核验。
- NET-01/SEC-02、OBS-01/02、OPS-01：OSv 通用代理及其余原网络模式，完整任务/root 审计/告警，生产轮换与灾难恢复演练。现有特定推理桥接不能代替通用代理。
- PERF-01/02 与 BUILD-01：同工作负载成本/密度/吞吐，10k+ 与 24h/7d 长稳、资源故障及噪声隔离，mimalloc 整体实际任务收益。原对照回退记录保留，不把启动达标称为整体分配器提速。
- QA-01/03 与其余行：完整自动化复用、其余原范围逐项证据仍按[需求矩阵](../REQUIREMENTS.zh-CN.md)跟踪，聚合通过数不替代每项验收。

按用户既有决定，K8s、ARM KVM 和过期自定义域名 TLS 暂缓，全面漏洞/独立安全认证为增强项；一般隔离/权限/配额/取消/签名与数据隐私仍必需。原方案评估、ADR 和 40 行追踪不缩减为已发布的较小功能集合。

后续工作在当前工作树推进，已发布标签与包保持原样。新代码不能继承旧包的候选 SHA 或性能结论；定向验证先行，完整候选/昂贵回归按影响集中执行。
