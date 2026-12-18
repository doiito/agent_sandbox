# rc83 独立监督入口的完整离线候选验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

`2026.11.11-rc83` 通过当前支持范围的完整功能验收。两架构 Linux guest 固定使用独立 System supervisor，PID1/executor 保留 mimalloc C 3.3.2 secure=4；在 ready 前有界读取 helper，未执行租户代码。实际程序、链接库和来源保存在项目资产目录。[ADR-0090](../adr/0090-separate-workload-supervisor.md)、[双架构接线验证](2026-11-11-workload-supervisor-integration.md)、[独立读取对照](2026-11-11-supervisor-code-read.md)

| 验收 | 结果及证据 |
| --- | --- |
| 冻结与完整 CI | 1909 项源码/实际资产输入绑定，新增 helper 源码、两个架构的 bundle 和四个实际 rootfs 均覆盖。完整 CI、静态 ELF/分配器身份、四种入口拒绝、协议/ABI、Go 竞态、Rust 与原门禁审计通过。[构建收据]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-candidate/rc83-candidate-r2/receipt.json`） |
| 双架构离线包 | x64 90 / aarch64 75 项签名载荷，携带既有 SDK/MCP/gRPC、代理/端口、代码及推理功能；全部模板验签和 SBOM schema 通过。API、安装器均为静态 ELF。目标机离线安装运行，不要求在断网环境从源码构建。 |
| x64 安装与非 root API | umask 0077 安装后逐项核验 90 个文件，UID 65534 读取契约并运行已安装 API。mTLS、HTTP/1.1、HTTP/2、独立 gRPC 客户端、认证拒绝及 SIGTERM 排空通过。[收据]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-candidate/rc83-installed-amd64-r1/receipt.json`） |
| aarch64 QEMU | 同一签名包无网卡运行，原 55 组及 3 组 gRPC 共 58 组全部通过，输入未变；保留普通用户读取、SDK/MCP、代理、推理、模板、分配器、warm pool 和生命周期检查。loopback 在网络检查前启用，沿用上一轮已验证的夹具修正；不要求 ARM KVM。[收据]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-candidate/rc83-arm-r1/receipt.json`） |
| 指定机 x64 KVM | 106 服务器非 root SSH 加 sudo，四个原任务 ID 单次执行成功。原 15 套夹具、516 个命名用例及顺序逐项保留，另核对 44 个实际 gRPC 用例；每套核验同一包的全部 90 个安装文件。覆盖 Linux/OSv 冷热推理、代码/科学模板、上下文、stdin/流式、双 SDK/MCP、模板选择、代理/端口及 OCI 导入。[独立合并收据]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-candidate/rc83-kvm-packet/kvm-reconciled.json`） |
| 终态复查 | 四任务 MainPID=0、原 InvocationID 与 plan/输入摘要一致、未重放。15 个目录的服务、VM/job、cgroup、安装副本和临时凭据均已清理，结果保留。[宿主复查]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-candidate/rc83-kvm-packet/host-post-kvm.json`） |

发布资产均保留在项目 `dist`：

| 架构 | 测试签名包 | SHA-256 |
| --- | --- | --- |
| x64 | `osv-sandbox-2026.11.11-rc83-linux-amd64.test-signed.tar` | `6e35fe7583caa9d61d937b85bf444c4ac0e215316d0da9d923385e39898c87c3` |
| aarch64 | `osv-sandbox-2026.11.11-rc83-linux-arm64.test-signed.tar` | `64fbd608da74918b8707af1a9819e7e94bd58b568905127fdaa1c17e1c96479e` |

对应的双架构独立安装器亦保留在 `dist`。rc82 原包、原始性能对照及失败记录继续作为历史证据保留；本轮功能基线推进至 rc83，不改变原 40 项需求的范围。

首轮 CI 在受限执行环境中因本地 socket bind 被拒绝而停止，未生成发布包。保留首轮收据和日志，相关 8 项夹具测试在宿主通过后，使用完全相同的 1909 项输入运行宿主完整 CI 和双架构打包。未修改产品或放宽断言。[首轮环境失败]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-candidate/rc83-candidate-r1/receipt.json`）

安装和 QEMU 验收通过、指定机已收到同一包后，逐项核对三份打包/安装副本的 255 项载荷，并与保留的原始签名包比较。宿主进程/映射/挂载检查无引用后，删除这三份重复副本，估算回收 2,657,058,816 字节，真实包、安装器和项目依赖不变。清理前校验器曾遗漏包外层两份签名清单，修正为完整载荷加 manifest.json / manifest.sig 后才执行删除。[清理收据]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-candidate/retirement-copies/receipt.json`）、[清理前校验修正]（历史附件已缺失，原路径：`../../results/2026-11-11-supervisor-candidate/retirement-prepare-correction.json`）

一般安全检查沿用既有基线，没有增加 K8s 或增强安全审计前置。当前包仍为测试签名；原 2/5/10 ms warm 启动、冷启动、资源/长稳及其余原始门禁保持开放。独立读取对照的首条 CPU 用时改善不能替代完整 API 或启动性能验收，BUILD-01 的整体 mimalloc 真实任务收益仍未确认。
