# 多模板共享容量与 OSv 定时等待 rc68 验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-04；本批功能通过。设计与实施前自评审见 [ADR-0060](../adr/0060-multi-template-catalog-and-shared-capacity.md)、[目录评审](../reviews/2026-11-04-multi-template-catalog.md)、[ADR-0061](../adr/0061-osv-monotonic-clock-sleep.md)和[时钟评审](../reviews/2026-11-04-osv-clock-sleep.md)。按用户要求继续优先功能和一般安全；原 40 项需求及完整性能、内存、生产条件保持开放。

## 实际功能

同一非 root API/root launcher 支持有界签名模板目录，按 backend 与 manifest 摘要显式路由。租户目录、能力查询、SDK、MCP 和会话均使用实际所选模板；被隐藏的默认模板不泄露身份，也不会自动改选其他模板。OSv 一次性 Python 与 Linux 持久会话可同时运行，仍分别报告真实能力。

全部模板共用一个 run_root owner、生命周期登记、物理/active 账本和独占 UID 集合。补池速率、burst、最大 booting、最低水位和前台优先在全局协调；仅未领用 pristine 供给可被回收，已使用 VM 销毁。实际两后端并发、第三个跨租户任务全局 429、已接收任务继续成功、超时后另一模板可用、两个独立池 key 与单次容量快照通过。

rc67 在实机发现父科学模板的 Python `time.sleep` 返回 ENOTSUP，独立夹具复现。rc68 修复 OSv `clock_nanosleep` 的单调/墙钟相对与绝对等待，验证参数、过期时间、正 errno 返回、宽整数计算和有界调度等待。实际 Python sleep 与五组 C ABI 检查通过；现有有限 signal/CPU-clock 支持不扩大承诺。新内核为项目内派生资产，Python、科学库、agent 和 ROFS 与 rc51 父资产逐字节相同，完整父来源及新构建来源均保留。

## 同候选证据

| 检查 | 结果 |
| --- | --- |
| 冻结 372 个源码/依赖输入的完整 CI | 通过，48.332 秒；Go/race/vet、进程、Rust/clippy/musl、SDK及新时钟 UBSan |
| Python / Node 命名单测 / TypeScript | 42 / 24 / 通过 |
| 最终离线签名包、ELF、manifest 与官方 SBOM schema | amd64 65 文件，arm64 51 文件；三个 BOM 通过 |
| 最终 arm64 离线包，无 NIC QEMU | 45 组通过，68.223 秒 |
| x64 KVM 基础 API / session / 宿主检查 | 28 / 26 / 观察 14 台 VMM，通过 |
| 包内双 SDK、job 输入 cold/warm | 基础工作流通过；job 输入每语言每模式各 23 项 |
| MCP / host fetch cold/warm | 每模式各 29 / 28 项通过 |
| Linux guest proxy cold/warm / pristine 池 | 32 / 33 / 29 项通过 |
| 双 SDK 生命周期 | 每语言各 26 项通过 |
| 混合模板 cold / warm / OSv 默认 warm | 26 / 26 / 24 项通过；实际内核、Firecracker PID/start ticks、非 root 独占 UID、无 NIC |
| 原科学运行时 20 项，生产 API | 同包真实 warm、512MiB 全通过；线程/标准库/NumPy/Pandas/CLI/输入输出/退出清理 |
| 固定 E2B 2.51.0 | 44 份同候选双语言报告，22/34，仍低于 28 项门槛 |

最终包 SHA-256：

- amd64：`f330ef5599cfac2abb18ff5af0ef3e5419338484afdb0fbf3c82e82005ef1091`
- arm64：`7f962cf54571b5f0566c450b9639ea48c70a4892ff1add42daab20a8ff0fa561`

x64 额外 14 文件构成完整 OSv 科学模板：内核/ROFS/modules、独立签名清单/BOM、来源与许可证。主 BOM 引用子 BOM 的摘要，外层签名覆盖全部文件；目标机不下载依赖。arm64 保持 Linux 包，缺少 OSv 科学资产时构建明确拒绝该选项。ARM KVM 按用户要求免验，QEMU 不作为真实 ARM Firecracker-vsock 或 OSv 科学运行证据。

实际每套安装在归档前均核对全部 65 个载荷文件。输入还原校验最终原始 tar 与本地包逐字节摘要一致；仅复用旧包相同字节，不在目标机编译或签名，也不声明实测传输收益。

## 失败、补验与清理

rc67 运行时失败完整保留。rc68 首次新增 C ABI 测试因源码换行违反既有 argv 规则在 launcher 被拒；编码为可打印 Python 字符串后执行原源码。第二次身份观察断言失败后，观察器改为先等待实际 Firecracker executable，再严格检查非 root UID、内核与无 NIC；不把启动中的 jailer 视为 VMM。三个混合专项使用全新夹具补验，原同包基础/warm/生命周期通过证据复用。仅此验证脚本改变，另 371 个冻结输入摘要相同，记录于[验证修正]（历史附件已缺失，原路径：`../../results/2026-11-04-multi-template/rc68/post-ci-validation-amendment.json`）；完整 CI、最终 ARM QEMU和产品/SDK/依赖不重复重建。串口预检的首次命令行容量失败和最终通过也单独保留。

六套核心/混合通过夹具与第七套科学回归均停止服务、清除测试凭据，并在载荷核对后删除重复安装。结束的失败夹具和串口预检也按身份、unit/cgroup/job、文件摘要核对退役。服务器最终清理3,727,060,992字节，七套通过夹具此前已清理4,026,204,160字节；本地清理1,997,541,376字节，QEMU验证副本另448,552,960字节，共约9.5GiB。硬链接按 inode 计数。失败候选保留变更载荷、签名元数据、原脚本、报告和日志后删除被替代包与 stage。项目内真实依赖、新 rc68 包及 rc66/rc64 回滚包保留。

原始证据：[完整 CI]（历史附件已缺失，原路径：`../../results/2026-11-04-multi-template/rc68/ci-receipt.json`）、[包摘要]（历史附件已缺失，原路径：`../../results/2026-11-04-multi-template/rc68/package-impact.json`）、[派生内核资产]（历史附件已缺失，原路径：`../../results/2026-11-04-multi-template/rc68/clock-assets-receipt.json`）、[ARM QEMU]（历史附件已缺失，原路径：`../../results/2026-11-04-multi-template/rc68/arm64-qemu-receipt.json`）、[同包 KVM]（历史附件已缺失，原路径：`../../results/2026-11-04-multi-template/rc68/kvm-import-receipt.json`）、[科学回归]（历史附件已缺失，原路径：`../../results/2026-11-04-multi-template/rc68/science-import-receipt.json`）、[服务器清理]（历史附件已缺失，原路径：`../../results/2026-11-04-multi-template/rc68/server-final-cleanup.json`）、[本地清理]（历史附件已缺失，原路径：`../../results/2026-11-04-multi-template/rc68/local-cleanup.json`）。

64MiB 科学任务、Node/JVM/native/WASM、持久代码上下文、OSv proxy/其他网络模式、快照/暂停恢复、watch/端口和 OTLP 等原缺口继续跟踪；原 2/5/10ms、每路径千次样本、内存、生产签名/宿主就绪和性能门槛未因本批功能通过而改变。域名续证与 TLS 验收继续按用户要求延后。
