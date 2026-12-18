# 2026-10-30：OSv 原生签名模块 stdin 真机验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0026](../adr/0026-osv-native-stdin.md) 与[实施前自评审](../reviews/2026-10-30-osv-native-stdin.md)，为一次性 OSv 签名模块任务增加最多 16 KiB 的二进制 `stdin`。`OSJ1` 请求 flag bit1 标识扩展；环境 flag bit0、旧帧、job ID/nonce、结果 ACK/EOF 不变。guest 用非阻塞 pipe feeder 交付输入与 EOF。仅签名 v2 manifest 的 `agent_features` 包含 `stdin` 时，能力报告声明、准入该字段；空输入 `""` 也须保留经过 API→launcher JSON 转发。

固定 OSv 上游提交 `0e34e4dc2b278b7f64e4169abbf297b7de46fb6b`，离线重建的运行资产保存在项目 [assets/osv-native/linux-amd64](../../assets/osv-native/README.md)：kernel SHA-256 `78e4993ce81d93f06fa4f692e18a28f5a2840cd200f64a2f426287fed3db38d8`，rootfs `cefd194996184a0a3e14360dbe671d8d7c6ded50334a61252b85b1ac9dbe891c`，agent 模块 `780efc344068069e2fefe62234602e9043ba03f6607306832f88df17fb416e68`，任务测试模块 `85a0fb6a7bb58a93fff35a572578e962e12ffc2d13df3bca34ae5ce18ff64b1b`。最终测试签名候选 `dist/osv-native-template-stdin-r3-linux-amd64-test` 的 manifest SHA-256 `8cad7ccd01dd047032c71883aadb78dcd9ced42b927f2555e0bad0c7fe76824b`、SBOM `9b3325c6b4e110fdd67c22ab9ae6829cc885c9cd504ae648db3f24fd1efbc927`；本地独立签名验证器通过。测试私钥不在项目或模板中。

指定 `validation-host` x64 服务器的压缩传输、二进制和最终候选主要文件与本地 SHA-256 一致。真实 Firecracker/jailer/KVM 验收如下：

| 路径 | 覆盖与结果 | 原始报告 SHA-256 |
|---|---|---|
| [跨进程 API→launcher→VM]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-native-stdin-r3/cross-process-result.json`） | 无路由网络命名空间、临时 mTLS、非 root API/root launcher、签名能力、空输入、NUL/非 UTF-8 二进制、16 KiB、模块不读取、环境+stdin 组合、非法 base64/超限在 VM 前拒绝，旧任务、取消/超时和零残留；**33/33** | `fa80b4f52b929646b0931572852269ff3a4c605a6e397e1ab5ec244fd27c698f` |
| [guest 直连帧]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-native-stdin-r3/job-agent-result.json`） | 旧帧/环境回归，空、二进制、上限、忽略输入、组合与缺长度/截断/超限/尾随字节拒绝；**37/37**，每项检查 jailer 非 root UID 与 seccomp | `7b88fcb6cb85a98235a7000a59d66399b4cd89e6c2fce2b7cfc53fd6a2a66760` |
| [公开 API 定向回归]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-native-stdin-r3/job-api-result.json`） | 15 个任务、能力报告、无效输入前置拒绝、崩溃/超时/断连与后续恢复；`ok=true` | `d7641ac4825a8869724449bc338fb543b3aeef694ee77ff43b776dc64e500dc4` |

三组最终报告均为 `ok=true` 且 `cleanup.fixture_absent=true`、`cleanup.cgroup_absent=true`。中途 r1 真机发现 `socketpair` 未导出，r2 发现 API→launcher 的 `omitempty` 丢失空 stdin；均已修复并在 r3 重跑。输入内容未进入 boot args、审计或报告。Python/Node SDK 的有界 base64 序列化、签名能力检查与空输入用例已纳入本地 CI。

此项仅覆盖 OSv **签名原生模块**的一次性 stdin；持续交互 stdin、cwd、多语言模板、正式签名、长期稳定性、安全评审和 OSv 生产准入仍未完成。域名 TLS 验收等待有效证书。
