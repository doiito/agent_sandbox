# 2026-10-30：rc17 公开 session API 与双架构离线候选最终验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

rc17 在 [rc16 公开 API 验收](2026-10-30-host-session-rc16.md)上修复了收尾评审发现的租户配额时序：正常删除先等 launcher 完成 VM/cgroup/workdir 清理并返回确认，之后释放租户槽；命令取消或连接损坏导致确认丢失时，API 立即隐藏 session，并将租户槽保留 15 秒，覆盖 launcher 的最长强制清理窗口。若 launcher 清理失败，其全局容量继续被占用并拒绝新准入。更新了 [ADR-0019](../adr/0019-host-owned-sessions.md)、生产手册及测试。定向 Go race 测试验证删除等待确认、失联隔离与租期释放；`bash scripts/verify.sh ci` 全套通过。

| rc17 测试签名包 | SHA-256 |
|---|---|
| x86_64 | `0c9d939967cef11cdd4482797e69cabd8d6342a0647a185118e8db5ec56be334` |
| aarch64 | `d364f39f13856ef12e0fa718cbf8d2e88c1eb284dfd8feedd2e9161d017bfdfb` |

两包均通过独立验证器的签名、架构和 28 文件清单校验。ARM64 在 QEMU `-nic none` 下对真实 rc17 包完成验签、安装、包内 Python/Node SDK 摘要、包内 `mkfs.ext4` 格式化、agent 协议/边界和四项 session 协议检查，十一项通过。[ARM64 QEMU 原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc17.log`） SHA-256 `774ca008bb5323d4a43f3f79d4f2d7d45f39289f6ad72fd2a00c54c20d2a5171`。ARM64 KVM 部署验收按用户确认免做；项目实际运行依赖继续保存在 [`assets/offline/`](../../assets/offline/README.md)，构建与验证暂存目录可以使用 `/tmp`。

指定服务器 `validation-host` 收到的 x64 原包 SHA-256 与本地一致；`sudo unshare -n` 空路由环境独立验签通过。全新 `v32` fixture 无网络安装、`PrivateNetwork=yes` 启动，真实 mTLS→非 root API→root launcher→jailer→KVM VM→guest vsock 路径完成以下验收：

| 报告 | 结果 | SHA-256 |
|---|---|---|
| [公开 session API]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/session-api-v32-rc17.json`） | 26/26；同一 VM 工作区、跨租户 404、配额 429、命令状态、租期、断连隔离/恢复、零残留 | `bdc53aeb15fd6fa8abc625df4b3addc85c9e21018f021f7a3853ca4642483c8f` |
| [一次性任务 API]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/api-e2e-v32-rc17.json`） | 28/28；旧路径回归通过 | `d23bac6c9331bea046daed27f436377f737a188bf55bd25eba9e89d6f89572df` |
| [宿主隔离检查]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-v32-rc17.json`） | 观察 14 台 VM；独立 UID/GID、seccomp/capability/cgroup 限额符合断言；最终进程、工作目录、cgroup 零残留 | `b01c5925d78b88eb05a5ab47badfba7b02786b4f463d4c42d42b44f47ebb41b6` |

`v32` 临时 unit、TLS 私钥、token 和配置已清理；正式生产 launcher/API unit 保持 inactive。rc17 包仍是临时测试签名、`-dirty-test` 修订，有效期至 2026-11-28T00:00:00Z，不能作为正式生产发行。正式发行仍需受控私钥重签、续期域名证书、消除宿主 swap 导致的 production doctor 不就绪并完成生产流量切换门禁。E2B 2.51.0 固定矩阵仍为 0/34；现有 Python/Node 原生客户端尚无 session 方法，公开 HTTP API 的真机通过不计入 E2B 兼容分数。
