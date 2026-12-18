# rc55：真实 Bash、运行参数与 E2B 命令句柄

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0052](../adr/0052-bash-and-e2b-command-handles.md)完成 Linux session 的 env/cwd、可信 started/PID 帧与双语言显式 E2B commands.run/list/connect/kill、command_handle.wait。继续按用户[功能优先、基本安全保留](../adr/0049-functional-delivery-and-baseline-security.md)执行；本批未开展全面漏洞深审。

## 功能与边界

两架构离线 guest 内置真实静态 GNU Bash 5.3，支持数组、关联数组与进程替换；guest 初始化标准 `/dev/fd` 与 stdin/stdout/stderr 链接。源码归档、固定摘要、构建配置、许可证和实际链接库保存在[项目 Bash 目录](../../assets/bash/README.md)，完整 Bash 源归档随包交付。Bash 使用 musl C allocator，Rust guest/executor 继续使用 mimalloc3.3.2 secure4，未宣称 Bash 使用 mimalloc，也未据此宣称性能提升。

命令以 Bash `-l -c` 执行；实际子进程 PID 先于输出，经 protocol/job/nonce 绑定后提供给适配层。list 仅列运行命令，connect 按当前会话 PID 重连，底层控制仍使用 opaque ID。env/cwd 只影响子进程，最多32项/8KiB环境、每值1KiB，cwd 为最多1024字节的 guest 绝对路径且降权后 chdir。能力分别声明 session_environment/session_working_directory，不扩展 Linux 一次性 jobs 契约。

UTF-8 增量回调分别处理 stdout/stderr；wait 缓存结果或非零退出异常，重复等待不重复执行/回调。Python timeout（秒）与 Node timeoutMs（毫秒）为观察期限，0 不增加观察期限；超时后进程仍可列举/重连。服务端执行上限、会话 TTL、单执行与输出配额继续生效。Node 后台自动消费输出，disconnect 停止回调且不杀进程。自定义用户、PTY、交互 stdin 保持明确未支持，stdin 两项留给后续批次。

## 实测证据

- [完整本地 CI]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/ci.log`）：Go test/vet/race、Rust test/clippy、静态构建、协议检查及 Python27项、Node16个具名用例、固定 TypeScript 声明编译通过。guest30项通过、1项挂载特权测试交给 QEMU。控制并发、PID/绑定拒绝、观察期限和取消的定向 race 测试通过；Node 门禁拒绝只有文件级退出结果的伪通过。
- [ARM64 无网卡 QEMU]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/arm64-qemu-receipt.json`） **32组通过**：实际签名包安装、包内 SDK/mkfs 闭包、allocator/guest/池/会话检查及 Bash 语言功能。首个 rc54 的解包空间不足和 `/dev/fd` 缺失[失败日志]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/rc54-qemu-failed-full.log`）保留；修复产品 FD 链接，并将 QEMU 测试内存由768MiB调至1536MiB后，重新冻结 rc55、完整 CI、双架构构建/验签和实际验收通过。ARM64 KVM 按用户范围免验。
- [x64 KVM 主回执]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/kvm/kvm-receipt.json`）：同 rc55 包完成 warm pool29、API28、session26及安装包内双 SDK v7。Python/Node 分别24/25项 E2B 命令断言覆盖 Bash 进程替换、PID 与 $$ 一致、env/cwd不泄漏、增量回调、退出7异常字段、缓存等待、断连/重连、取消137、观察超时仍存活、跨租户404及权限不足 cwd 启动失败后继续使用会话。原生后台流程22/55项也通过。
- [实际 warm 新路径]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/warm-stream/results/warm-stream.json`） **7项通过**：真实领取预启动 VM，nonce 绑定输出、取消后 prepared 状态、会话/文件复用，以及 Bash PID/env/cwd/断连重连取消和后续新命令。

三套服务器夹具每套均核对安装的 **41个文件**与候选载荷摘要一致。[冻结来源]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/source-binding.json`）记录217份源码/测试/脚本；验收期间无运行源码漂移。主 KVM 证据归档 SHA-256 为 `518aad5fb82a3fbf59a06b1ec4dad94dc021acc36748565c742ab9c564369ed6`，warm 补充为 `eb4f7a2b1113974e4f9d68e0971264881fd9b367bb9dd48abb2d6bc7e6555b9b`。

## 离线包与剩余范围

- x64：`dist/osv-sandbox-2026.11.03-rc55-linux-amd64.test-signed.tar`，SHA-256 `483d96eefd67aee0b77b55e18901732fca24e4bd1c9c1bffaeefa328e47661e3`。
- aarch64：`dist/osv-sandbox-2026.11.03-rc55-linux-arm64.test-signed.tar`，SHA-256 `49fdd5ec4dbe96311f60103b2a78bddf06d2d6fd0eff1824e1bd69f08e4beb63`。

对应独立安装器为 `dist/osv-offline-release-rc55-linux-{amd64,arm64}`，配项目测试公钥使用。真实依赖与最终包保存在项目，目标机不从 `/tmp` 查找库或下载依赖；离线源码重建不在本轮需求内。

[固定 E2B 审计]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/e2b-matrix.json`）增至 **17/34**，新增五项均有同候选双语言真机正反例；原 rc53 索引/证据保留。距离28项目标仍差11项。显式 facade 仍要求原生 Client，并非未经修改的官方 SDK。[启动性能门禁]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/startup-gates.json`）仍为 target_met=false，未将功能或 QEMU 样本计为 warm 性能通过。交互 stdin、OSv 原生流式、其余 SDK/MCP/运行时/网络/观测等原需求继续跟踪；正式发布/生产流量与用户延后的域名证书尚未验收。

[服务器最终清理]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/server-final-cleanup.json`）确认三套 unit、任务/cgroup、VM UID进程及临时凭据无残留；可重装副本释放602484736字节。[本地清理]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/local-cleanup.json`）与[bootstrap清理]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/bootstrap-cleanup.json`）合计释放1556631552字节，删除重复 staging、失败候选和验证临时文件，最终包/安装器/源/库/证据均保留。[汇总回执]（历史附件已缺失，原路径：`../../results/2026-11-03-bash-e2b-commands/acceptance.json`）记录精确摘要。
