# 会话执行暂停/恢复自评审

日期：2026-11-18；阶段：实现前；输入：[ADR-0130](../adr/0130-owned-session-execution-freeze.md)、[详细设计](../design/SESSION-PAUSE.zh-CN.md)、既有 session/launcher/lease/cgroup/port/watch 代码与固定 VMM 上游接口。

| 发现 | 严重性 | 设计处理 | 复核状态 |
| --- | --- | --- | --- |
| 当前 --no-api 与直接 PATCH /vm 不兼容，且固定版本存在裸恢复 vsock 风险 | 高 | 采用既有独占 cgroup freezer；KVM 新连接是独立必验项 | 设计解决，实际 KVM 待验 |
| 写入 freeze 后立即返回会把异步未完成误记成功 | 高 | 确认 freeze、events frozen/populated 及原 owner，祖先冻结不算解冻成功 | 组件测试待验 |
| 复用 PID、目录替换或后代组会冻结非目标任务 | 高 | 同一固定 FD、活代次/租约、direct domain、成员与 leaf 约束 | 组件及内核待验 |
| 锁跨内核等待可能阻塞 TTL/Close | 高 | 转换锁与短生命周期锁分离；回收不等转换锁 | 状态机接入待复核 |
| 暂停后 Info/Ping 的 running-only 校验会误杀会话 | 高 | root/API/分页/双 SDK 的 live 状态统一支持 paused | 接口接入待验 |
| port/watch 的后台 guest 查询可能在暂停时超时并销毁 VM | 高 | 暂停期间禁止维护查询，host 收尾不复活 guest，恢复/销毁核对资源 | 接入待验，不提前开放能力 |
| 暂停被误作释放配额或延长 TTL | 高 | 活动/物理账本与全部 host 期限保留；同一 ID/UID/出生时间 | 状态机与 KVM 待验 |
| 超时或响应丢失后盲目反向写入导致未知执行 | 高 | 底层报告已尝试写入，未知结果进入 owner 回收与配额保留 | 组件测试待验 |
| 冻结 guest 的优雅 shutdown 阻塞销毁 | 高 | 暂停时直接 host kill，确认死亡后释放 | 内核/KVM 待验 |
| 把执行冻结记为持久 snapshot/E2B pause | 中 | 原生能力独立；快照与固定兼容分母保留，不增计数 | 契约明确，实际能力仍 false |
| 对未发布增量反复完整 CI/千次性能影响效率 | 中 | 先组件/受影响测试，API 完成后集中一候选；正式性能仅发行时触发 | 执行中 |
| 验证日志或服务器配置再次进入 GitHub | 高 | 私有固定任务/结果，公开仅允许摘要，继续执行 ADR-0129 | 必须沿用 |

结论：允许按组件→内核→实际 KVM→产品接口顺序实现；本评审不证明功能或发布完成。任何高项在对应阶段没有实际证据时，不允许将 `pause_resume` 置为可用。
