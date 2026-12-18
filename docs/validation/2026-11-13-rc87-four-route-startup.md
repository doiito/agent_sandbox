# rc87四条正式启动延迟验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

2026-11-13，同一rc87测试签名候选在106指定机完成四条必要路线，每路线1000个正式样本和5个预热样本。独立重算原始样本及跨路线身份：4020个唯一任务、4020台唯一VM，全部成功，四条路线的延迟分位数均达标。

| 路线 | 指标 | p50 / p95 / p99（ms） | 限值（ms） | 最大值（ms） |
| --- | --- | --- | --- | --- |
| Linux warm，固定四物理槽 | warm_start_ms | 3.058 / 4.971 / 9.786 | 5 / 9 / 13 | 23.397 |
| Linux cold | cold_boot_ms | 272.800 / 341.221 / 368.509 | 400 / 600 / 1000 | 422.681 |
| OSv warm | warm_start_ms | 2.484 / 3.364 / 3.695 | 5 / 9 / 13 | 8.120 |
| OSv cold | cold_boot_ms | 60.064 / 81.051 / 87.397 | 400 / 600 / 1000 | 150.542 |

warm含准入、选择、就绪、准备、归属持久提交及审计等七阶段，按[最新5/9/13ms规格](../adr/0114-warm-start-five-nine-thirteen.md)判断。cold_boot_ms是独立VMM/guest就绪时间：Linux cold完整准入为394.766/466.287/492.740ms，OSv cold完整准入为439.314/488.669/516.314ms；不能将OSv的60.064ms表述成完整请求耗时。

Linux warm工作点按[ADR0115](../adr/0115-four-slot-formal-workpoint.md)固定四槽，不改每VM CPU配额/周期或全局生产默认。原三槽千次的p99=13.639ms、被拒绝的诊断实验和当前四个>13ms样本均保留。另三路线沿用各自原配置与工作负载，数据不能替代同任务OSv/Linux成本、密度或吞吐比较。

四个原任务均单次执行、输入不变、未重放；正常doctor、实际放置及配额、90项包载荷、原始摘要和独立清理核对通过。当前候选SHA-256为 `eeb0438dd8a064dc5dd055999cfa7dcb38366a7a6f5d329fde7b46a86d9fc104`。按新策略账本核对1242项程序输入与独立QEMU验证器未变，复用已完成的完整CI/双架构离线与功能基线，没有因私有汇总工具重跑业务。

| 原任务 | InvocationID | 独立结果 |
| --- | --- | --- |
| rc87-four-slot-formal-r1 | fd5627fdcdf74de88ccca5856b4be389 | [Linux warm]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-four-slot-formal/r1/verified-analysis.json`） |
| rc87-linuxcold-formal-r1 | 70bc58c9495245fe9e986688cd85b557 | [Linux cold]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-remaining-startup/r1/linuxcold/verified-analysis.json`） |
| rc87-osvwarm-formal-r1 | 66b0809dbb71467ea1fcbb8ba99a88ed | [OSv warm]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-remaining-startup/r1/osvwarm/verified-analysis.json`） |
| rc87-osvcold-formal-r1 | 50f2006e773a4e1b974ef38c267b67f5 | [OSv cold]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-remaining-startup/r1/osvcold/verified-analysis.json`） |

跨路线[汇总凭据]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-startup-summary/r1/phase-receipt.json`）绑定每份分析、业务归档与策略摘要，独立核对4020个job/VM无重复。cold原benchmark检查创建/领取与profile，但原样本没有逐条PID ticks，不补称4020个PID代次已独立验证。

本批通过范围为四条正式启动延迟。原18场景正在按[ADR0116](../adr/0116-current-candidate-pool-fault-acceptance.md)逐项验证，机器契约evidence仍为空；不能据此宣布完整性能或发布通过。资源/长稳、同任务比较、整体mimalloc收益及原40项未完成要求继续跟踪，K8s仍按用户要求暂缓。
