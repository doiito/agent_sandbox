# 2026-10-31：rc37 共用 warm pool 与双架构离线验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

依据 [ADR-0034](../adr/0034-shared-pristine-pool-backends.md)、[池管理设计](../design/WARM-POOL.zh-CN.md)和[自评审](../reviews/2026-10-30-shared-pristine-pool-backends.md)，Linux 与 OSv 使用同一调度器、资源账本、实例 owner、lease 和回收路径，只在 guest probe/prepare/run 协议处适配。Linux 支持 job/session 和只读输入；OSv 使用签名 pristine-v1 模板及 OSP1/OSJ1，仅支持单次模块 job，公开结果仍为 osv-agent/v1。OSv 产品生产准入保持关闭。

## 候选与证据绑定

| 制品 | SHA-256 | 范围 |
|---|---|---|
| [x86_64 离线包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.31-rc37-linux-amd64.test-signed.tar.gz`） | `35b2d60c030b5438a7ae3e13d999952abf8cf88da7e16b7d1f0577756a57ef10` | 指定服务器独立验签、无路由隔离安装及真实 KVM |
| [aarch64 离线包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.31-rc37-linux-arm64.test-signed.tar.gz`） | `628844ac0fd41729a41935fb697904ce426aacc968ecf1242c31624722d921a3` | 无网卡 QEMU 实际安装与 25 项功能；ARM64 KVM 按用户范围免验 |
| OSv 签名 manifest | `065257f043c81fed5883efb7630ca54663bdd05508e514138d63843414a2570d` | 同版 host 二进制、固定 pristine r2 kernel/rootfs/模块 |
| OSv 诊断 harness | `0530e9d8fe3e07ef1d5587fb9fffd5aad911e3a913f24a47c7087e14c887d858` | API→launcher→实际 KVM，不能代替产品生产入口 |

[源码绑定]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc37-source-binding.json`）保存构建运行时代码、工具链及测试源码摘要，并以 SHA-256 绑定[源码快照]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc37-source-snapshot.tar.gz`）。工作区未提交，候选明确为 dirty-test，不能只用 HEAD 证明源码一致。后续扩展的 Linux E2E 脚本另以服务器[验收绑定]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc37-warm-server/results/acceptance-metadata.json`）记录精确摘要。

[汇总绑定]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/acceptance-metadata-rc37.json`）核对两架构包、每项报告、构建源码、CI、QEMU 和服务端证据归档的摘要，并明确生产/性能均未通过。最终文档与 E2E 门禁补充没有修改已构建运行时代码。

传输可复用旧候选相同文件，但差量恢复同时检查旧/新完整包摘要，再执行独立发布验签；OSv 全部 12 个文件另行核对，并执行独立模板验签。[服务器组装记录]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc37-server-assembly.log`）确认完整候选。两架构与 rc34 的逐文件比较见 [x64]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc34-rc37-amd64-comparison.json`）、[ARM64]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc34-rc37-arm64-comparison.json`）：host、运行手册及签名元数据更新；kernel、guest rootfs、VMM、客户端与库闭包不变。真实运行资产保存在项目 `assets/`，构建/验收辅助文件位于 `build/validation/`，运行无需 `/tmp` 中的库。

## 管理行为与实机发现

后台仅占物理实例、内存、vCPU/pids 和唯一 jail 身份；租户领取才占 active。前台 demand 优先于补池，可在预算内回收不匹配 idle 后冷启动；refill 并发、速率、每 profile 目标和失败退避均有界。ready 实例必须从未接收租户输入，领取原子移出并重新核验签名/协议/lease/PID start ticks/cgroup/剩余寿命，再一次性准备和提交归属。每次生成私有随机绑定，已领取 VM 永不回池；cleanup 确认后才释放物理预算与身份。

rc35 OSv 故障测试发现非 Production 模式跳过 run_root 锁与启动对账，SIGKILL 后新池复用旧身份。修复将生产、所有 warm pool、签名 jailed 的 OSv 诊断均纳入同一独占与对账流程；必须先确认可信运行目录、持锁并回收旧实例，随后才可分配身份。rc36 又发现误用配置文件检查器，将合法运行目录当作普通文件拒绝；修复后明确区分文件与目录，并测试符号链接、可写祖先、错误类型和非规范路径的拒绝。

[rc35 失败与两个 orphan 的 lease/cgroup/精确清理证据]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc35-osv-failure-results.tar.gz`）、[rc36 启动拒绝与零残留报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc36-osv-failure-results.tar.gz`）均保留；失败候选不计为通过。rc37 分别验证第二 owner 拒绝、原实例存活、SIGKILL 后旧 ID 消失、doctor 非零对账数量及新任务成功。

另外，job 的控制交换在 VM 退出后只允许有界结果 drain，防止正常 poweroff 丢失结果或等待整个 TTL。warm/cold 按绑定 guest 结果保留退出 7 等真实失败码；无实际退出码的加载失败使用合成非零码。

## 指定服务器真实 KVM

在 `validation-host` 上串行执行，跨测试使用同一 flock；Linux 使用独立 PrivateNetwork systemd 夹具，OSv 使用无路由命名空间，测试 CA/mTLS 和双租户凭据。两后端均配置 active=2、物理实例=3、三个唯一 UID/GID，128/256 MiB 两个 profile 各 min_ready=1。OSv harness 在最小池 ready 后才记录 launcher.ready 和提供服务。

- [Linux warm pool]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/warm-pool-rc37.json`） **26/26**：预启动 VM ID 实际领取、110 次健康 ping 不耗尽租户预算、只读输入/workspace 隔离、跨租户拒绝、配额、一次 job/退出 7、TTL、不匹配冷启动、死亡实例、领取断连、API crash、launcher SIGTERM/SIGKILL、独占 owner 和实际对账。验收通过后停止 units，删除测试 TLS/凭据；[清理绑定]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc37-warm-server/results/acceptance-metadata.json`）确认目录/cgroup/jail 身份进程为零。
- [OSv warm pool]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/osv-warm-pool-rc37.json`） **23/23**：初始就绪顺序、真实预启动领取、env/二进制 stdin/结果绑定、用后销毁、双租户隔离、退出 7、冷 miss、能力拒绝、并发/唯一身份/配额、取消/TTL、死亡实例、API crash、launcher 停止/崩溃及对账。最终目录/cgroup/VM 为零，测试 TLS/凭据删除；[审计和配置归档]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc37-osv-pool-results.tar.gz`）保留。
- [同模板 OSv 冷路径]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/osv-cross-process-rc37.json`） **33/33**，原有 argv/env/stdin、绑定、权限、取消与超时回归通过；fixture/cgroup 已清理。它仍是生产前诊断，不能计为 OSv 产品生产准入。

Linux 同包独立 cold 夹具的 [Python SDK]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-rc37.json`）、[Node SDK]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/node-sdk-rc37.json`）通过包内客户端回归；[job API]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/api-e2e-rc37.json`） **28/28**、[session API]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/session-api-rc37.json`） **26/26**。[宿主检查]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-rc37.json`）观察 14 个真实受限 VM；[双 VM 正常停止]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/vm-owner-shutdown-rc37.json`）与[launcher 崩溃]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/launcher-crash-rc37.json`）通过。[cold 清理绑定]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc37-base-server/results/acceptance-metadata.json`）确认停止 units、删除 TLS/凭据，目录/cgroup/jail 身份进程为零。

固定 E2B 显式双语言适配层仍为 [10/34]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/e2b-matrix-rc37.json`），索引绑定 rc37 真实包内 SDK 结果，rc34 旧索引与报告另行保留。未增加兼容计分，距离原有 28 项门槛仍未达标。

## CI、ARM64 与未通过的门禁

[完整本地 CI]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/ci-rc37.log`）退出 0，包含 Go test/vet/race、Rust test/clippy、双语言契约、静态构建、签名安全负例及 C 协议 sanitizer。首次在沙箱内运行时 LeakSanitizer 因 ptrace 限制退出，随后在沙箱外重跑原检查通过，未关闭 sanitizer。[ARM64 无网卡 QEMU]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc37.log`） **25/25**，验证实际包签名/安装/库闭包 mkfs、ext4/pristine、原生 host 账本/owner/池/断连 helper 与 agent 边界。host helper 不等于嵌套 Firecracker 或 ARM64 KVM 性能。

独占 owner 与崩溃对账已明确加入[启动门禁契约](../contracts/warm-start-gates.json)。[强制门禁结果]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/startup-gates-rc37.json`）仍为 `target_met=false`，`--require-target` 退出 1；Linux/OSv warm/cold 各缺至少 1000 个合格真实 KVM 样本与完整安全故障证据。正式非测试打包必须通过该门禁。功能报告中的单个微秒计时仅说明实际路径，不能宣称 1–2 ms 或通过分位数目标。

独立大样本、快照、长期压力、OSv 产品生产准入和原有发布安全门禁仍未完成；宿主 swap 仍使生产 doctor 未就绪。测试 CA 不替代用户过期域名证书；按用户要求先处理证书以外的开发和验收。临时测试签名包不能作为正式生产发行。
