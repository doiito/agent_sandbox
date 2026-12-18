# 2026-10-29：rc6 双架构离线包与能力契约增量验收

本轮在 [rc5 离线验收](2026-10-29-offline-release-r5.md)之后加入 `GET /v1/capabilities`，使用同一组临时**测试密钥**重建 x64/ARM64 包。源码工作树尚未提交，因此打包显式使用 `RELEASE_ALLOW_DIRTY_TEST=1`，包名为 `.test-signed.tar`，release manifest 修订值含 `-dirty-test`。这些制品不能当作正式生产发行。

| 项目 `dist/` 制品 | SHA-256 |
|---|---|
| `osv-sandbox-2026.10.29-rc6-linux-amd64.test-signed.tar` | `dfdfd355cb5f90ceb84d2b2d5ca1773ea2f556c488bcf2d43a23b4280ac1c7c4` |
| `osv-sandbox-2026.10.29-rc6-linux-arm64.test-signed.tar` | `af315b60e7c95f8a3f7d05e6b0414457c1f3f82f6a9d7e87db07cc896f62f469` |

已有独立静态 x64 验证器 SHA-256 `1bdd197638b8f3fd57f6c3b7a99c17121de339b02f829c23647a5c2db2aed1bb` 对两包 `verify` 均通过（ARM64 包显式指定 `-arch arm64`），均为 22 个 payload 文件。x64 在本地安装为 root 拥有的版本目录，Go API 静态链接，Firecracker 为静态 PIE；用包内 loader 和库运行包内 `mkfs.ext4`，32 MiB 镜像经 `dumpe2fs` 确认为 ext4。真实随包运行的内核、rootfs、VMM、mkfs loader/库继续保存在项目 `assets/offline/linux-amd64/` 和 `assets/offline/linux-arm64/`，`/tmp` 仅用于构建暂存与验证。

ARM64 QEMU 使用 Debian 6.1 ARM64 验证启动内核和真实 rc6 包，通过签名验证、离线安装、包内 mkfs、agent 协议、边界五项，输出 `ARM64_QEMU_TEST_PASS`。原始日志 `results/2026-10-29-offline-release/arm64-qemu-rc6.log` SHA-256 为 `663a2bae107e682833ab2a246ef84227048862390b7bc9f2a3d15f0d7793dfd6`。这仍不是 ARM64 KVM 宿主验收，按用户明确范围不执行后者。

指定 x64 服务器 `validation-host` 接收包后 SHA-256 与本地一致。独立验证器在 `sudo unshare -n` 的空路由表命名空间中再次验签。随后用包内安装器建立独立 `v8` 版本目录，并启动两个 `PrivateNetwork=yes` 临时 systemd unit；API 与 launcher 各自路由表为空。测试从 API 的网络命名空间经回环 TLS 1.3 mTLS、租户 token、Unix launcher、jailer 到真实 KVM Linux guest，**24/24 API 用例通过**，包括新能力报告与错误 token 拒绝。宿主实际观察 13 台 VM，UID/GID、seccomp、capabilities、cgroup 限额无违规，最终任务目录、cgroup、进程残留均为空。

原始归档 `results/2026-10-29-offline-release/v8-results.tar.gz` SHA-256 为 `71ab6854e5649b56693df9fe559ea672556d227e5cede4dbce438148481ea8a0`，内含 `api-e2e.json` 与 `host-inspection.json`。验收后已停用并移除 v8 临时 unit，删除测试 TLS 私钥、token 和配置，保留无秘密的安装版本与证据。`production_ready=false`、`production_validated=false`：宿主 swap、有效域名证书、正式签名及生产激活/回滚门禁尚未通过。本轮完整 `bash scripts/verify.sh ci` 通过；云端 CI 与正式发布不据此宣称完成。
