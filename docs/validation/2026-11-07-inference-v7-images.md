# 推理 v7 签名合同与实际镜像验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本阶段完成严格 v7 profile、实际 Linux 双架构和 x64 OSv SDK 嵌入、签名与 BOM 验证，接续 [guest 组件](2026-11-07-guest-inference.md)。对应 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)、[实施前自评审](../reviews/2026-11-07-inference-v7-profile.md)、[结果自评审](../reviews/2026-11-07-inference-v7-result.md)及[阶段收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/phase-receipt.json`）。API-04 继续开放：尚未完成完整新离线包、真实 guest 调用及同候选 KVM。

v7 通过显式 `guest_inference` 绑定架构、固定 transport、完整固定路径 SDK 文件摘要。Linux 必须有六个 Python/Node 文件及有效 CodeRuntime；OSv 必须有四个 Python 文件、x64 ABI 和 `/python3.12.so`，继续遵守原 upstream/module/ROFS 规则。签名验证器核对 SDK 文件组件位于同一已签名镜像的 BOM 子树。只加 feature、缺失 SDK、错误架构、签名与 BOM 不一致均拒绝；v1..v6 不隐式获得推理能力。

Linux v7 保留代码运行、watch、port/preview 的显式能力；OSv proxy 由 root 在任务启动或独占 warm claim 后挂接，pristine 不持有租户授权。目标机只需已带的静态程序和镜像，不新增用于检查文件系统的 Python/debugfs 依赖。

| 检查 | 结果与证据 |
| --- | --- |
| 输入冻结 | r1/r2 各 [503 项]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/r2/inputs.json`），保留源码快照；r2 仅将新构建助手 SHA256 改为 Python 3.10 可用的等价流式实现，未改 Go/SDK。复用与重跑范围见 [差异评审]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/r2/reuse-review.json`） |
| 相关 Go 包 race | [952 pass、0 fail、4 skip]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/r1/native.json`），涵盖 sandbox、MCP、offlinebundle 及签名/BOM/验证 CLI。另明确排除四个需专用 KVM 宿主夹具的测试；这些结果不代表完成 KVM。vet 通过 |
| SDK/构建助手 | guest SDK/镜像 Python 14 项、主机 Python 105 项、Node 85 个命名项及 TypeScript 声明通过；共享合约生成检查通过 |
| Linux 实际镜像 | [amd64]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/r2/linux-amd64.json`）及 [arm64]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/r2/linux-arm64.json`） 均重新生成 ext4；独立提取核对完整文件/模式/链接清单及 ELF 闭包，e2fsck 和 SHA256SUMS 通过。当前库与镜像保存在 assets/runtimes/linux-code/images/inference-v7-r2 |
| OSv 实际镜像 | [完整构建]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/r2/osv-image.json`）通过：固定容器离线编译 CPython、安装科学运行库和 SDK、来源清单、checked bytecode、内核/模块/ROFS，独立读取实际 ROFS 与清单/BOM 核对。保存在 assets/osv-native/python-3.12-science/candidates/inference-v7-r2。构建中的 Linux 参考执行不算 OSv boot |
| 实际签名模板 | [三项通过]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/r2/artifacts-r2.json`）：amd64 Linux、arm64 Linux、amd64 OSv；使用实际镜像和项目测试签名，生产验证 CLI 核对签名/镜像/SDK/BOM，各自通过官方 CycloneDX schema。验证 stage 是中间模板，不是完整离线发行包 |
| ARM 编译/功能 | 当前静态测试 ELF 在无网卡、1024 MiB、TCG QEMU 中完成 [185 pass]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/arm64-root.log`），一项专用崩溃 helper 预期 skip。与 native sandbox 包的 TestInference 集合[逐项一致]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/arm-case-set-r2.json`）。包括严格 v7、签名/BOM 矛盾及原推理/计量用例；未执行生产签名 guest 镜像 |

r1 OSv 在 SDK 复制前因容器 Python 3.10 缺少 `hashlib.file_digest` 失败；修正新助手后全部镜像重新生成，未改写已封存的旧构建来源。签名夹具首次复制 Firecracker 时遗漏执行位，修复后复用同输入已完成的模板；ARM 夹具首次误用 Firecracker 专用 kernel，改用已验证的通用 QEMU kernel 并复用相同静态 ELF。两次均未发生模型执行失败。首轮集合比较误将 MCP 包的十项 TestInference 也列入 sandbox ELF，按实际包范围修正后为 185/185；保留失败比较。原始失败结果、日志与驱动版本摘要继续保留。

本轮按明确清单回收已替代 r1 镜像、失败 OSv 目录和结束的 CPython 工作目录，净回收约 1.65 GiB；归档 ARM 实际 ELF 和串口日志后，再回收约 58.8 MiB 的 QEMU 副本。两轮均检查宿主引用、完整核对归档，当前真实依赖/镜像及 rc75/rc74/rc70 保留。见[镜像回收]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/cleanup/receipt.json`）和[QEMU 回收]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-v7/qemu-cleanup/receipt.json`）。

OSv BOM 的 bundled libgfortran/libquadmath 仍未给出独立版本，完整漏洞扫描未声明完成；本阶段未新增一般安全性验收结论。完整新包、ARM 真包安装/QEMU、实际工作区 guest SDK、任务账单 cold/warm owner、换策略后的真实 guest 拒绝及 x64 同候选 KVM 留待下一段。原 cold/warm 性能、64 MiB、实际任务 allocator A/B 和长稳门禁保持开放，尚未正式发布。
