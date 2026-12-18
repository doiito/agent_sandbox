# ADR-0025 实施前自评审

日期：2026-10-30；依据 [ADR-0025](../adr/0025-osv-native-environment.md)。

| 风险 | 严重性 | 设计约束与验证 |
|---|---|---|
| 新请求被旧 guest 误解析、身份错绑或尾随字节忽略 | 高 | 仅启用 OSJ1 请求 flag bit0；旧 guest 继续拒绝，host/guest 双向保持 job ID、nonce 和 ACK/EOF；畸形 flag/长度/尾随回归 |
| 环境值经 boot args、审计、日志或错误泄露 | 高 | 值仅在已绑定的 vsock 请求里；审计不记请求内容，错误只报类别；检查 Firecracker 配置与报告无值 |
| 环境覆盖加载器或 agent 内部设置 | 高 | 两端拒绝 `LD_`、`OSV_`；一任务一 VM，设置失败不调用模块；真机检查模块收到值且后续 VM 不继承 |
| 数量或长度导致 guest 分配过量、解析溢出 | 中 | 32 项、64/1024 字节、8192 总字节及既有 64 KiB 帧界；偏移使用长度检查，parser 负向测试 |
| 能力声明越过实际实现范围 | 中 | 仅 OSv 原生 backend 声明环境能力和界限，其他 backend 准入拒绝；生产 gate 不因本项开放 |
| 新 API 配旧 agent 导致错误承诺 | 高 | v2 签名 manifest 必须声明 `agent_features=environment`，API 准入和能力报告均依此门禁；旧 manifest 与无签名配置拒绝 |

顺序：设计和本评审 → host/guest 实现 → 定向单测 → L1 CI → OSv 镜像重建 → 指定服务器隔离真实 KVM → 矩阵和证据更新。

实施后复核：host 准入、签名 feature 和规范帧单测通过；项目内 kernel/rootfs/agent 重建并通过独立签名验证；指定服务器签名模板跨进程 24/24、guest 帧 28/28、公开 API 定向回归通过，三组 fixture/cgroup 均清理。旧 manifest 或无签名配置不声明且不接受环境输入；新 feature 与镜像、agent、SBOM 同签名绑定。原始摘要和未完成门槛见[本轮验收](../validation/2026-10-30-osv-native-environment-r1.md)。
