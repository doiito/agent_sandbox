# ADR-0133：原生会话暂停接口与能力门禁

- 状态：接受；接口本地、ARM QEMU及cold/warm产品KVM资格通过，完整发布门禁继续
- 日期：2026-11-18
- 范围：LIFE-03，承接 [ADR-0132](0132-session-execution-state-lifecycle.md)

## 决策

原生 HTTP 增加 POST `/v2/sessions/{id}/pause` 与 `/resume`，没有请求体或查询选项，返回 SessionInfo。跨租户或未知会话返回 404；未启用能力返回 501；并发转换返回 409 `session_transition`；暂停时新 guest 操作返回 409 `session_paused`。只操作已有 owner，不重新进入模板的新 VM 准入，因此模板签名过期不阻断既有会话的管理。

动作调用已经资格验证的独立 launcher execution/v1 RPC 和 Session 状态机。API 不跨 RPC 持有元数据锁；状态和期限按 lease_revision 更新。动作成功回复表示该版本曾被确认，并发的后续动作可能产生更新版本。传输丢失不自动重试、反向恢复或销毁仍可查询的已确认 owner；真正 PATCH 后未知由原 owner 状态机回收。调用方用 Info 查询确认。

同一 HTTP 路由进入既有原生 protobuf gRPC 桥，新增 PauseSession / ResumeSession，只追加方法与消息，不改已有字段编号或 ABI 基线。Python Session.pause/resume、Node Session.pause/resume 与 MCP sandbox.session.pause/resume 使用同一动作；返回类型接受 running/paused，暴露可选元数据版本。SDK 不缓存执行状态作为拒绝请求的依据，也不自动重试。MCP 先获取已有 session 的绑定能力，控制使用独立的有界调度通道；丢失 MCP 回复不恢复 VM。

能力仅在 Linux、验签后的指定架构官方 Firecracker/jailer v1.16.2 对、有效签名模板身份、backend socket 开关和 `vm_execution_control=true` 同时成立时公布。该开关默认 false。此决策把原先只启用管理 socket 的候选开关扩展为原生执行能力；现有已发布二进制及配置不受影响。新候选必须通过统一 HTTP/gRPC/SDK/MCP 与实际冷/暖 KVM 资格后才能发布。

`pause_resume` 描述保留资源的 live VM 执行暂停。持久 snapshot/E2B pause/connect 继续独立标记为不支持；不扩大 E2B 兼容分母。

## 验证与自查

实现前检查已确认：Session 生命周期和 launcher RPC 已在 cold/warm KVM 通过；API Session 缓存已按同一 revision 更新状态/期限；双 SDK 仍只接受 running，需同步修正。gRPC 生成器和路由检查固定 48 条，新增两条必须一起更新到 50，保留原 48 条及独立 ABI 基线。MCP 的全局模板发现可能在签名到期后拒绝调用，已有 owner 动作必须走绑定能力分支。暂停/恢复不是资源创建，不设置会销毁或恢复 VM 的回复回滚。

资格覆盖严格请求、能力关闭、跨租户、取消与未知结果无自动重试、并发版本、真实 gRPC 传输、双 SDK wire 行为、MCP 调度和绑定能力。集中执行本轮定向/契约/SDK检查与新 KVM，再进行完整发布候选 CI 和正式性能门禁，不把上一轮组件结果替代产品验收。
