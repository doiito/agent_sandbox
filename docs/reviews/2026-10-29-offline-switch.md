# 2026-10-29：离线切换实现前自评审

依据 [ADR-0013](../adr/0013-offline-activation-rollback.md) 先审查再实现。

| 发现 | 严重性 | 实施与验证约束 |
|---|---|---|
| 只验签 tar，却直接切换到被修改的已安装目录。 | 高 | 逐文件摘要、权限、类型及额外路径检查；篡改负例不得改变 `current`。 |
| 仅检查 systemd 状态无法排除运行中的 launcher 或孤儿任务。 | 高 | 对 `.launcher.lock` 取非阻塞独占锁，并查 run_root/cgroup `job-*`；锁和残留负例。 |
| 手工 `ln -sfn` 中断可能短暂丢失 `current`。 | 中 | 同目录临时 symlink + rename + fsync；前后版本和回滚演练。 |
| 切换命令意外启动无有效证书的服务。 | 高 | 命令仅切换路径；正式启动仍由发布门禁和运维流程决定。 |
| 测试签名候选被误切换进生产。 | 高 | `-dirty-test` 默认拒绝；隔离演练须显式声明允许。 |

复核：`go test ./internal/offlinebundle ./cmd/osv-offline-release` 通过，完整 `bash scripts/verify.sh ci` 通过。受限 umask 安装、签名目录完整性、活动锁/任务、外部 `current` 链接和测试候选默认拒绝均有负向单元测试。指定服务器无路由隔离目录的切换与回滚 8/8 通过，原始结果见[切换验收](../validation/2026-10-29-offline-switch.md)。正式生产服务未启动，证书、宿主 doctor 与正式签名门禁未据此关闭。

后续收紧：额外空目录也必须拒绝，且显式放行测试候选只允许 `osv-offline-validation-*` 隔离根。新增负向单元测试后完整 CI 再次通过；rc9 包内工具在指定服务器的无路由定向回归 **10/10**，见[rc9 记录](../validation/2026-10-29-offline-release-r9.md)。正式发布门禁仍未关闭。
