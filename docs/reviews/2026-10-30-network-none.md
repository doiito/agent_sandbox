# `network=none` 真机验收实施前自评审

日期：2026-10-30；依据 ADR-0002 补充设计，需求 SEC-02。

| 可能误判 | 严重度 | 验收处理 |
|---|---|---|
| guest 探测命令缺失时把失败当成网络拒绝 | 高 | 已从 rc13 rootfs 提取 BusyBox 并确认 `ip`、`nc` applet 存在；真机脚本仍检查 applet 帮助输出 |
| 只看接口名无法证明元数据/宿主/邻居不可达 | 高 | 同一真实 VM 中核对接口、路由和三类 TCP 连接；每个连接限时 |
| API 400 之后可能留下短暂 VM 或 cgroup | 中 | 负向提交前后检查工作目录与 cgroup；结合 request validation 在 manager 之前执行的代码路径 |
| fixture 自身网络隔离使 guest 测试过于容易 | 低 | fixture `PrivateNetwork=yes` 是额外防线；guest 本身无 NIC 和路由仍为必需断言 |

本轮只验收当前 `network=none`，不以此替代未来代理模式的 DNS、重绑定、redirect、IPv6 等安全测试。

## 实施后复核

首轮脚本把多行 shell 作为 `args` 传入，被现有控制字符约束在准入阶段拒绝；改为单行后，第二轮发现空路由输出的标签被连到下一行。修正报告分隔后，同一已签名候选在独立 fixture 中通过完整断言。两项都是验收脚本问题，未放宽服务端输入限制，也未更改 release 运行载荷。最终报告含 guest 实际输出、拒绝状态及零残留，并与服务器原件摘要一致。
