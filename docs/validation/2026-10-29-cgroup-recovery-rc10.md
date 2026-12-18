# 2026-10-29：rc10 cgroup 恢复与离线包验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本轮按 [ADR-0014](../adr/0014-cgroup-owned-recovery.md) 收紧生产 launcher 的故障恢复。重启对账只处理专用父 cgroup 下格式合法的任务叶子：通过 `cgroup.kill` 终止成员，再删除叶子和工作目录；不依据历史 lease 的 PID 或进程组 ID 发信号。缺失 lease、仅有 cgroup 残留均可对账；有存活 lease 但缺失专用叶子、清理失败时保留现场并拒绝继续。任务正常收尾的清理失败会令请求返回不可用错误、锁存后续准入、使 doctor 不就绪。lease 采用文件和目录 `fsync`。

定向 Go 测试覆盖伪造 lease 指向无关进程、损坏 lease、仅有 cgroup、无关名称保留、kill 失败与叶子缺失时保留现场、故障锁存后的准入和 doctor。完整 `bash scripts/verify.sh ci` 已通过。指定 x64 服务器另以 root 在独立 cgroup 父目录运行真实内核故障测试：将两个 `sleep` 成员分别放入“带伪造 lease 的工作目录”及“仅有 cgroup”的叶子，运行实际对账，确认两个叶子和工作目录清除，lease 指向的无关进程存活，非任务目录保留。测试通过，临时父 cgroup 已删除；[原始日志]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/cgroup-recovery-rc10.log`） SHA-256 `f9b0bd964102eaeed43af1842f9cd3a720283b49c7f4ac7f209bed0554a6a987`。该主机测试二进制 SHA-256 `49cecd06baced9899b41e3306d212631f2c498264265a1ffdf040f537750f11e`。

| 测试签名离线包 | SHA-256 |
|---|---|
| `dist/osv-sandbox-2026.10.29-rc10-linux-amd64.test-signed.tar` | `11a17c1fb76776a0948934e2b0e269cdf0dd922d6151e4abf7e2683575c5fc11` |
| `dist/osv-sandbox-2026.10.29-rc10-linux-arm64.test-signed.tar` | `24b892aabbc463fce5084865c49cd4f6e9d49821dd13f3cff1dabbadfb9d9593` |

ARM64 QEMU 使用 Debian 6.1 验证启动内核及**真实 rc10 包**，通过验签、离线安装、包内 mkfs、agent 协议与边界五项；[原始日志]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/arm64-qemu-rc10.log`） SHA-256 `4ce68d4440c097b5664d58e0463317d465f32511a5ba49e465f68a3787edb344`。ARM64 KVM 真机按用户明确范围免验。

rc10 与已完成 10/10 隔离切换/回滚的 rc9 包内安装器在两架构逐字节相同：x64 SHA-256 `9c596269a607ad43a5b61e5e78ca3259b6058b121783de9f6c5695c9cf2aa527`，ARM64 SHA-256 `039b0fbf05b123e0cd4eea13db0b63d0451d33b330089f769bf55660e8d7a6e6`。因此 rc9 切换门禁结果适用于该未变工具。补加测试代码后重新构建的 x64 launcher SHA-256 `4096c2d3a5d880301aa842518db508a1b6ff5b5f3f77db462ff83b638182d690`，与 rc10 包内运行字节相同。

指定服务器 `validation-host` 接收的 x64 原始 tar SHA-256 与本地一致。沿用事先独立提供的测试公钥及静态验证器，在 `sudo unshare -n` 无路由命名空间验签 22 个文件。包安装到独立 `v11` 目录，API/launcher 临时 systemd unit 各自启用 `PrivateNetwork=yes`，命名空间内只有回环网卡且无出站路由。从 API 网络命名空间经 TLS 1.3 mTLS、租户 token、Unix launcher、jailer 到真实 KVM Linux guest，**28/28 API 用例通过**。宿主观察 14 台 VM，非 root UID/GID、seccomp、capabilities、cgroup 限额均符合断言，最终工作目录、cgroup、进程零残留。[原始结果归档]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/v11-results-rc10.tar.gz`） SHA-256 `6738ebde7916fb5d4143e821562caa0aa9623bb8e0e62555ad614962ae48abda`，含 `api-e2e.json` 与 `host-inspection.json`。临时 unit 已停用和移除，测试 TLS 密钥、token、配置已删除。

本轮为未提交源码和临时密钥生成的 `.test-signed.tar`，不是正式发行；真实运行依赖在项目 `assets/offline/`，`/tmp` 仅存验证资源。宿主 swap 仍使生产 doctor `ready=false`；用户尚无续期的域名证书，正式签名与生产流量切换也未验收。ARM64 KVM 与长稳、灾难恢复门禁未纳入本轮结果。
