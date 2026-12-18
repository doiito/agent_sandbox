# 2026-10-30：公开 Linux session API 与 rc16 双架构离线候选

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0019](../adr/0019-host-owned-sessions.md) 和[自评审](../reviews/2026-10-30-host-sessions.md)，`POST /v2/sessions`、`GET /v2/sessions/{id}`、`POST /v2/sessions/{id}/commands` 和 `DELETE /v2/sessions/{id}` 已接入长期 Unix 控制连接。API 持有租户并发槽；launcher 持有同一台 Firecracker VM、独立 jail 身份、全局容量和 lease。命令必须通过原连接绑定租户及 session ID，断连、取消、删除、租期届满和 VM 退出会触发回收。命令沿用 tenant entrypoint 白名单和速率限制；每次结果来自绑定 job ID 的 vsock `fc-agent/v2`，串口不能宣告成功。旧 `/v1/jobs` 和 `/v2/jobs` 保持独立的一次性 VM 路径。

本地 `bash scripts/verify.sh ci` 通过，覆盖 Go test/vet/race、Rust 11 项 guest 测试、Clippy、Python/Node 客户端、发布检查和文档结构。会话定向 race 测试还覆盖租户配额持有/释放、跨租户 404、请求取消、租期计时和输入策略。rc16 双架构测试签名包均独立验签，每包 28 个清单文件；摘要如下：

| 候选 | SHA-256 |
|---|---|
| x86_64 rc16 | `9155797fba5e4708bef7db283e00adbdc80a74f4720a2b0de39329d034bb755e` |
| aarch64 rc16 | `1f610d630ba898ed705fd9892569668515cae0eb1eec988b21de8587a3b79e25` |

ARM64 使用真实 rc16 包，在 QEMU `-nic none` 下完成验签、安装、包内 Python/Node SDK 摘要、包内 `mkfs.ext4` 格式化及 guest 协议/边界测试，共十一项通过。[原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc16.log`） SHA-256 `e666da700a4690426f2fb5203fdd7953111205fa93ec92a81892de1834f5bafc`。按用户确认，本轮免 ARM64 KVM 部署验收。

作为 rc16 前置真机回归，指定 x64 服务器 `validation-host` 在无路由命名空间验签并安装 rc15 到独立 fixture；API 和 launcher 使用 `PrivateNetwork=yes`，经 mTLS、bearer、非 root API、root launcher、jailer、KVM 和 vsock 完成[公开 session API 25 项检查]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/session-api-v30-rc15.json`）：同一 VM 写入并读取 `/workspace`、跨租户查询/执行/删除均为 404、租户配额 429、入口策略、guest 错误状态、租期、客户端断连和零残留。[一次性任务 API 28/28]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/api-e2e-v30-rc15.json`）及[宿主 14 台 VM 检查]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-v30-rc15.json`）通过，UID/GID 属已配置独立身份池，seccomp/capability/cgroup 限额符合断言，最终进程、工作目录与 cgroup 零残留。rc15 的测试单元、TLS 私钥和 token 已清理，生产单元保持 inactive。

rc16 只在 rc15 的已验收会话功能上收紧 1–300 秒租期下界、为每次 launcher 操作生成独立审计 request ID、更新生产文档与测试回收断言；Linux guest rootfs 和宿主运行库闭包仍取自项目 [`assets/offline/`](../../assets/offline/README.md)。rc16 原包 SHA-256 在指定服务器与本地相同，无路由命名空间独立验签和隔离安装通过。全新 `v31` fixture 的[公开 session API 25/25]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/session-api-v31-rc16.json`）、[一次性任务 API 28/28]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/api-e2e-v31-rc16.json`）以及[宿主 14 台 VM 与零残留检查]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-v31-rc16.json`）均通过；三份报告 SHA-256 分别为 `87d533e86787b7852800642c3a87423ecf81e9b0971e5f9e7e0660fef44f54c3`、`649c4a94888173779856dee96eadde825fbac98205c57bd49bee4a5f6c402d98`、`02143859d5e4f48d7a7c659839a0b06359d6297406990bfd86698c7f3eb867df`。临时 unit、证书和 token 已清理，生产 unit 均为 inactive。

收尾评审还发现异常断连时 API 租户槽可能早于 launcher 清理完成而释放，故 rc16 保留为测试证据，后续候选将加入清理确认与失联隔离窗口。

这些包使用临时测试签名和 `-dirty-test` 修订，只能用于隔离验收。正式发布还需要受控私钥重签、有效域名证书及生产宿主基线；该服务器 swap 仍使 production doctor 不 ready。E2B 2.51.0 固定矩阵仍为 0/34，Python/Node 原生客户端尚未提供 session 方法，不能把公开 session API 等同于 E2B 兼容。
