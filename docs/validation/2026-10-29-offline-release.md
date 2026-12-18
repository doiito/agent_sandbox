# 2026-10-29：双架构离线发布验收

范围：目标机离线安装与运行；不要求断网从源码重建。ARM64 本轮按用户确认，只验交叉编译与 QEMU 功能，不验 ARM64 KVM 真机。候选包用临时测试密钥签名，**不是正式生产发布**。

## 制品与本地门禁

真正运行的 Firecracker、jailer、内核、rootfs、agent、`mkfs.ext4` 及其加载器和七个库均在项目 [`assets/offline/`](../../assets/offline/README.md) 的架构目录中，不依赖 `/tmp`。两目录 `sha256sum -c SHA256SUMS` 全部通过；Git 忽略规则已放行两个 rootfs。`./scripts/verify.sh ci` 退出 0，包含 Go test/vet/race、Rust test/clippy 与构建。离线包包含独立的签名 release manifest、签名 artifact manifest、SBOM、静态 API/launcher/安装器、配置模板和 systemd unit。安装器的完整性、架构、过期、路径穿越及原子提交回归通过。

| 候选文件（项目 `dist/`，Git 忽略） | SHA-256 |
|---|---|
| `osv-sandbox-2026.10.29-rc4-linux-amd64.test-signed.tar` | `c1b9ce4647e05fa8bc9a052505b023cff784e18e2bb378831b3afd0300c61be5` |
| `osv-sandbox-2026.10.29-rc4-linux-arm64.test-signed.tar` | `b6bc90e81dcd5d17e339b0153ac5290240fb2877512bfc41f04bb56f3de74642` |
| `osv-offline-release-linux-amd64` | `1bdd197638b8f3fd57f6c3b7a99c17121de339b02f829c23647a5c2db2aed1bb` |
| `osv-offline-release-linux-arm64` | `d3a6e401f76ce938899031c865d7435de63ddb545b14a1cb40505a4ce84a5f39` |

## ARM64 QEMU 功能

QEMU 启动 ARM64 guest，使用真实 arm64 候选包完成签名验证、安装、包内 `mkfs.ext4` 实际格式化、agent 协议和输出边界测试，五项全部通过，日志末尾为 `ARM64_QEMU_TEST_PASS`。QEMU 启动用内核是临时验证资源；最终发布包的 ARM64 内核与 rootfs 均在项目资产目录。原始日志：`results/2026-10-29-offline-release/arm64-qemu.log`，SHA-256 `660dd43cce4d3eb72d6a3b361b74e0c97822475d84ce9f78704f45bf3055c498`。此结果不代表 ARM64 Firecracker/KVM 宿主已验收。

## 指定 x64 服务器

在用户指定的 `validation-host`（Debian 12）使用独立测试根目录与临时 systemd unit，没有修改既有业务 unit。`v6` 安装测试用 `unshare -n` 建立无路由的网络命名空间，在其中运行独立取得的静态验证器 `verify` 与 `install`，成功安装 22 文件的 rc4 包；版本目录直接为 root 所有的 `0755`，没有人工修正权限。原始输出、空路由与权限记录在 Git 忽略的 `results/2026-10-29-offline-release/v6-*`。

`v5` 运行测试将 **API 和 launcher 两个 unit** 都设置 `PrivateNetwork=yes`，各自网络命名空间仅有 `lo`，路由表无出站路由。测试进程进入 API 命名空间，通过回环 mTLS 调用 API；API 经 Unix socket 调用 launcher，再启动真实 Firecracker/jailer/KVM Linux guest。22/22 API 用例通过，宿主实际观察 13 台 VM；UID/GID、seccomp、capabilities、cgroup 限额和退出回收无违规，最终 job 目录、cgroup、进程残留均为空。安装包摘要与本地候选一致。保留的原始归档 `results/2026-10-29-offline-release/v5-results.tar.gz` SHA-256 为 `ae625eefab18100f0df2ddc0cce7e03060d2f524d3f2f3485a3b9392c8c9c9d1`，其中 `api-e2e.json` 为 `90338c37335f2e883cc65bbd382d3ca33dd142e0fe0ca423c1303af22e7e0108`、`host-inspection.json` 为 `5f829a20f239d1e4b5c72414361a3e346974bc753471af20d8b7459c2f1b250e`。

以上是安装与两个服务无外网路由的功能验证；整台宿主机并未物理断网。`v3`、`v4`、`v5` 的隔离 unit 均已停用并移除，测试证书私钥和 token 已清除，结果证据保留。宿主 swap 仍开启，因此 production doctor 的 `ready=false`、`production_validated=false`；尚不能宣称生产就绪。`ubiz.cc` 有效域名证书尚未取得，域名 TLS 验收待续证。正式发布还需受控私钥重新签名、可信渠道分发验证器和公钥，以及生产激活/回滚演练。
