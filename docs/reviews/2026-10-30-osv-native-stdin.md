# OSv 原生 stdin 实施前自评审

日期：2026-10-30；依据 [ADR-0026](../adr/0026-osv-native-stdin.md)。

| 风险 | 严重性 | 审查结论与控制 |
|---|---|---|
| 先向 pipe 写满再启动模块导致死锁 | 高 | 使用非阻塞 socketpair feeder；模块完成后显式停止并 join |
| 模块提前关闭 stdin 使 agent 收到 SIGPIPE | 高 | feeder 线程单独阻塞 SIGPIPE，非阻塞 `write` 返回 EPIPE；模块完成后恢复 fd 0 |
| 输入泄露到启动参数、审计或报告 | 高 | 输入仅在有界 vsock 帧和 guest 内存中；验证结果只写摘要与固定标记 |
| 旧 agent 将扩展字段误当任务数据 | 高 | 新 flag bit1；旧 guest 拒绝未知 flag，未声明签名特性的模板在 VM 前拒绝 |
| 环境与 stdin 同时启用时解析错位 | 中 | 固定解析顺序为 argv、环境、stdin；单独和组合帧均覆盖 |
| 模块不读取、读取部分或后台保留 fd | 中 | feeder 停止有界；每任务新 VM，完成后关机，host 超时强杀兜底 |

先实现协议与准入，再做 OSv guest、SDK 和真机验证；自评审后附实际发现与修复。

实施中发现：首版 guest 使用 `socketpair`，裁剪 OSv kernel 没有导出该符号，真机第 8 项在模块加载时失败；改为已导出的 pipe 和线程级 SIGPIPE 屏蔽后 guest 帧 37/37 通过。随后跨进程空 stdin 超时，定位为 `RunRequest` 的 `omitempty` 在 API→launcher JSON 跳转时丢弃空字节串；移除该标记并加入空输入往返回归后重测。

最终复核：r3 签名候选独立验签通过，指定服务器真实 KVM 跨进程 33/33、guest 帧 37/37、公开 API 15 个任务全部通过且 fixture/cgroup 清理完成；本地合并级 `./scripts/verify.sh ci` 退出 0。原始结果、摘要和未完成范围见[验收记录](../validation/2026-10-30-osv-native-stdin-r3.md)。
