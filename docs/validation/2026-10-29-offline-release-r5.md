# 2026-10-29：离线发布 rc5 增量验收

本轮在 [rc4 双架构验收](2026-10-29-offline-release.md)之后，加入生产 API 的 `-require-production` 门禁和发布来源标记，并重新构建双架构候选包。范围是断网目标机安装与运行验证；`-dirty-test` 表示源码工作树未提交，包由临时测试密钥签名，**不能作为正式生产发行**。

## 制品与来源

| 项目 `dist/` 文件 | SHA-256 |
|---|---|
| `osv-sandbox-2026.10.29-rc5-linux-amd64.test-signed.tar` | `d2f4818d8d62a74eafe1617a389ac0a6d875719ad4300a1255ef07dd9267fe02` |
| `osv-sandbox-2026.10.29-rc5-linux-arm64.test-signed.tar` | `4678dc6b5a62910f210eb21b95f08a5d31e296f871e43d8f73f93bd72e052633` |

独立的原有 x64 静态验证器（SHA-256 `1bdd197638b8f3fd57f6c3b7a99c17121de339b02f829c23647a5c2db2aed1bb`）对两包 `verify` 均通过。release manifest 的修订值是 `ce9a4282e3e659fbe4d90dd88eddc0da42043ca4-dirty-test`。`scripts/test-release-provenance.sh` 验证脏工作树在未显式允许时被拒绝，显式测试候选若无 `.test-signed.tar` 后缀也被拒绝。`scripts/verify.sh ci` 在允许 Unix socket 的执行环境退出 0，覆盖 Go test/vet/race、Rust test/clippy、双语言构建、文档与来源测试。

## 本地与 ARM64 QEMU

x64 包在本地安装到测试根目录，解出 22 个文件。ELF 架构与静态 Go 程序、Firecracker、jailer 和包内 `mkfs.ext4`/loader 一致；生产 API unit 的 `ExecStart` 含 `-require-production`。

ARM64 QEMU 以 Debian 6.1 ARM64 内核作**验证启动资源**，使用真实 rc5 ARM64 包完成签名验证、安装、包内 loader/库运行 `mkfs.ext4`、agent 协议和输出边界五项测试；结果为 `ARM64_QEMU_TEST_PASS`。原始日志 `results/2026-10-29-offline-release/arm64-qemu-rc5.log`，SHA-256 `31108e38515dca08e66035078497b8df4434694222b7cdbc40925978aa6d3bf6`。最终随包运行的 ARM64 Firecracker 内核、rootfs 和库保存在项目 `assets/offline/linux-arm64/`；此 QEMU 测试不等于 ARM64 KVM 宿主验收。

## 指定 x64 服务器

在用户指定的 `validation-host` 上，非 root SSH 登录后通过 `sudo -n unshare -n` 创建无路由网络命名空间。传输后的 x64 包 SHA-256 与本地一致；`ip route show` 无输出。使用服务器上独立保留的上述静态验证器，在该命名空间内完成 `verify` 与 `install`，输出 `verified version=2026.10.29-rc5 arch=amd64 files=22 commit=ce9a4282e3e659fbe4d90dd88eddc0da42043ca4-dirty-test`。测试安装目录为 `root:root 0755`，22 个文件，API unit 包含 `-require-production`。包内 glibc loader、库和 `mkfs.ext4` 在无路由命名空间实际格式化 32 MiB 镜像，`dumpe2fs` 显示 `extent`、`64bit`、`metadata_csum` 等特性。

另外从该 rc5 包建立独立的 `v7` 测试根目录和两个临时 systemd unit；API 与 launcher 都启用 `PrivateNetwork=yes`，各自网络命名空间只有 `lo` 且路由表为空。测试进程进入 API 的网络命名空间，经回环 mTLS 调用 API，再通过 Unix socket 到 launcher，启动真实 Firecracker/jailer/KVM Linux guest。22/22 API 用例通过，宿主实际观察到 13 台 VM；UID/GID、seccomp、capabilities、cgroup 限额没有违规，任务目录、cgroup、进程残留均为空。原始归档 `results/2026-10-29-offline-release/v7-results.tar.gz` SHA-256 为 `c63d673e5df385d4153abf06b8aa46b5f9d807c717a34586f2a17662d35cdf74`，内含 `api-e2e.json` 与 `host-inspection.json`。这是两个服务无外网路由的验收，整台宿主并未物理断网。

验收后已停用并移除 `v7` 临时 unit，删除测试 TLS 私钥、token 和配置；证据文件保留。没有改动既有业务 unit。`api-e2e.json` 仍显示 `production_ready=false`、`production_validated=false`：宿主 swap、有效域名证书、正式签名及生产激活/回滚门禁尚待处理。
