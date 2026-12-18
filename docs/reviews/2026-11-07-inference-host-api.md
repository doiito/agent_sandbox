# 主机推理接口与账单命令实施后自评审

设计依据 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)，实施前检查见[原自评审](2026-11-07-remote-inference.md)。

API 的 owner 查找与 root 的 registry、模板及 VM/lease/task 检查独立执行。已验证 shell 同步锁被占用时公开处理器仍能经独立 root RPC 完成调用；重复 ID、跨租户、旧 profile、关闭网络及自报 URL/task 均被拒绝。模型成功后先持久计量再返回；会话结束后的历史读取继续独立工作。私有策略摘要不出现在公开发现中，root 发现策略不同会在消耗预算前拒绝。

静态程序的运维命令不直接打开 live ledger。导出排他发布并同步文件/目录，损坏、非规范、重复字段、错误计量、符号链接及公开权限归档被拒绝。内容有效但与 live bill 不同的归档不能触发回收。中断发布留下硬链接时，可重新耐久校验后以精确摘要回收，归档继续保存。实际非 root daemon 配合 root 命令的进程测试通过，停止 daemon 后离线校验仍可运行。

复查发现会话反复应用能力过滤时可能累积方法或留下失效的账单方法，已在本段实现中清理并补验；独立 RPC 读取限额考虑 U+2028/U+2029 JSON 编码的字节扩张。冻结后 sandbox race 738 项、入口 race 12 项与 ARM64 QEMU 推理 109 项通过；[验证范围及证据](../validation/2026-11-07-inference-host-api.md)明确区分了构造 VM 身份的组件测试和真实 VM 验收。

当前不关闭 API-04。下一段接 Python/Node SDK 与 MCP，并补实际 API mTLS 进程链路、RPC 响应身份/错误与取消的端到端用例；随后接 Linux/OSv guest SDK、签名 v7 与同候选部署。guest 外层授权仍需携带 root 策略摘要，覆盖旧 launcher 在出口重启后的策略一致性。现有 v7 仅为预留结构，当前签名验证器继续拒绝，能力默认关闭。
