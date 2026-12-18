# 2026-10-30：Linux guest session 协议与 rc14 双架构离线包

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0018](../adr/0018-linux-guest-session-protocol.md) 和[自评审](../reviews/2026-10-30-linux-guest-session.md)，Linux guest 保留 `fc-agent/v1` 一次性任务，同时加入内部 `fc-agent/v2` 的 `ping/run/shutdown`。v2 在同一 VM 中连续执行命令并保留 `/workspace`；只接收 host CID 2，限制请求帧、I/O 等待、命令数和 guest 租期。对外 session API、租户绑定、配额与审计尚未实现，E2B 固定矩阵仍为 0/34。

| rc14 测试签名包 | SHA-256 |
|---|---|
| x86_64 | `943b9610cd8d5d3c396ac6cac3fa0b7b66d78ac2692c4ccc438233d269e91438` |
| aarch64 | `cd6710e876a54ee0bec4ae6ed513bd4c6924f0fc72bac522adf730817f0e261c` |

真正运行的 agent 与 rootfs 已放入项目 [`assets/offline/`](../../assets/offline/README.md)并更新两套 `SHA256SUMS`：x64 agent `fbc67f94f673ebb1f763e014f5fd7d4f3f043c0291baf2c9d1d41a555c8f0ddc`、rootfs `c7447da1389c027cd5c5e99ffaeacedd23835da58583ffa49d8c0636c6759564`；ARM64 agent `676ba3ed7139992062db2aa80d3af48a401d1ad1da2e3bf65951ce9e3d253442`、rootfs `881604bd438227b34feb97240997660cb88c1103e93f8283feb177bd468f8574`。两目录摘要校验和 rootfs/agent 一致性检查通过。独立编译的 x64 静态验证器 SHA-256 `7e219821a7c909912300f0ff97e11c1dfc94350a201f9fe0e6858f50559820c1` 分别以目标架构验签两个包，各 28 文件。[x64 rc13→rc14 清单比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/compare-rc13-rc14-amd64.json`）及[ARM64 比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/compare-rc13-rc14-arm64.json`）显示仅 rootfs、随之变化的配置摘要、SBOM 与签名 manifest 改变；因为运行载荷变化，重新执行完整 x64 KVM 回归。

`bash scripts/verify.sh ci` 本地通过，包含 Go test/vet/race、Rust 11 项单元测试与 Clippy、SDK 契约、发布门禁和文档结构。ARM64 用 Debian 6.1 验证启动内核在 `QEMU -nic none` 下运行真实 rc14 包，通过验签、安装、包内 Python/Node SDK 摘要、包内 `mkfs.ext4` 格式化、agent 协议/边界以及新增 v2 ping、非法操作、TTL、请求帧四项。[ARM64 QEMU 原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc14.log`） SHA-256 `4bffe67e22bfbbb30a6705ec96a010a43a91385b85afd7ad032863be8505d511`。按用户确认，本轮不做 ARM64 KVM 真机验收。

指定服务器 `validation-host` 接收的 x64 tar 摘要与本地相同，独立验证器在 `sudo unshare -n` 空路由环境验签通过。`v29` 独立 fixture 使用 `PrivateNetwork=yes` 的临时 API/launcher unit，从已安装 rc14 包启动真实 Firecracker KVM。测试入口需进入 API 的网络命名空间：首次从宿主默认命名空间调用时全部连接失败，未执行任务；改用 `nsenter -t <临时 API PID> -n` 后完整 [API 28/28 报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/api-e2e-v29-rc14.json`）通过，SHA-256 `a7167c9fdbc3d1249338779db22863262141d8e7826c06f42f3eada20d0eb443`。[宿主采样报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-v29-rc14.json`） SHA-256 `ac9d643220fa9a3bbf4552cca78f38e5b4efb2a1074aee2e99a5cbaa7f4b1a5b`，观察 14 台 VM，UID/GID 230000、seccomp=2、capabilities=0、cgroup 限额符合断言，最终目录、cgroup、进程零残留。

另用同一已安装 rootfs 直接启动一台隔离 jailer VM，真实 vsock 依次执行 v2 `ping`、写工作区、读取同一文件、后台进程清理、非法操作拒绝和 `shutdown`；VMM 退出且工作目录/cgroup 清理成功。[原始 KVM 日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/session-kvm-v29-rc14.log`） SHA-256 `430f71ce987cce7c17c12f1dbf2a31bd49a83a639b11b1bdd3acfcddf4c1ba14`；测试代码在 [`linux_guest_session_kvm_test.go`](../../internal/sandbox/linux_guest_session_kvm_test.go)。

`v29` 临时 unit、TLS 私钥、token 和配置已清理，生产 unit 均为 inactive；未启用生产服务。宿主 swap 仍使 production doctor 不 ready，域名证书已过期；rc14 使用临时测试签名并含 `-dirty-test` 修订，不能作为正式发行或流量切换依据。正式签名、有效证书、宿主基线、完整 session API 与后续发布门禁继续待完成。
