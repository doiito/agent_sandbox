# 2026-10-30：OSv 原生模块环境变量真机验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0025](../adr/0025-osv-native-environment.md) 和[实施前自评审](../reviews/2026-10-30-osv-native-environment.md)，一次性 OSv 签名模块任务新增有界 `environment` 请求。OSJ1 请求 flag bit0 标识扩展，旧帧保持原字节布局；guest 在模块运行前验证并设置变量。仅 v2 签名 manifest 明示 `agent_features=["environment"]` 时，API 才在能力报告声明、并在 VM 启动前准入该字段。最多 32 项、名称和值共 8192 字节，单个名称/值分别最多 64/1024 字节，拒绝 NUL、非法名称及 `LD_`、`OSV_` 前缀。

固定 OSv 上游提交 `0e34e4dc2b278b7f64e4169abbf297b7de46fb6b`，离线构建新 agent 与只读 raw 镜像成功。真正运行的文件保存在项目 [assets/osv-native/linux-amd64](../../assets/osv-native/README.md)：kernel SHA-256 `78e4993ce81d93f06fa4f692e18a28f5a2840cd200f64a2f426287fed3db38d8`，rootfs `9599b7ba183f8282875d79e3268b289787930effe42045edc09198995effbe1b`，agent 模块 `e91d1a7b08104c578b6fe58482ea4d909273307da5a3f6e46d07194a826f6ce0`，测试模块 `cd74527d7c1c12976f1db3d47fa6f24f62dec570b81338acc67ba7574a35df2f`。新测试签名 manifest SHA-256 `c77cd7d13801a2edcbf6be2825f1fe8b410f5a377b1f1be3f06c277d8742828c`，独立验证器通过；测试私钥只在本地临时目录，未进入项目或模板。

在指定 `validation-host` x64 服务器，上传压缩模板、验收程序与脚本后分别核对 SHA-256；解压出的 kernel、rootfs、manifest 与本地一致。真实 Firecracker/jailer/KVM 验收：

| 路径 | 结果与覆盖 | 原始报告 SHA-256 |
|---|---|---|
| [签名模板跨进程 API→launcher→VM]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-native-environment-r1/cross-process-result.json`） | 无路由网络命名空间、临时 mTLS、非 root API/root launcher、签名能力声明、正确值与空值、下一台 VM 不继承、非法名称/保留项/超数量在 VM 前拒绝，以及既有模板选择、取消、超时、审计、零残留；24/24 | `d75bef3856862173615917fa40f461113aea46ab6d34b858064328057005eb7a` |
| [guest 直连帧]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-native-environment-r1/job-agent-result.json`） | 旧帧正常任务与 64 参数边界、新环境帧、未知 flag、空/超量/重复/乱序/非法名称及值、尾随字节均按预期处理；28/28，每项检查非 root jailer UID 与 seccomp | `39304f92e63574fcbd187eda6b55ba61358e19c5a6dc4134567cb71780fccfe3` |
| [公开 API 定向回归]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-native-environment-r1/job-api-result.json`） | 10 个任务及 6 类环境拒绝、超时、客户端断连、后续恢复；全部通过 | `9b6faab80fd47875058ae0e3555f472f9bdc85d68c19532e66ffd3d258a3f778` |

三组报告均为 `ok=true`，`cleanup.fixture_absent=true`、`cleanup.cgroup_absent=true`。环境值未进入 Firecracker boot args、验收报告或错误文本。真实运行资产在项目 `assets/`，测试压缩传输和临时签名密钥可位于临时目录。此项只证明 OSv 原生**签名模块**的环境变量；工作目录、stdin、多语言模板、OSv 生产准入、正式签名、域名有效证书和长稳安全评审仍未完成。生产配置继续拒绝 `firecracker-osv`。
