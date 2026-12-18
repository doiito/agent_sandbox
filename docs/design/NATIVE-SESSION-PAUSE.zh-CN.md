# 原生 VMM 会话暂停设计

日期：2026-11-18；[ADR-0131](../adr/0131-native-vmm-execution-pause.md)为当前机制决策。[ADR-0130 的设计](SESSION-PAUSE.zh-CN.md)保留为失败资格方案的历史，其所有权、TTL、配额与后台操作边界仍是本设计约束。

## 控制组件

管理地址固定在每 VM 的受保护 jailer 根目录下，不能由 HTTP/guest 参数指定。每次 Unix 连接检查 socket 文件身份和 peer PID/UID；调用者同时验证当前进程 start ticks、完整租约、直接 cgroup 成员和 owner。没有 TCP、环境代理、重定向或任意路径代理。

控制总期限两秒，用户取消更早时立即关闭连接。每次请求使用一个连接；固定长度的 PATCH 请求仅写一次，不使用可能自动重试的通用 HTTP transport。响应总字节及 JSON 读取保持上限，连接总是关闭。只接受固定的 GET `/` 和 PATCH `/vm`。

GET 的实例 ID 必须等于 jailer instance ID，不能把 warm checkout 的租户 session ID 误作预启动 VM ID。app_name、版本与实际状态都要符合被验证候选。目标已达到时重新核对 owner 后返回；否则先验证 owner，再写一次 Paused/Resumed，最后查询并确认 Paused/Running。没有确认不能发布 session 状态。

返回值保留是否可能已经发送 PATCH。写前身份错误不改变状态；写后失败或取消交给 owner 回收，不反向恢复用户执行。写后状态查询可以观察同一实例，不能重发 PATCH。控制不持有会阻止 Close/TTL 的生命周期锁。

## 接入次序

启动配置 `vm_execution_control` 默认 false，只对 Linux 模板生效；所有模板继续共享宿主的引擎选择与资源账本。开启时 NewManager 要求已验签清单中的 Firecracker/jailer 摘要同时匹配选定架构的官方 v1.16.2 对，失败发生在取得 run-root owner 锁之前。此开关仅启用受保护的管理 socket，产品 capability 仍需后续生命周期/接口验收。

控制 owner 从 Session 和 vmInstance 获得 workdir、分配的非 root UID、活进程代次与完整租约；每次请求前后重新检查注册租户与 active 所有权。cold 和 warm 均有独立 VM ID 与 session ID。cold 的 process-only 租约通过注册 Session 的实际 instance 指针和 `job-<vmID>-` 工作目录核对；warm 另核对完整 active claim 的租户、请求 ID、VM ID 与 pool key。组件 KVM 资格采用新的签名引擎绑定、原 guest 载荷和现有实际 Manager/Session/池，不把当前正式包登记为新引擎已通过。

1. 有界控制状态协议和真正的 Unix peer/取消测试；双架构编译、ARM QEMU 定向验证。
2. 受保护管理 socket 与官方双架构 VMM 候选资格；重新签署 engine 绑定清单。当前发布不变，产品能力不提前开启。
3. session 转换锁、guest 准入和后台资源边界；暂停运行命令保留原 host 期限。Info/list/续期/心跳支持已确认的 paused 状态，TTL 和销毁不依赖 guest 回复。
4. 固定原生路由 POST `/v2/sessions/{id}/pause`、`/resume`，跨租户 404；独立 launcher RPC，native gRPC、Python/Node 与 MCP 同步实现。E2B facade 保持持久暂停不支持。
5. 冷/暖实际 KVM、新连接、配额、超时、owner 丢失和后台资源验收；集中一次完整候选验证。需要发布时重新测量正式启动门禁。

当前进度：[ADR-0132 的生命周期设计](SESSION-EXECUTION-LIFECYCLE.zh-CN.md)已实现状态、准入/维护屏障、暂停回收和独立 owner RPC，并通过[本轮 cold/warm KVM 与双架构资格](../validation/2026-11-18-session-execution-lifecycle.md)。HTTP/gRPC、双 SDK/MCP 与完整候选验收仍待完成，产品能力关闭。版本字符串不替代签名清单中的实际可执行文件摘要，官方变更记录不替代本项目 KVM 测试。
