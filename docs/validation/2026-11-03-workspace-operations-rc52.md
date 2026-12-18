# rc52：功能优先与完整文件整理流程

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按用户 2026-11-03 调整及 [ADR-0049](../adr/0049-functional-delivery-and-baseline-security.md)，基本安全保留，全面 CVE、长期 fuzz 和独立安全认证转为增强项。本批完成 [ADR-0050](../adr/0050-workspace-rename-and-recursive-remove.md) 的 Linux 会话重命名与递归删除，双架构编译、无网卡 ARM64 QEMU、指定 x64 服务器 KVM 功能验收均通过。没有修改 OSv kernel 或科学模板，也没有把功能结果当作启动性能通过。

## 功能与范围

`POST /v2/sessions/{id}/files` 增加 `rename`（源 `path`、目标 `destination`）与 `remove`（递归删除）。Python 原生 SDK 提供 `rename_file` / `remove_path`，Node/TS 提供 `renameFile` / `removePath`；显式 E2B 适配层提供两语言的 `files.rename` / `files.remove`。

rename 支持文件、目录及链接本身，保留内容、权限和 xattr 元数据，返回目标完整信息；目标父目录须存在。remove 不跟随链接，一次访问最多 4096 个条目、32 层目录；超限为 HTTP 413 `file_operation_limit`，可能已部分删除。workspace 根与越界路径拒绝，旧 delete 仅删普通文件的语义保留。移动目录到自身后代等冲突返回 HTTP 409 `file_conflict`，缺失路径为 404。产物导出、命令流式/后台与完整 E2B 兼容继续待实现。

## 实际验证

- [完整本地 CI]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/ci.log`）通过 Go test/vet/race、Rust test/clippy、Python/Node SDK、协议和构建检查。guest 定向测试 26 通过、1 项特权挂载测试留给 QEMU；新增四项覆盖移动/覆盖、递归目录/外部链接、父目录限制与删除预算后的重试。
- 首轮 CI 的宿主 Python 缺少 IRI 检查器；保留[失败日志]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/ci-host-python-failure.log`），改用项目内固定的离线验证环境通过。首次打包拒绝新增 `security-profile.json`，修正精确允许清单并以现有 pack→verify→install/tamper 流程及 race [定向回归]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/packaging-fix-tests.log`）通过；未用跳过校验解决。
- [ARM64 QEMU 回执]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/arm64-qemu-receipt.json`）及[原始日志]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/arm64-qemu-full.log`）：实际 arm64 包在 Cortex-A72 无网卡 QEMU 中验签、安装、包内 mkfs/SDK 摘要及 guest/池/会话/allocator 检查 **30 组通过**，含新增四项目录操作测试。ARM64 KVM 按用户要求免验。
- [x64 KVM 回执]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/kvm/kvm-receipt.json`）：106 服务器独立 PrivateNetwork 夹具，warm pool **29/29**、API **28/28**、公开 session **26/26**，包内 Python 与 Node v5 SDK 工作流通过。两语言分别真实执行带元数据文件移动、目录移动、链接移动、多层递归清理、404 缺失及 409 冲突，清理后 `/etc/passwd` 与无关 workspace 文件仍存在。API 宿主观察到 14 台 VMM，基本降权/限额和任务结束后的目录、cgroup、进程零残留通过。
- 安装后的每份载荷 **37 个文件**与本地包逐项摘要相同；[来源绑定]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/source-binding.json`）记录 182 份源码/测试/脚本及实际载荷摘要。实际运行依赖、musl/mimalloc 静态库、许可证和制品全部留在项目 assets，目标安装运行无需联网下载或在 `/tmp` 查找库。

KVM 结果归档 SHA-256：`f2cb61da5622c11e4d9140afdac2e40b666e8a0f47a386f4cb6240f2895318e2`。两套服务及临时凭据已清理，归档不含 TLS 私钥、token 或认证文件；可重装的验证副本按用户磁盘清理要求退役。

## 兼容与发布

[固定 E2B 审计]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/e2b-matrix.json`）核对同一候选的双语言真实 KVM 报告，增加 `files.rename`、`files.remove`，由 10/34 增至 **12/34**；距离 28 项目标仍差 16 项。新证据在 `results/e2b-2.51.0/rc52/`，旧报告与旧索引保留。采用项目显式适配层，未声称官方 SDK 无修改兼容。

双架构测试签名归档均独立验签通过，每包 37 文件：

- `dist/osv-sandbox-2026.11.03-rc52-linux-amd64.test-signed.tar`：`754cf17c59e49350ec4777d8cd7f577f908cbe70f6c9105ab89402b13d3fa7fa`。
- `dist/osv-sandbox-2026.11.03-rc52-linux-arm64.test-signed.tar`：`157578fd263c113246a3d184683818932a260fe7ec617178b73d6dab5738e2fc`。

发布配置默认 `baseline`；包内签名覆盖的 `docs/security-profile.json` 如实说明实际配置。`extended` 才要求完整漏洞快照重放，未知配置拒绝。四项构建门禁回归包括 baseline 确实进入独立启动性能检查并因目标未达而失败，以及测试标记不能形成正式包。已有漏洞匹配未被改写为已修复。正式签名、用户延后的域名证书、生产宿主与性能目标继续独立跟踪；本批不重复执行无变化的 OSv 科学模板与深度安全审计。

[最终功能回执]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/acceptance.json`）汇总全部摘要；[服务器退役核验]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/server-final-cleanup.json`）确认服务、VM UID 进程、任务与 cgroup 均无残留，保留结果与审计后清除约 396.7MiB 可重装副本。[本地清理]（历史附件已缺失，原路径：`../../results/2026-11-03-workspace-operations/local-cleanup.json`）删除未签名失败 staging、最终重复 staging 与上传归档；当前包、双架构独立安装器、真实依赖和证据保留。
