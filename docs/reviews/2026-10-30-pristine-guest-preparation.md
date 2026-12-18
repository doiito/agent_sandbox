# pristine guest 准备协议实施前自评审

日期：2026-10-30；依据 [ADR-0030](../adr/0030-pristine-guest-preparation.md)。

| 风险 | 严重性 | 控制和验证 |
|---|---|---|
| 预启动 VM 被旧协议提前执行 | 高 | boot 模式强制 v3，pristine 只允许健康与一次准备；v1/v2 和提前 run/file 的真实 guest 负例 |
| 输入写到工作区外或符号链接目标 | 高 | 双端限制路径/冲突/总量，空根检查，目录 FD/openat2 NO_SYMLINKS/NO_XDEV/BENEATH |
| 准备失败或 ACK 丢失后仍复用 | 高 | 准备开始先置 poisoned，成功后才 commit；任何失败终止，host 不重试 |
| 只改权限但输入仍可写/执行 | 高 | tmpfs remount readonly+nodev/nosuid/noexec，statvfs 检查；真实 KVM 的写入和执行拒绝 |
| 不同租户 nonce/ID 或重复准备被接受 | 高 | 状态持有首次绑定；每次请求与响应校验；错误绑定销毁，不回池 |
| 预热耗掉租期或延长 guest 硬寿命 | 高 | 单调时钟剩余寿命，准备成功时开始租期，保留 5 秒清理余量，超限拒绝 |

本地测试可以注入冻结操作来验证失败状态，但不能据此声称真实挂载/隔离通过；真实 guest 证据必须另存。

## 实施后复核

双端路径检查改用祖先集合，防止 `a`、`a-`、`a/b` 绕过相邻比较；guest 读取 boot policy 前挂载 proc，失败不默认为 legacy；host 将空文件数据规范编码为 base64 空字符串；accept 等待使用 prepared 租期，防止 idle VM 等到 600 秒硬上限才退出。冻结后检查全部 readonly/nodev/nosuid/noexec 标志。准备 ACK 丢失时 host 必须销毁且不得重试，此归属责任仍需在 pool 领取实现中接入。

rc29 本地 CI、ARM64 无网卡 QEMU 21 项、指定 x64 KVM 7 组协议用例与安装后双语言/API 基线通过，原始证据见 [rc29 验收](../validation/2026-10-30-pristine-preparation-rc29.md)。pool 调度、领取和性能仍未验收，不能以协议测试替代。
