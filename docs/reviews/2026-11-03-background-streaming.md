# 后台命令与流式输出实施前自评审

对应 [ADR-0051](../adr/0051-background-commands-and-streaming-output.md)。

| 问题 | 设计与验证 |
|---|---|
| 异步 goroutine 脱离 VM 归属 | launcher Session 持有句柄，生命周期绑 session/instance；不新建宿主执行器。 |
| HTTP 观察断连误杀或遗留 | 后台观察与控制分开；显式取消需 guest 回收确认；控制链路断连继续销毁 VM。 |
| 输出洪泛/慢读导致无限内存或超时失效 | 字节/事件/历史/分页限额，guest 非阻塞排管道，控制写入截止；SSE 写入截止。 |
| 取消后进程仍写旧 workspace | guest 沿用 PID 1 的全工作负载回收，收到终态后释放执行锁；确认失败销毁 VM。 |
| 重连重新执行或漏终态 | ID/序号/nonce 绑定，游标重放同一有界记录，单一终态；重复 kill 返回 false。 |
| 命令句柄越权 | 入口查原 session 与租户，launcher 连接绑定原 owner；无裸 PID 控制。 |
| 池 pristine 路径漏实现 | legacy/pristine session 都覆盖，one-shot 拒绝新流式动作，旧 job 协议保持。 |
| 兼容性数字高于实现 | 只按同候选双 SDK 真机成功/失败行为计分，未实现 stdin/env/cwd 显式不宣称支持。 |

实施后复核：观察请求取消曾沿用旧 exchange 的断连杀 VM 逻辑，已改为只读观察独立短 RPC，并用请求在 RPC 中途取消后仍可查询 session 的 race 用例复验。请求读取器可能预读 cancel，现将缓冲交给执行器，实际缓冲取消用例通过。首轮 QEMU 因测试 shell 执行位失败，修正夹具后同包 31 组通过，原失败保留。真机两语言验证输出先于退出、观察断连/续读、取消与后代回收、会话复用、洪泛、超时、历史淘汰和权限；补充实际 pristine warm 新路径 5/5。见 [rc53 证据](../validation/2026-11-03-background-streaming-rc53.md)。本批不声明 E2B commands、交互 stdin/env/cwd、OSv 原生流式输出或完整性能已完成。
