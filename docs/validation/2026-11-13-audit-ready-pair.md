# 补池就绪双事件审计：隔离组件验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

2026-11-13，先完成[ADR-0111](../adr/0111-paired-pool-readiness-audit.md)及[自评审](../reviews/2026-11-13-paired-pool-readiness-audit.md)，再实现、测试。实验位于项目验证目录，通过Go overlay替换audit.go和warm_pool.go并加入两个测试文件，**未修改当前已验收产品源码或发行包，未采用新行为**。

## 变更与验证

成功补池在已有持久owner/lease、guest探测和lease阶段转换之后，先完整写入pool.created/pool.ready两条JSONL记录并fsync，再允许发布ready队列。只将该后台路径的审计fsync从2次合为1次；前台准入、领取、完成与归属lease的持久边界保持。探测失败时仍记录created和后续销毁/discarded，不产生ready事件。原recorder接口兼容，缺少AppendPair能力时检查两次顺序Append。

| 检查 | 结果与范围 |
| --- | --- |
| 新增定向测试 | 10个顶层测试、19条含子用例的通过记录，0.818s。覆盖等待sync、并发相邻记录、write/short write/sync/第二条编码失败及粘性失效、真实文件完整/部分尾部、ready发布边界、取消和兼容recorder。 |
| 受影响包与CLI的完整race回归 | internal/sandbox和cmd/osv-sandboxd两包均通过，396个顶层测试、970条通过记录；sandbox包88.858s，0失败/无race报告。包含原审计准入失败不得调用backend、完成失败不得确认、原池/归属/租户回归。 |
| 双架构编译 | x64和aarch64、control和experiment各两份API/launcher，共8份静态ELF，均核对架构、无INTERP、CGO_ENABLED=0及构建来源。 |
| control可比性 | 同编译器、原发布构建参数，x64 API和launcher均与原rc87包逐字节一致；实验只改变overlay源码。 |
| 实际ARM64无NIC QEMU | 两组audit/pool，20个顶层测试、38条通过记录，6.078s；包含全部新增19条及相关原基线。真实ARM64内核内执行文件/同步与helper进程回收，不是交叉编译代替执行。 |

原始[定向日志]（历史附件已缺失，原路径：`../../results/2026-11-13-audit-ready-pair/r1/targeted-r2.jsonl`）、[race日志]（历史附件已缺失，原路径：`../../results/2026-11-13-audit-ready-pair/r1/affected-race-r1.jsonl`）、[构建摘要]（历史附件已缺失，原路径：`../../results/2026-11-13-audit-ready-pair/r1/build-receipt.json`）、[QEMU记录]（历史附件已缺失，原路径：`../../results/2026-11-13-audit-ready-pair/r1/qemu-receipt-r1.json`）保留。首次定向构建因沙箱禁止ccache写入而未执行测试，[原失败日志]（历史附件已缺失，原路径：`../../results/2026-11-13-audit-ready-pair/r1/targeted-r1.jsonl`）单独保留；随后原测试在有权限的环境通过，没有以重试掩盖功能失败。

## 解释与后续门禁

这些结果证明共同持久确认边界、失败关闭、未提交VM不可领取和受控取消/回收；不证明真实KVM启动性能改善。两条记录不承诺掉电物理原子，部分尾部继续拒绝启动并保留，完整前缀由owner/lease/cgroup恢复回收。QEMU针对宿主审计与池组件，未声称新的完整离线包或ARM KVM验收。

下一步按已冻结条件构建签名实验包，执行各128+5的真实API ABBA，原guest、100ms CPU周期、正常doctor、放置、资源和七阶段保持；同时对精确载荷变化及所有失败、HTTP、就绪等待、资源和清理核对。采用前仍须验证新提交窗口的真实launcher崩溃/KVM对账。若无实际收益，保留原实现及负向证据；采用后再执行一次canonical CI、双架构完整离线包/QEMU、指定机完整候选回归与四必要启动路线。

当前1242项程序输入及单独绑定的QEMU runner未变，原完整CI/E2E不重复执行。warm门禁仍为5/8/10ms、每路线1000正式样本、18项隔离/恢复场景，原40项要求保持，正式证据列表仍为空。

后续[实际API ABBA](2026-11-13-audit-ready-pair-api.md)已完成532次成功请求，但p95回退，不采用该实验。原组件结果保持，不再为被拒实现重复完整候选回归；未来若重新考虑采用，新窗口KVM崩溃门禁仍须满足。
