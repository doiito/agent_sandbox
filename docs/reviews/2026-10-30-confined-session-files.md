# 会话文件操作实施前自评审

日期：2026-10-30；依据 [ADR-0021](../adr/0021-confined-session-files.md)。

1. **越界与链接：** 路径只指向 `/workspace`；guest 的 `openat2` 用目录 fd 原子限制解析，拒绝符号链接与跨挂载。宿主不拼接文件系统目标路径。
2. **资源上界：** HTTP、launcher、vsock 和 guest 帧上限覆盖 512 KiB 的 base64 包；读写都检查解码后的长度，响应限制与 SDK 限制一致。
3. **覆盖语义：** 写先生成临时普通文件并完成写入，再在同一父目录 rename；失败不得留下半写目标。临时文件名不可由调用者指定，出错清理。
4. **身份与审计：** 会话 ID 先经现有租户查找；每次文件操作消耗请求 token，launcher 执行前后写审计。结果检查 session/job/操作/路径绑定。
5. **失败隔离：** guest 返回结构化文件错误时保留 session；vsock/launcher 结果不可信时关闭 session，客户端不自动重试写入。未实现方法不得冒充 E2B 兼容。

## 实施后复核

[rc19 候选证据](../validation/2026-10-30-session-files-rc19.md)覆盖双架构验签、ARM64 无网卡 QEMU 13/13、x64 指定服务器从安装包导入的 Python/Node 双语言 KVM 文件往返。两种客户端都验证 512 KiB 上界、二进制数据、命令可见性、路径遍历、符号链接、缺失文件与跨租户拒绝；guest 单元测试验证同目录原子覆盖和出错清理。代码验证含 Go race、Rust Clippy、双 SDK 契约测试和 TypeScript 严格类型检查。

残余范围：跨挂载与设备文件的独立真机攻击用例尚未提供，虽然 guest 代码使用 `RESOLVE_NO_XDEV` 和普通文件检查；list/stat/delete、归档/产物导出与 E2B 适配层仍未实现。生产签名、有效域名证书、宿主 swap 基线和正式流量切换均不能由本轮测试签名夹具替代。FILE-02、API-02 与总发布门槛继续保持未完成。
