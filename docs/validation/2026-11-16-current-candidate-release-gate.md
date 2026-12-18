# 当前候选发布门禁验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0123](../adr/0123-current-candidate-release-gate.md)及[实施前自评审](../reviews/2026-11-16-current-candidate-release-gate.md)，正式 builder 现在要求指定已验收 x64 启动归档、目标架构归档及外部公钥。四条正式启动路线必须绑定同一指定 SHA；归档验签后核对公共源码、编译器与版本身份，固定原构建 epoch，最终全部载荷的路径、大小、权限和 SHA256 必须与已验收目标归档一致。pack 本身在输出前再次比较清单，写出时复核字节，错误删除部分归档。

实际结果保存在[验证目录]（历史附件已缺失，原路径：`../../results/2026-11-16-current-candidate-release-gate/r1/`）。真实 rc92 x64 归档的 Ed25519 签名、91 项载荷和整包 SHA256 `e1a775359473dba19172556002098ed083a118af3e236f539a0a0a8dfa70fe9c` 通过；显式选择 rc92 时，当前 rc90 历史启动证据被拒绝。旧包缺少新增构建身份也被拒绝，未对旧候选补写身份。

真实 builder 端到端测试使用项目现有的静态 mimalloc、基础 Linux 镜像、VMM 和库，临时生成密钥和基础载荷包。x64 测试候选与正式流程重建的 61 项载荷逐项相同；外层提交身份不同，实际载荷未变。前置检查后同尺寸修改 SDK 被最终 pack 拒绝且部分输出删除。实际 ARM64 交叉构建的 61 项载荷通过签名验证，与 x64 的 1355 项公共源输入及 Go 1.24.2 身份一致。临时密钥、归档、stage 和 shim 全部自动删除，真实依赖留在项目。

该正向流程只在临时根使用明确标记的模拟 SLO 和干净 Git 检查，用于验证构建门禁连通性；真实打包、验签、重建及篡改检查没有替换。生产启动契约前后 SHA 一致。这不是实际 KVM、性能通过、新完整功能候选或正式发布证据，也未重跑 rc92 正式千次。

定向回归包括 14 项候选绑定测试、13 项启动门禁测试、既有 4 项安全选择测试，以及 Go 的确定性 SBOM/签名、整包 JSON 验签和实际 pack 参考绑定/并发改变测试。随后一次成功的 `./scripts/verify.sh ci` 覆盖全部既有脚本/文档/协议、SDK、Go/vet/race、进程集成、Rust/clippy 和静态 musl/mimalloc 检查。成功回执为[ci-r3/receipt.json]（历史附件已缺失，原路径：`../../results/2026-11-16-current-candidate-release-gate/r1/ci-r3/receipt.json`）：退出 0，1924 项冻结文件前后未变。原 ci 的 socket 权限失败及 ci-r2 的 Python 环境错误保留；ci-r3 使用项目既有固定 Python 依赖环境、禁止 Go/Cargo 网络下载，三次输入清单相同。

另将当前源码的 API、launcher、egress、MCP 各自重新编译为 amd64/arm64，八个程序均与 rc92 stage 的 SHA256 一致，见[运行程序字节核对]（历史附件已缺失，原路径：`../../results/2026-11-16-current-candidate-release-gate/r1/runtime-byte-identity.json`）。此次发布 CLI/元数据工具已改变，但已验收控制面运行程序的行为没有随之改变。

rc92 的 Linux warm 正式结果仍为 3.131/6.012/14.245 ms，p99 超过 13 ms；OSv warm 和两条 cold 路线的通过结论保留。原 40 项范围、普通安全、ARM 无 NIC QEMU 和其他功能/资源/长稳要求继续跟踪。新门禁实现通过，待受控性能优化和新完整候选验收后才能用于正式发布。
