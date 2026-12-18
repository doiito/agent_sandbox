# 2026-10-30：rc34 Linux pristine warm pool 与离线包验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

依据 [ADR-0032](../adr/0032-linux-pristine-pool-runtime.md)、[VM pool 管理设计](../design/WARM-POOL.zh-CN.md)与[实施自评审](../reviews/2026-10-30-linux-pristine-pool-runtime.md)，Linux 公开 job/session API 已接入预启动池。root launcher 按不可变签名 profile 管理 ready 队列；领取时从队列原子移出，重新核验 guest/lease/PID/cgroup/签名/寿命，再进行唯一 prepare 和持久归属提交。已领取 VM 永不回池；取消、到期、退出与停止均由同一个 owner 销毁，确认清理后才释放物理预算及唯一身份。

后台只占物理预算，前台独立占 active，避免池占满后无法领取。补池先补最小目标，再公平增长热 profile，受并发、令牌桶和各 profile 退避约束；前台登记 demand 后暂停新补池，可淘汰最老 idle 或取消 boot，并等待真实释放。内存压力、签名失效或审计故障停止补池并回收 idle，活动租户按原租期收尾。配置默认关闭；OSv pool 尚未接入，整项 LIFE-04/PERF-03 仍未完成。

| 架构 | rc34 测试签名包 SHA-256 | 验收 |
|---|---|---|
| [x86_64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc34-linux-amd64.test-signed.tar.gz`） | `24f4b0281a6b2da36df31649d2defa3b83bb4fa479a720a9a919ed2e84d1da52` | 指定服务器核对完整 tar，断网独立验签、隔离安装后进行 warm 专项与冷路径回归 |
| [aarch64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc34-linux-arm64.test-signed.tar.gz`） | `21eb0b570a71d63524ee631b97d9f87c8b39a40648fd946eef8709af38cbeea3` | 无网卡 QEMU 真包验签、安装及 25 项功能；ARM64 KVM 按用户范围免验 |

## 实现中的发现与修复

pristine 健康 ping 原先计入 guest 的 100 帧租户请求预算，可能让预热数分钟的 VM 无法服务。现在分开计数：pristine 检查自身仍有 6000 次上限和 600 秒硬寿命，准备后保留租户请求预算；成功响应强制携带 `pristine_revision=2`，旧 v3 guest 不可混入新池。两架构 agent/rootfs 和摘要均存于项目 `assets/offline/`，没有新增第三方运行库。

rc33 启动阶段曾在 jailer 完成 cgroup 迁移前检查其最终归属，导致安全检查过早拒绝。rc34 先等待 guest pristine readiness，再确认 lease/PID/cgroup，未删除归属校验；[旧候选日志及审计]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc33-warm-diagnostic-results.tar.gz`）保留。领取同时检查 guest 剩余寿命和 owner 原始 deadline，staging/预热时间也计入硬界；宿主 session TTL 从发送 prepare 前开始。审计其他路径出错也会被补池维护与领取主动观察并锁存。

另修正 session TTL 测试的时序假设：API 隐藏过期会话早于清理 ACK，并不代表租户配额已经释放；测试用明确屏障验证 ACK 前拒绝、ACK 后恢复。没有放宽生产配额语义。

## 指定服务器真实 KVM

`validation-host` 上使用独立 `PrivateNetwork` systemd 夹具，测试 CA/mTLS 和两租户凭据，不接入用户域名。最终 warm 配置为 active=2、物理实例=3、三个唯一 jail 身份，两个固定 profile 为 128 MiB/1 vCPU 和 256 MiB/1 vCPU，各 min_ready=1。配置、安装后二进制和脚本的精确绑定见[验收元数据]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/acceptance-metadata-rc34.json`）。

[warm pool 报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/warm-pool-rc34.json`） **23/23**，验证：

- 初始 idle 计物理、不计 active；直接发送 110 次 revision-2 pristine ping 后，公开创建接口领取的 VM ID 与预启动 VM 相同。
- session 输入只读，两个租户的 VM/宿主 UID 不同，workspace 不互通，跨租户查询 404；被租户配额拒绝不改变池资源账本。
- 用后实例销毁不回池；warm job 实际执行，warm session TTL 到期回收；384 MiB 不匹配规格走显式 cold 路径并恢复补池。
- 杀死 ready VM 后不向请求交付死亡实例；暂停 ready VM 并断开 HTTP 创建连接，领取被取消，物理 active 归零，另一租户仍可执行。
- SIGKILL API 时仅回收其活动 VM，未领取池仍存活；API 重启不复活旧租户会话。
- 同时有 active 与 idle 时 SIGTERM launcher，退出状态 0、资源清零；SIGKILL 后保留 orphan 归属证据，重启先对账清理，再建新池并执行后续任务。

扩展验收中的三个脚本问题均保留失败报告：长 UDS 路径需通过已打开目录的 `/proc/self/fd` 访问；断连后创建 ACK 丢失保留 15 秒租户配额；`Type=exec` 返回不代表 HTTPS 已监听。修正仅涉及验证工具，未放宽服务行为、自动重试未知结果或忽略错误。最终脚本仅对明确未执行的 429 busy 有界重试，对 API 重启后的只读 doctor 轮询等待监听就绪。[初次 19 项]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc34-warm-server/results/warm-pool.json`）、[路径失败]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc34-warm-server/results/warm-pool-unix-path-failure.json`）、[配额窗口失败]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc34-warm-final-server/results/warm-pool-quota-window-failure.json`）、[API 就绪时序失败]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc34-warm-final-server/results/warm-pool-api-readiness-failure.json`）均可复查。

另用同一已签名包新建 cold 夹具：包内 [Python SDK]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-rc34.json`）、[Node SDK]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/node-sdk-rc34.json`）回归通过，[job API]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/api-e2e-rc34.json`） 28/28、[session API]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/session-api-rc34.json`） 26/26。[宿主检查]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-rc34.json`）观察 14 个真实非 root/seccomp/cgroup 受限 VM，结束目录、cgroup、进程零残留；[双 VM 正常停止]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/vm-owner-shutdown-rc34.json`）及[launcher 崩溃回归]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/launcher-crash-rc34.json`）通过。

最终 warm/cold 夹具均已移除临时 units、TLS 和租户凭据；[warm 清理绑定]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc34-warm-final-server/results/acceptance-metadata.json`）、[cold 清理绑定]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc34-base-final-server/results/acceptance-metadata.json`）确认 job 目录、cgroup 和三个 jail 身份的宿主进程均为零，保留安装包和去凭据的证据。

## CI、ARM64 和 OSv

[完整本地 CI]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/ci-rc34.log`）退出 0，含 Go test/vet/race、Rust test/clippy、双语言契约、发布安全负例与静态编译。helper pool 用例覆盖并发唯一领取、prepare ACK 丢失不重试、健康检查中的取消、前台回收不被 refill 抢占、profile 退避公平性、最低目标重平衡、内存压力、签名过期、审计故障、配置冻结和 owner 寿命。这些 helper 用例不等于对应故障已有完整 KVM 证据。

[ARM64 无网卡 QEMU]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc34.log`） 25/25，使用真实签名包验证/安装、包内 SDK、完整 loader/库闭包执行 mkfs、ext4 文件信息、pristine 只读挂载及原生 ARM64 host pool/owner/断连测试。QEMU 内的 host pool helper 不运行嵌套 Firecracker，不是 ARM64 KVM 或性能证据。验证内核/模块在项目 `build/validation/qemu-arm64/`，运行资产在 `assets/offline/`。

最终源码重新编译的 OSv harness SHA-256 为 `f6b5c3fdb5a99a9d1e03f8d94ad9ed96293f29c03306dbedc05936842d5f9ae3`，在无路由命名空间复用签名 stdin-r3 模板，完成 [33/33 跨进程 KVM 回归]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/osv-cross-process-rc34.json`），夹具/cgroup 清理通过。它只证明既有 OSv 路径未回归，不能证明 OSv warm pool 或生产准入通过。

与 rc31 的已验签 [x64]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc31-rc34-amd64-comparison.json`）、[ARM64]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc31-rc34-arm64-comparison.json`）逐文件比较显示 host、guest rootfs、配置、手册、launcher unit 和签名元数据更新，kernel/VMM/客户端 SDK/运行库不变。E2B 显式适配层仍为 [10/34]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/e2b-matrix-rc34.json`），证据索引已绑定 rc34，没有增加兼容计分。

## 尚未通过的门禁

功能报告的启动样本只用于确认真实路径，不构成分位数或 1–2 ms 证据。[机器启动门禁]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/startup-gates-rc34.json`）仍为 `target_met=false`，`--require-target` 退出 1：Linux/OSv 的 warm/cold 各缺至少 1000 个合格真实 KVM 样本及完整要求的故障证据。正式非测试打包脚本现在强制执行该检查；dirty-test 包不算正式发行。snapshot、OSv pool、长期压力与原有发布门禁继续待完成。

宿主 swap 仍使 production doctor 不 ready；测试 CA 不替代已过期的用户域名证书。正式签名和生产流量切换均未执行。
