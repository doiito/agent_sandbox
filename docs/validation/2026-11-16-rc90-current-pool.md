# rc90 当前候选 warm pool 验收

当前包为 `2026.11.14-rc90`，x64 SHA256 `779822912e5b78c79ae45c19539241c411f33d440dadf5b75aa57007a67766ff`。此前完整 CI、x64 非 root 安装、ARM64 无网卡 QEMU 62 组、原 KVM 15 夹具/516 具名检查及新增 44 项原生 gRPC 均已通过。OSv 只读输入的 cold/warm 两夹具 49 项检查、21 个唯一 job/VM 通过，详见 `results/2026-11-14-prepared-deadline/functional-acceptance.json`。

当前 Linux 原有池 29 项检查及真实内核 PID 拒绝、退避、恢复通过，任务 `rc90-linux-pool-faults-r1` / invocation `9638ce20eba6473c88f590eb93117185`。配置固定四物理槽位及配套身份/PID 预算，其余原参数保留。原夹具的 `production_validated:false` 是未更新的固定注记，保留原值；独立检查当前归一化配置 `production:true`、实际 doctor 的 production-policy 通过和当前包字节绑定，不以改写注记作为证据。

Linux 签名专项四个独立任务均成功且清理通过：空池 `reject`、同 profile 空池 `cold`、A/B 代际切换、真实 UTC 到期。到期任务在有效窗口准入并于到期后成功完成，新请求 503，idle 回收且预算归零。代际切换采用支持的 stop/config-replace/start；A/B 标记和旧 session 404 由原字节绑定的成功脚本直接断言，独立审计关联 B job/VM，原旋转夹具没有单独保存原始标记响应。Ed25519 签名和 SBOM 摘要在事后独立复核。

OSv 当前池为 24 项原有适用检查及 1 项明确新增的签名只读输入检查；旧“不支持 input”检查没有冒充只读输入成功。另有空池 reject/cold、真实补池失败恢复、实际 A/B 内容切换和真实签名到期证据。Linux 与 OSv 各 18 类必需场景已有当前候选证据映射；OSv 的 TTL 仅指 job，资源记账范围为 active/physical/identity。

后续[四条正式路线](2026-11-16-rc90-four-route-startup.md)各 1000 正式加 5 预热全部通过，共 4020 个唯一 job/VM。warm 使用最新 5/9/13 ms，cold 使用 400/600/1000 ms，全部慢样本保留并独立重算分位数。四路线同配置各 32 次补给观察也通过；场景与性能证据现已完成[机器门禁登记](2026-11-16-rc90-startup-gate.md)，require-target 返回成功。本记录不表示完整 40 项原始目标已完成，也不将测试签名候选改称生产发布。

清理已验收的两份 OSv 标记测试磁盘释放 805314560 字节。完整文件清单、精确重建配方、原始任务和签名证据均保留；重跑原分析脚本前可按配方恢复相同摘要。项目实际依赖、当前包及构建目录保留。
