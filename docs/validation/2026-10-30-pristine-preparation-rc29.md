# 2026-10-30：rc29 pristine 准备协议与双架构验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

依据 [ADR-0030](../adr/0030-pristine-guest-preparation.md)与[实施前自评审](../reviews/2026-10-30-pristine-guest-preparation.md)，实现 Linux guest 的 `fc-agent/v3` 一次准备协议。受信任 boot arg 开启 pristine 模式，准备前拒绝执行和旧协议，准备时绑定随机 nonce、session ID 与租期；在 guest 内写入输入并将 tmpfs remount 为 readonly/nodev/nosuid/noexec。准备失败、重复准备或绑定不符使 guest 终止；session 可在同一绑定中执行多条命令，job 只执行一次。

这是内部协议验收。普通 API 仍走原 cold 路径，未开启 warm pool；不能据此声称预热领取、后台补池或毫秒级启动已经交付。

| 架构 | rc29 测试签名包 SHA-256 | 验收 |
|---|---|---|
| [x86_64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc29-linux-amd64.test-signed.tar.gz`） | `13c8eb10bf1804ba71449a13bcf670dfd896520e94c95bf045fd1c633704e757` | 指定服务器 validation-host 核对 tar/验证器/测试程序摘要，断网命名空间验签，独立夹具安装后执行真实 KVM 协议和 API/SDK 回归 |
| [aarch64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc29-linux-arm64.test-signed.tar.gz`） | `145437777cab766c7aaae5534811a2bec074503d2a188d69dd8ede2e7e1b5a13` | 无网卡 QEMU 真包验签、安装、SDK、mkfs、原生 ARM64 Go/Rust 功能共 21 项检查通过；ARM64 KVM 按用户范围免验 |

## 指定服务器的协议验收

夹具 `/var/lib/osv-offline-validation-20261030-rc29base` 使用已安装且验签的 rc29 kernel/rootfs。诊断 [Go 驱动](../../internal/sandbox/linux_pristine_kvm_test.go)在宿主以 root 创建独立 jail/cgroup，guest 中执行 uid 为 10000，顺序启动 7 个实际 Firecracker KVM 用例：

1. 准备真实嵌套输入，检查 readonly/nodev/nosuid/noexec 挂载、写入与执行拒绝、同绑定命令间 workspace 保留；再次 prepare 被拒绝且 VM 退出。
2. 未准备即 run 被拒绝且 VM 退出。
3. 旧 v2 协议降级被拒绝且 VM 退出。
4. 准备后改变 nonce 被拒绝且 VM 退出。
5. job 模式返回正确 stdout 后 VM 自动退出。
6. 1 秒租期内没有后续请求时，VM 仍自动退出。
7. 绕过 host 预校验发送 `a`、`a-`、`a/b` 文件/父目录冲突，guest 独立拒绝且 VM 退出。

[原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/pristine-kvm-rc29.log`） SHA-256 `86e0776d723034080a0ec3a26d36a9625d0a9bd762bc1181d9ed95ac687028d6`；[绑定报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/pristine-kvm-rc29.json`） SHA-256 `4476358c5629733a6f59b96cfc074e59140c4ce518d7e90f78a7ef14b54d6b29`。报告绑定候选、夹具配置及静态测试程序摘要；测试程序 SHA-256 为 `d6130ffcce040828a69dd409ab14183100b7154f3688541c373476bc37ff9340`。此驱动不经过公开 API，不替代未来 pool 所有权和调度验收。

## 回归与 ARM64

同一包安装后的 [Python SDK]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-rc29.json`）与 [Node SDK]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/node-sdk-rc29.json`）通过 job/session/文件和固定 E2B 显式适配层正反例。[API 报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/api-e2e-rc29.json`）为 28/28；[宿主报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-rc29.json`）观察 14 台 VM，验证非 root、seccomp、capabilities 和 cgroup 限制，结束后目录/cgroup/进程零残留。专用 unit 及测试 TLS/租户凭据已清理；服务器和项目均保留结果。固定 E2B 矩阵仍为 10/34，本轮未增加兼容计分。

[ARM64 QEMU 原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc29.log`） SHA-256 `a84cf43a7c63961be7833d07c87bdf7249fa472ccb699c9e958e83af7de132fd`。其中 `agent-pristine-readonly-mount` 在真实 guest 内挂载 tmpfs、执行准备、验证写入返回 EROFS；该特权测试在普通本地 CI 中明确标记 ignored，只在验证 guest 显式执行。此前 `/tmp` 验证内核已被清理，本轮从 Debian 官方仓库恢复 6.1.0-50-arm64 / 6.1.176-1 内核及配套模块，全部保存于项目 `build/validation/qemu-arm64/`；[验证输入摘要]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc29-validation-inputs.sha256`）记录新内核与模块，未宣称与历史内核摘要相同。该内核仅供 QEMU 验证，发布包运行资产仍位于 `assets/offline/`。

[候选 CI]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/ci-rc29.log`）退出 0，SHA-256 `32e3eaff955d521e9c26d0c839c84da615f2aa1a732abeba5d9d8fe417d1496d`；包含 Go/vet/race、Rust test/clippy、双语言契约与静态构建。Linux guest 21 项本地测试通过，1 项特权挂载测试 ignored。新增状态/绑定/路径/冻结失败检查通过；发现并修正了父目录冲突检查、读取 cmdline 前挂载 proc、空输入文件的 JSON 编码以及 prepared idle 截止时间问题。

已验签的 [x64 变更比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc28-rc29-amd64-comparison.json`）与 [ARM64 比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc28-rc29-arm64-comparison.json`）确认 guest rootfs、host 二进制和相关清单/配置变化；SDK、VMM、kernel 与运行库保持原摘要。旧 `/tmp` 测试签名私钥被清理后，本轮重新生成测试密钥，存于项目 `build/validation/rc29/keys/`，使用各自公开密钥独立验证旧、新候选；没有上传私钥。

## 尚未通过的门禁

[启动门禁报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/startup-gates-rc29.json`）仍为 `target_met=false`，`--require-target` 退出 1。VMInstance 所有权、后台有界补池、健康/模板淘汰、领取取消和 pool crash 回收待实现，warm/snapshot/cold 的真实 KVM 性能批次尚无有效证据。宿主 swap 使 production doctor 未就绪；本轮是 dirty-test 测试签名候选，正式签名和生产域名 TLS 等原有缺口继续保留。
