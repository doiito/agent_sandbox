# 2026-10-29：rc11 launcher 崩溃恢复与离线回归

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本轮接续 [rc10 cgroup 恢复](2026-10-29-cgroup-recovery-rc10.md)，在指定服务器上注入**真实 launcher 主进程 SIGKILL**。首轮 rc10 `v12` fixture 在 VM 已写 lease 并进入专用 cgroup 后崩溃，重启前确有工作目录和 cgroup 叶子残留；重启对账清除了两者，无关宿主进程存活，后续 VM 成功。但在途 API 请求错误地返回 HTTP 400，违反了“服务故障应报不可用”的语义。[首轮原始结果]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/launcher-crash-rc10.json`） SHA-256 `1a428c865883396862ce433cc99516067d15ed19826a5916f638f176b62e4147`。

修复 `LauncherClient.Run`：Unix RPC 传输/协议失败与缺失运行结果统一归为 `ErrUnavailable`，HTTP 返回 503；通过多重 `%w` 保留原始取消错误。断开 launcher 连接的定向回归、取消回归及完整 `bash scripts/verify.sh ci` 均通过。故障脚本 `scripts/e2e-launcher-crash.py` 只接受 `osv-offline-validation-20261029-*` 隔离 fixture，先检查配置路径、unit 状态与空任务现场，再触发 SIGKILL；必须在重启前观察到残留，重启后确认清零、无关进程存活、在途请求 503、后续任务成功。

| rc11 测试签名离线包 | SHA-256 |
|---|---|
| `dist/osv-sandbox-2026.10.29-rc11-linux-amd64.test-signed.tar` | `2bedd3c69bdd18c299e79d815f25e09d315b553a1998e7e44dd86ca46ca1f1cb` |
| `dist/osv-sandbox-2026.10.29-rc11-linux-arm64.test-signed.tar` | `1377328ec5f42be690e03e5b7a16173d09fec22e13321b9c863007e9a057bd33` |

ARM64 QEMU 用真实 rc11 包完成验签、离线安装、包内 mkfs、agent 协议与边界五项；[原始日志]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/arm64-qemu-rc11.log`） SHA-256 `1177c4fa4bb4b48abffc61131a3c32b21caa7fc1b0edd9eee3b8c4434992b13b`。QEMU 使用 Debian 6.1 ARM64 验证启动内核；ARM64 KVM 真机按用户明确范围免验。

离线网络边界复核发现原 QEMU 命令没有显式禁用默认网卡，因此用 `-nic none` 修正测试脚本并对**相同 rc11 包**重跑全部五项，通过 `ARM64_QEMU_TEST_PASS`；日志中也不再出现 `virtio-net` 设备。[无网卡原始日志]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/arm64-qemu-rc11-no-nic.log`） SHA-256 `ec0d313a2f8473460ceac4bfcc2e135e7996d365fe5be6d3ff4c5f771f95170f`，脚本 SHA-256 `cd7117f30a7dbfeaf18662fcbee0009748c3361e0b9004ddb8794fe587d28c9d`。此处的“离线”是 QEMU guest 无网卡、包内运行不下载依赖；宿主编译环境未要求断网。

rc11 包内离线安装/切换工具与 [rc9 10/10 切换回滚候选](2026-10-29-offline-release-r9.md)逐字节相同：x64 SHA-256 `9c596269a607ad43a5b61e5e78ca3259b6058b121783de9f6c5695c9cf2aa527`，ARM64 SHA-256 `039b0fbf05b123e0cd4eea13db0b63d0451d33b330089f769bf55660e8d7a6e6`。

指定服务器 `validation-host` 收到的 x64 原始 tar 与本地摘要一致；独立静态验证器在 `sudo unshare -n` 无路由环境验签 22 个文件。`v13` 独立 systemd fixture 的 API/launcher 各启用 `PrivateNetwork=yes`。完整真实 KVM API 回归 **28/28 通过**，观察 14 台 VM，UID/GID、seccomp、capabilities、cgroup 限额符合断言，目录/cgroup/进程零残留。随后同一 fixture 运行崩溃测试：重启前目录和 cgroup 叶子均在；重启后均消失，无关宿主进程存活；在途请求返回 **503**，新任务 **200 succeeded**，最终零残留。[原始结果归档]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/v13-results-rc11.tar.gz`） SHA-256 `c623ab39127006e1bfe2c7a17f4e5a036d6339aa298b25f3a7eb1ad298a606b2`，包含 `api-e2e.json`、`host-inspection.json`、`launcher-crash.json`。临时 unit 已停用和移除，测试 TLS 密钥、token、配置已删除。

另在同一服务器用事先独立提供的静态验证器和测试公钥，执行 `sudo unshare -n ./osv-offline-release-linux-amd64 install`，将**相同 rc11 包**安装到新的 `/var/lib/osv-offline-validation-20261029-v15/releases/2026.10.29-rc11-linux-amd64`；命令退出 0，独立 `unshare -n ip route show` 为空。已安装 22 个文件，包内安装器 SHA-256 为 `9c596269a607ad43a5b61e5e78ca3259b6058b121783de9f6c5695c9cf2aa527`，与 rc11 tar 内容一致。该目录未启用任何 unit，生产服务仍 inactive。

复核时将故障注入条件再收紧为“专用 cgroup 中的实际成员 `comm=firecracker`，且 API 在途请求仍未完成”。使用**相同 rc11 包**的独立 `v14` fixture 重跑后通过：重启前的孤儿目录及叶子均存在；在途请求 503、后续 VM 成功，最终零残留。[v14 原始结果]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/launcher-crash-v14-rc11.json`） SHA-256 `6db2596514a11d7b0c86d2b7e23235b2e1421c15dcd6b9be6d0c70271823dbda`；故障脚本 SHA-256 `587e1de81b4e04f506adc435747405b8ae5058b03ffe9f060d5bc94db2461d42`。`v14` 临时 unit 与测试凭据同样已清理。

rc11 仍由未提交源码及临时密钥生成，属于 `.test-signed.tar` 验证候选。真实运行依赖保存在项目 `assets/offline/`；宿主 swap、正式发布签名和已过期的域名证书仍阻止生产 ready，生产流量切换、长稳和灾难恢复未由本轮证明。
