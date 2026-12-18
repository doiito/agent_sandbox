# 2026-10-30：rc13 双租户并发与速率配额真机验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0002](../adr/0002-host-enforced-isolation.md) 和[实施前自评审及复核](../reviews/2026-10-30-tenant-quota.md)，在指定服务器 `validation-host` 的全新 `v28` fixture 安装 x64 rc13 已验签离线包（SHA-256 `a299db04841cfd3eac095272b0c6ee3a7905e5cefdec2dfa9bb27f9df872932b`）。API/launcher 使用 `PrivateNetwork=yes`，两个独立 bearer 租户共享全局并发上限 2，各有并发上限 1；A 的 rate bucket 为 burst 3、每秒补充 0.001，B 为 burst 100、每秒补充 100。

真机观察到 A 与 B 两个同时运行的 Firecracker VM，分属不同任务 cgroup，jail UID 分别为 230000 和 230001。A 运行期间的第二个 A 请求返回 429，B 同时进入 VM 并成功；A/B 首次任务最终均 `succeeded` 且 guest 结果绑定 job ID。A 的第三个请求使用最后的 token 成功，第四个在无活动任务时返回 429；B 的后续请求仍成功。API UID 999，launcher UID 0；结束后任务目录和 cgroup 均为空。

[原始报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/tenant-quota-v28-rc13.json`） SHA-256 `476cb94da2d6d2928dba1d98500f8b8fab3118c164fb825ed9cce4e63c9d31ae`，与服务器原件一致；[测试脚本](../../scripts/e2e-tenant-quota.py) SHA-256 `74ee58674ccfac5df9a16f32c84d3de08283d566a5b361a2d7b8b0ad80f5f93c`。`v28` 临时 unit、TLS 私钥、两个 token 和配置已清理，生产 unit 未启用。

新增本地回归 `TestTenantRateBucketIsIndependentOfOtherTenant`，覆盖并发拒绝、剩余 token、速率耗尽、其他租户独立性和补充；定向 `go test` 已通过。此次只修改测试和 fixture 配置，未更改 rc13 服务运行载荷。

这是单节点双租户并发、速率与身份隔离的定向证据；多节点全局配额、长期公平性和 OSv 生产通路仍需分别验收。
