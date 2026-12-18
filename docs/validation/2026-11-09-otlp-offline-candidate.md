# OTLP双架构完整离线候选

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按[实施前复核](../reviews/2026-11-09-otlp-offline-candidate.md)，完成测试签名候选`2026.11.09-rc79`的完整CI、amd64/aarch64构建与本地功能验收。[汇总收据]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/phase-receipt.json`）不宣称正式发布、指定机KVM或原性能门禁通过。

## 同包验收

| 检查 | 结果与证据 |
|---|---|
| 完整CI | [冻结967项输入，370.489秒通过]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/ci-receipt.json`）；包含Go普通/race/vet、跨语言SDK、Rust guest/musl/mimalloc与门禁审计，原性能缺少证据仍如实报告 |
| 完整双架构包 | [98.373秒通过]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/build-receipt.json`）；amd64为84份payload，default/Linux code/OSv science三个签名profile，arm64为69份payload、两个Linux profile；逐份签名、BOM schema与SDK检查通过 |
| API实际字节 | [amd64]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/otlp-api-amd64.json`）和[arm64]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/otlp-api-arm64.json`）逐架构匹配此前应用接入native/ARM及官方Collector验收组件；没有把仅源码一致当作字节一致 |
| x64真实安装 | [安装后完整payload核验]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/installed-oci/receipt.json`），实际API全部UID/GID字段65534、require-production、前后端mTLS，三信号JSON与敏感哨兵检查、SIGTERM后最后请求排空通过；launcher/receiver为脚本夹具，不是VM/KVM证据 |
| 实际OCI工具 | 新程序摘要与此前独立registry组件不同，记录不借用旧ELF的互操作结论。新包实际CLI导出、同源读取重定向、拉取/导入、拒绝写重定向及跨文件系统workspace通过；新ARM实际CLI组也通过 |
| ARM完整功能 | [QEMU 53组通过]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/qemu-receipt.json`），保留[完整串口日志]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/arm64-qemu.log`）；无NIC、6144MiB、600秒测试期限。保留全部原51组，新增host-otlp-api及bundled-otlp-api；MCP完整测试包含本轮四种确定性交接回归 |
| 独立安装器 | [两个静态bootstrap]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/bootstrap.json`）保留在dist，均匹配各自签名包成员，无ELF interpreter |

包与全部运行依赖仍在项目内；[候选索引]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/candidates.json`）记录完整摘要及路径。保留rc75实际KVM功能基线、rollback与其它仍有效基线。OTLP手册为离线独立文档；guest继续使用原rc75 musl/mimalloc资产与v7-r2镜像，没有宣称新增allocator性能收益。

## 失败与修复

[首次完整CI失败]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/ci-receipt.json`）及964项原输入/日志保留：真实MCP客户端已收到上一条端口响应，但服务端尚未归还槽位，顺序close_write被拒。按[交接设计及验收](2026-11-09-mcp-response-handoff.md)先确定性复现四种失败，再修复writer交接与幂等释放；原并发上限、输出背压和交付失败回滚保留。新修订重新冻结完整CI，不覆盖首轮失败。

CI、构建、QEMU各自执行期间967项输入前后无变化，保留[源码快照]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/source.tar.gz`）。验收全部完成后，仅更新需求矩阵的OBS-01验收状态并增加本报告；[后置文档收据]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/post-acceptance-documents.json`）记录精确变化，构建与测试输入中的程序源码未变。

## 完成后的清理

通过后删除两个stage、已停止QEMU目录、两个验证程序的展开副本和临时TLS夹具。先完整核对签名包成员及摘要，将26个独立验证对象按实际字节压缩保存并逐项核验；临时凭据不归档。274个宿主进程检查无引用、无权限遗漏。

[回收收据]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/cleanup/receipt.json`）记录六个路径、229份文件。按文件分配块估算，扣除保留证据后项目卷净减1,298,575,360字节（约1.21GiB），另回收/tmp临时文件1,911,279,616字节（约1.78GiB）。这是本轮验证副本的回收，不全部计作对更早磁盘基线的额外收益，也不把共享卷空闲空间变化归因于本项目。实际验证程序索引及压缩字节、原失败、原始日志、候选包、独立安装器和真实依赖均保留。

指定机同包KVM、原启动分位数/冷启动/快照、内存/密度、真实任务mimalloc A/B和长稳门禁继续开放；QEMU不能代替这些性能结论。OBS-01的完整会话/代码指标、guest资源和全事件、root持久审计导出/轮转/告警也仍开放。K8s与已明确延期的公网证书不计入本轮实施。
