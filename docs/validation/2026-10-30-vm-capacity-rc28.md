# 2026-10-30：rc28 VM 资源账本与双架构验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0029](../adr/0029-pristine-warm-pool-and-startup-gates.md)、[管理设计](../design/WARM-POOL.zh-CN.md)和[实施前自评审](../reviews/2026-10-30-pristine-warm-pool.md)，将现有 cold job/session 接入统一资源账本。active 并发与物理实例数分别限制，物理资源按 guest+VMM 内存、vCPU、每 VM pids 及独立 jail identity 原子预留。超额在创建工作目录/VMM 前拒绝；清理失败保留资源、身份与目录证据并封闭准入。doctor 返回 `vm_capacity` 快照。

新增管理员配置 `vm_capacity.max_instances/reserved_memory_mib/reserved_vcpus/reserved_pids`。默认物理实例数等于 `limits.max_concurrent`，预算根据现有每 VM 最大限额计算；显式预算可使大规格请求先于并发上限被拒绝。账本复制配置值，运行后不跟随外部 Config 指针变化；所有释放幂等。预启动池、实例状态机和 pristine 准备握手仍未实现，不能把账本当作 warm pool 已交付。

| 架构 | rc28 测试签名包 SHA-256 | 验收 |
|---|---|---|
| x86_64 | `ab80c93c8c80b356d302420abcc63105c3f20def4fc45b2058a4a8d9ade91426` | 指定服务器 validation-host 还原 tar 和独立验证器摘要与本地一致，验签隔离安装后完成基线与专用容量 KVM 用例 |
| aarch64 | `ca339932817b87767e79c6da3ca26d68f3be03cca1dd8895bc1e281e3f69d0e5` | 本地验签，`-nic none` QEMU 真包安装、SDK 摘要、mkfs、guest 功能和原生 ARM64 Go 账本测试共 19 项检查通过；ARM64 KVM 依用户范围免验 |

## 容量实机证据

专用夹具 `/var/lib/osv-offline-validation-20261030-rc28cap` 配置两个 active 槽、两个物理槽及两个身份，但总预留内存只有 256 MiB。租户 A 创建 128 MiB guest，占用额外 128 MiB VMM 预留后，doctor 实测 active=1、instances=1、memory=256 MiB、vCPU=1、pids=64、空闲身份=1。租户 B 的 session 创建与一次性 job 都返回 429 busy，账本和工作目录完全不变；A 的真实 guest 命令仍成功。A 正常关闭后全部计数归零、身份归还，B 可立即创建不同 ID 的 VM 并执行命令，最终无目录/cgroup 残留。

[容量 KVM 报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/vm-capacity-rc28.json`） SHA-256 `4170e6d2d94f5d34d76ddec987e26dcf90c6a1e130cbb720b0aa6972d0f6db45`；[验收脚本](../../scripts/e2e-vm-capacity.py) SHA-256 `800db9aac69492177961b7df0d42eca83853d5598e112d97d23011f92338c58a`。此用例证明配置预留和共享准入生效，不把预留内存误作实测 RSS。

## 回归与边界

同一包的基线夹具 `/var/lib/osv-offline-validation-20261030-rc28base` 使用已安装包内 SDK：[Python]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-rc28.json`） SHA-256 `172291603fa6204bf599afe9fdecef3e209030f52188362f75f27fe4746d8dce`、[Node]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/node-sdk-rc28.json`） SHA-256 `5296c5add456da9864fd83f722dcf18215fc685147ebd7e32c2cd5f87ab70da4`，均通过原有 job/session/文件/E2B 正反例。[宿主报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-rc28.json`） SHA-256 `1d97c9b0c03ba19df3781556ae15276a80c89e8f9d0194ff2a96a7a96c136302`：27 项 API 回归、14 台受限 VM 及结束后零目录/cgroup/进程残留。两组测试单元与临时 TLS/租户凭据已清理，原始结果保留。固定 E2B 矩阵仍为 10/34，本轮没有增加兼容计分。

[ARM64 QEMU 日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc28.log`） SHA-256 `39a468f4cd8719946407da14e76eb3a48f8e8d86c6e1811ee7cc0c5217745377`，包含 5 项原生 ARM64 Go 账本测试组。定向 Go/race 测试覆盖并发身份唯一性、active/物理槽分离、内存/CPU/pids 各自超额拒绝、失败不部分扣账、重复并发释放、配置冻结、清理失败保留与禁止后续普通/预热/领取准入。[本地候选 CI]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/ci-rc28.log`） 退出 0，SHA-256 `52dee4a92acafd5fecc2cc56178ab7f83be945c87379487548786948ddfbdde6`；首次受限环境禁止 Unix socket，按同一命令在允许 socket 的环境复跑通过。

与 rc27 的已验签[x64 比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc27-rc28-amd64-comparison.json`）、[ARM64 比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc27-rc28-arm64-comparison.json`）确认 guest、SDK、VMM 和库未变化，host 二进制、配置及生产手册更新。真正运行制品保存在项目 `assets/offline/`；QEMU 测试依赖在临时目录不进入运行包。

warm pool 启动门禁仍无证据，`scripts/check-startup-gates.py --require-target` 继续退出 1。rc28 为测试签名 dirty-test 候选；正式签名、宿主 swap、有效域名证书及其他未完成需求仍阻止生产交付。
