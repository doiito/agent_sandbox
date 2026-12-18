# rc58：会话信息、稳定分页与可调整 TTL

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0054](../adr/0054-session-info-pagination-and-renewable-ttl.md)完成 Linux session 的实时信息、租户分页和有界延期/缩短，并提供零第三方运行依赖的 Python/Node 原生接口及显式 E2B facade。继续执行[功能优先与一般安全基线](../adr/0049-functional-delivery-and-baseline-security.md)，没有恢复全面 CVE 深审；未改 OSv，不重复其完整昂贵矩阵。

## 行为

- `GET /v2/sessions`：仅列当前租户存活会话，按创建时间和 ID 在整个集合确定性排序。分页冻结 ID 集合，后续页刷新状态、跳过删除/到期项，不混入后建会话。每页1..100项，快照30秒/每租户8份/全局128份；游标绑定租户和排序，失效明确报错。
- `GET /v2/sessions/{id}`：launcher 确认 VM owner 存活后返回同一身份、模板、实际内存/vCPU、guest 协议和当前起止时间及 `max_expires_at`。E2B 的 `envd_version/envdVersion` 如实填写 `fc-agent/v2` 或 `v3`，没有伪造 envd 版本。
- `POST /v2/sessions/{id}/timeout`：从现在重设剩余1..300秒 TTL，可延长或缩短。VM 硬寿命不可延长，默认不超过600秒，运维可进一步降低；warm VM 以实际 host/guest 剩余窗口减10秒守护余量作为硬上限。超过上限明确拒绝，不能复活过期 VM、重置出生时间或补一次执行。执行自身 timeout 仍独立。

Python `Sandbox.list(...).next_items()`、`get_info()`、`set_timeout(seconds)` 与 Node `nextItems()`、`getInfo()`、`setTimeout(milliseconds)` 使用包内原生客户端。暂停恢复、元数据筛选等未实现选项仍明确拒绝。API 进程重启后的跨进程目录恢复仍未新增。

## 功能验收

- [完整 CI]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/ci.log`）通过：Go test/vet/race、Rust test/clippy、静态编译和协议回归，Python32项、Node18个具名用例及固定 TypeScript 声明检查。新增真实辅助进程/单调 timer 测试覆盖旧期限后同 owner/PID、并发延期、硬上限、到期回收与不可复活；API 覆盖稳定分页、全局排序、租户和缓存边界。
- [ARM64 无网卡 QEMU]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/arm64-qemu-receipt.json`） **32组通过**，含实际签名离线包验签/安装、包内 SDK/mkfs、guest/allocator/池，以及已有 session 组内新增生命周期测试。ARM64 KVM 按用户范围免验。
- [x64 同包 KVM 回执]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/kvm/kvm-receipt.json`）：warm pool29、job/API28、session26及包内双SDK v8回归通过；原有 Bash、后台命令与交互 stdin 流程保持通过。
- 新生命周期专项 Python/Node **各26项**通过，使用60秒运维硬窗口：核对实际配置资源、全局升降序、翻页中新建/删除和跨租户游标；运行 `sleep 3` 的命令跨过初始2秒期限仍保持同一 ID、工作区和一次执行；缩短到1秒销毁活跃交互命令，不可复活，三个租户 slot 随后全部可复用。
- [真实 warm 补验]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/warm-stream/results/warm-stream.json`） **13项通过**：新增跨旧期限续期、同 owner/硬上限、缩短到期销毁与替换 VM 洁净性；原实时输出、取消/复用、Bash/PID/env/cwd 与二进制 stdin/EOF 流程保持通过。

四套成功夹具各41个安装文件均核对同一候选摘要。[原始冻结]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/source-binding.json`）记录232份文件；[最终绑定]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/final-source-binding.json`）明确仅三份验收脚本在 CI 后修正，应用、guest、SDK和包保持不变。[自评审](../reviews/2026-11-03-session-lifecycle.md)保留发现及影响范围，未为夹具修改重跑完整 CI/QEMU/基础 KVM。

## 失败记录与交付

rc57 真机首轮发现 host 的准备回执仍用300秒旧上限，warm会话领取503；新增590秒真实协议交换回归后生成 rc58，job请求上限仍为300秒。[拒绝记录]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc57-rejection.json`）与失败归档保留。rc58 首轮生命周期夹具误配四并发/两身份，launcher正确拒启；第二轮断言误写128MiB，而包默认256MiB。分别只修夹具身份数和按真实配置核对资源，在全新目录重验；两份失败归档及[脚本差异]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/harness-revision-2.json`）保留，均未计为成功。

- x64：`dist/osv-sandbox-2026.11.03-rc58-linux-amd64.test-signed.tar`，SHA-256 `12e8f236e81caf2bcdf2c3a31136ab25279aa537a7d0310b7713693cc9991299`。
- aarch64：`dist/osv-sandbox-2026.11.03-rc58-linux-arm64.test-signed.tar`，SHA-256 `1270bc2ab31c1825f1091a11ea2963b47b01f356c349d65018b155898789c687`。

对应独立安装器 `dist/osv-offline-release-rc58-linux-{amd64,arm64}` 与项目测试公钥配对。每包41文件，真实运行依赖、mimalloc及Bash源归档均在项目目录。本轮 host 修复复用未改动且已验证的 `assets/allocators/mimalloc/artifacts/rc57/` 和 `assets/offline/candidates/rc57/`；这些是 rc58 真正依赖，保留，不因目录名称含 rc57 删除。

[固定 E2B 审计]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/e2b-matrix.json`）为 **22/34**：新增 list/get_info/set_timeout，同候选双语言正反例共44份报告；距离28项仍差6项，完整生态目标未完成。[启动性能门禁]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/startup-gates.json`）仍为 `target_met=false`，本批功能与 QEMU 结果不充作性能证据。暂停/快照、OSv流式、其余运行时/MCP/网络/观测、正式签名和生产流量仍待推进；域名证书按用户要求延后。

[服务器清理]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/server-final-cleanup.json`）核对六套 rc58 成功/失败夹具的 unit、VM身份、任务/cgroup与凭据无残留；[本地清理]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/local-cleanup.json`）仅删除重复 staging、上传归档、已拒绝包和 QEMU 验证镜像，保留最终包、安装器、实际依赖及失败证据。[汇总回执]（历史附件已缺失，原路径：`../../results/2026-11-03-session-lifecycle/rc58/acceptance.json`）绑定全部摘要，完整项目目标仍未完成。
