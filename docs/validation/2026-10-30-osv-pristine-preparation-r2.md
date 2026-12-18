# 2026-10-30：OSv pristine 准备协议 r2 验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0033](../adr/0033-osv-pristine-job-preparation.md)和[实施前自评审](../reviews/2026-10-30-osv-pristine-job-preparation.md)，OSv agent 新增显式 `--pristine-v1` 模式。OSP1 revision=1 允许有界 ping，随后用任务 ID、128 位 nonce 与 TTL 进行唯一 prepare；只有绑定一致的下一条 OSJ1 任务可以执行，结果确认后整机退出。旧启动模式继续一次 OSJ1 执行。签名特性 `pristine-v1` 与 wire revision 分别验证，不凭 vsock 可连接判断预热能力。

这是 OSv warm pool 的准备协议阶段，**共用 pool 后端尚未接入**；配置仍拒绝 OSv warm_pool，能力仍为 false。未开放 OSv 产品生产准入，也未改变 Linux rc34 离线包或其已绑定证据。

## 制品与来源

固定 OSv 上游提交仍为 `0e34e4dc2b278b7f64e4169abbf297b7de46fb6b`。运行资产存于项目 [assets/osv-native/linux-amd64](../../assets/osv-native/README.md)，构建使用已有断网容器，未新增第三方运行库。

| r2 制品 | SHA-256 |
|---|---|
| OSv kernel（未改变） | `78e4993ce81d93f06fa4f692e18a28f5a2840cd200f64a2f426287fed3db38d8` |
| rootfs | `819f9490629501bbb1a19da912613fc8335cc6f3b4665738366667404b4a5a6a` |
| osv-job-agent.so | `9b2ae33a25774f5da47afec1addf0ac09a68653547ee021ed6d9ac38dfad65e8` |
| task-probe.so（未改变） | `85a0fb6a7bb58a93fff35a572578e962e12ffc2d13df3bca34ae5ce18ff64b1b` |
| [测试签名 manifest]（历史附件已缺失，原路径：`../../dist/osv-native-template-pristine-r2-linux-amd64-test/artifacts/manifest.test.json`） | `ef27377c08502b6ee3e3b2111ae3a95001581657b4b381d9a8cff3ccfd49ad70` |

模板含签名 `environment/pristine-v1/stdin` 特性。独立验签器摘要 `8e5742d44dc77f269f3f07fb93ff1cda680cbe00cfcfbdc09c5583a7a4eeb0ee`，本地及指定服务器无路由命名空间验签通过。r2 只传输约 1.3 MB 变更数据，恢复后核对全部 12 个文件摘要，再独立验签；[r1→r2 比较]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/osv-pristine-r1-r2-comparison.json`）证明 kernel、任务模块、VMM、API/launcher 二进制与公钥不变，变化为 agent、rootfs 和签名元数据。传输工具只供验证使用。

## 实机发现与修复

r1 加入严格 argc 校验后，真实签名 Firecracker 将固定尾参 `pci=off root=/dev/vda ro` 追加到应用命令，OSv loader 将它们一并传给 agent，造成新模式和旧模式均在监听前拒绝。r1 全套诊断最终超时，失败日志未覆盖为成功结果；随后只运行父测试的 Manager 初始化和清理、跳过所有 VM 子测试，确认最终目录和资源为零。[失败原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/server-r1/results/pristine-kvm.log`）与[当时的恢复检查日志]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/server-r1/results/reconcile-after-timeout.log`）保留。后续 rc35 pool 故障复查发现，当时非 Production Manager 没有调用启动对账，因此该父测试只能证明资源已归零，不能证明它执行了 orphan 对账；原先对此证据的解释过宽，现已更正。

r2 只识别这组完整、顺序相同的固定尾参，再严格验证自身模式参数；不同 root 设备、未知版本和其他附加参数继续拒绝。加入 C sanitizer 正反例，并使用 failfast 执行修复后 KVM 批次。

## 指定服务器 KVM 结果

在 `validation-host` 上建立独立 root 夹具 `/var/lib/osv-offline-validation-20261030-osvpristine2`，使用真实 Firecracker/jailer、128 MiB guest 和独立 jail 身份。测试通过全局 flock 串行执行，无外部网络路由；诊断直接使用签名模板与共用 vmInstance/容量清理，不替代未来的 pool/API 领取验收。

[协议报告]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/protocol-report.json`） **17/17**、[原始输出]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/pristine-kvm.log`），覆盖：

- 同一个未使用 VM 连续 110 次 ping 后仍可 prepare，并执行绑定 ID/nonce 的环境变量与二进制 stdin 模块，结果通过既有 OSJ1 绑定校验。
- 无 prepare 执行、重复 prepare、准备后再 ping、错误 ID、错误 nonce，均无有效任务结果且 guest 自行 poweroff。
- prepare 后空闲 1 秒和运行中 10 秒模块受 1 秒租期终止；宿主父 context 未到期，Firecracker 为正常 guest poweroff，证明该退出由 guest watchdog 触发。
- 未启用 pristine 的旧模式仍执行一次正常 OSJ1，且不能证明 OSP1 readiness。
- 错误 magic、保留位、非规范 ID、全零 nonce、ping 带 TTL、超大帧、丢失 prepare ACK 均终止实例。

同一 r2 模板用最终源码诊断 harness 运行 [API→launcher→KVM 回归 33/33]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/cross-process.json`），涵盖 mTLS、非 root API、签名选择和能力、argv/env/stdin、畸形输入前置拒绝、超时/断连、清理和后续恢复。harness SHA-256 `8e734f9a878df93cf1ef5d9e71b6f4ae777d99e83ec431a8560d320320e4668d`。该 harness 是既有 OSv 生产前诊断，不证明产品 CLI 的生产启动路径已开放。

[协议与清理绑定]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/protocol-report.json`）独立确认两次测试的 job 目录、子 cgroup 和 jail 身份进程均为零，空的测试父 cgroup 已移除。跨进程夹具及其临时 TLS/租户凭据也已删除。安装模板、无秘密配置和报告保留供复查。

## CI 与范围

[r2 完整本地 CI]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/ci-osv-pristine-r2.log`）退出 0，包括 C ASan/UBSan、Go test/vet/race、Rust test/clippy、双语言契约与发布负例。C 状态机与 Go codec 共用[固定字节向量](../../tests/fixtures/osv-pristine-wire-v1.txt)，覆盖长度、保留位、revision、状态、绑定、寿命及一次执行；本地 Unix socket 测试验证控制响应与 EOF 阶段取消且不重试。Go 包也已交叉编译为 aarch64。此次 OSv guest/template 仍仅针对 x64，不声明 ARM64 OSv KVM 或新 Linux 离线包验收。

[精确源码与证据摘要]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/acceptance-metadata.json`）包含当前 C/Go/构建和测试文件、构建时 overlay、配置、模板及二进制绑定。CI 日志摘要 `b0dea3274cb8d220258a784576d5944c6b0bc3c42598cfc2e24494e5826b02e8`；协议报告摘要 `a1fc98e27dced2e33efcda5b19b828cceaa641e5249e5f8f31cc8a23c2a00f8f`；跨进程报告摘要 `43c25c810d791a3aa82216bde5d0ffad3bc1d2e0ad440e2d7c02ed7c24d03d4c`。

600 秒 boot 边界和 TTL+5 秒余量由 C 状态机边界测试覆盖，真实 KVM 本批验证 1 秒 idle/running watchdog，未单独等满 600 秒。OSv 模块与内核共享地址空间，guest watchdog 不能作为恶意模块的安全边界；宿主固定 owner deadline 和强杀/cgroup 回收始终为权威。

OSv 共用 pool 集成、完整 pool 故障集、每路径至少 1000 样本及原性能/长稳/安全/生产门禁继续待完成。[启动门禁]（历史附件已缺失，原路径：`../../results/2026-10-30-osv-pristine-r2/startup-gates-osv-pristine-r1.json`）保持 `target_met=false`，`--require-target` 退出 1，17 项协议与 33 项诊断不计作启动性能证据。
