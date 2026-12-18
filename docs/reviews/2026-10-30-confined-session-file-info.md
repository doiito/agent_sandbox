# Linux 会话文件元数据实施前自评审

日期：2026-10-30；依据 [ADR-0027](../adr/0027-confined-session-file-info.md)。

| 风险 | 严重性 | 控制 |
|---|---|---|
| 目录项被替换为符号链接或指向工作区外 | 高 | 只在已打开目录 FD 下 `openat2`，`O_NOFOLLOW`，类型白名单；不解析链接目标 |
| guest 伪造路径或不一致的权限/类型 | 高 | host 对每项与请求路径、名称列表、模式位及权限字符串交叉校验；异常关闭会话 |
| 256 项元数据扩大响应、耗尽内存 | 中 | 保留 256/64 KiB 列表上限，再加 256 KiB 编码结果上限 |
| 列表时并发创建/删除导致结果不一致 | 中 | 目录 FD 固定；消失项跳过信息项，其他错误拒绝；E2B 返回实际查得的项 |
| 旧镜像缺少字段时 SDK 虚报兼容 | 高 | 字段缺失显式 `UnsupportedCapability`，固定矩阵只计真包双语言 KVM 结果 |
| Unix 时间或属主转换不可靠 | 中 | 原始 uid/gid 从 guest inode 读取，名称无法映射时用十进制 ID；时间值校验区间 |

先完成设计和自评审，再实现 guest、host 与 SDK，最后按回归策略验收。

## 实施后复核

guest 在已打开目录的 FD 下逐项使用 `openat2` 取得 inode 属性；普通文件和目录才进入 `entry_infos`。host 校验名称、路径、类型、mode、权限字符串、大小及时间，并把元数据响应限制为 256 KiB。评审时发现若把该限制误用于全部文件操作，会破坏既有 512 KiB 读取；已限定在 `list/stat`，并用 512 KiB 读回归验证。

本地 Rust 16 项、Go sandbox 测试、Python 19 项、Node 13 项及 `./scripts/verify.sh ci` 均通过。双架构真实 rootfs 已重建并保存到项目 `assets/offline/`；最终 ARM64 测试签名包在 `-nic none` QEMU 中通过 16 项安装与 guest 功能检查。x64 指定服务器的真实 KVM 证据另见本轮验收记录；未获得双语言结果前不提高 E2B 矩阵分子。
