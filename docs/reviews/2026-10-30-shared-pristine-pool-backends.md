# 共用 pristine pool 后端实施前自评审

日期：2026-10-30；依据 [ADR-0034](../adr/0034-shared-pristine-pool-backends.md)。

| 风险 | 严重性 | 控制与验证 |
|---|---|---|
| OSv 复制资源账本导致超额、身份复用或漏回收 | 高 | 只替换 guest adapter，共用 owner/调度/预留/Shutdown；两后端实际 VM 证据 |
| 旧 OSv guest 被启池配置误接受 | 高 | signed pristine-v1 + OSP1 revision/state 双检查，旧签名模板在 NewManager 拒绝 |
| 池键不含后端或协议修订 | 高 | 显式 backend/protocol 字段，配置冻结和不同后端/模板/规格键测试 |
| Linux nonce 或 session 绑定退化 | 高 | Linux 保持完整 256 位编码；OSv 明确使用 128 位前缀，接口转换测试；不将 session 交给 OSv |
| OSv stdout/env/stdin 或错误结果被 Linux 解码吞掉 | 高 | adapter 返回经原绑定解码的独立结果，保留各自 prefix/protocol；正反例和跨进程回归 |
| warm/cold 退出码不一致或加载错误被报 exit 0 | 高 | 相同已认证 guest 结果定义；固定退出 7 与 runner 失败测试，VMM poweroff 码不决定成功 |
| VM 死亡后控制交换等满 TTL，或 normal poweroff 丢结果 | 高 | 请求 context + 退出后的有界 drain；取消/正常一次任务/崩溃定向与 KVM |
| OSv pool 的诊断配置绕过生产门禁 | 高 | 保持 Config.Production 对 OSv 拒绝；能力 stage 与实际后端结果协议独立断言 |
| harness ready 早于初始池完成 | 高 | 显式 StartWarmPool 后写 launcher.ready，再 ServeLauncher；失败时 Shutdown 与错误返回 |

实施和真机验收完成前不把 OSv pool 标为通过；整体生产性能/安全门禁继续保持未通过。

rc35 真机故障发现：非 Production 的 OSv 诊断 Manager 跳过了 run_root 锁和启动对账，SIGKILL 后新池复用旧身份，触发身份唯一性断言。保留失败报告、两个 orphan 的 lease/cgroup 证据，按专用 cgroup 回收并确认归零。修复将签名 jailed 诊断和所有 warm pool 纳入同一独占/对账流程，并要求可信 root-owned run_root；新增非 Production 独占、恢复、不触及无关数据及对账失败释放锁测试。最终实机复验另行绑定新候选，rc35 失败不能计作 OSv pool 通过。

rc36 首次真机启动暴露可信路径检查误用：配置文件检查要求末级为普通文件，将合法 run_root 目录拒绝。修正为共用祖先信任检查、显式区分末级目录/文件；补充可信目录通过、普通文件/符号链接/可写目录与祖先/非规范路径拒绝测试。它属于运行时初始化缺陷，重新构建候选并复验，不归因于夹具。
