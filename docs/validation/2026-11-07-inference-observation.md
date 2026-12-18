# guest 推理独立观察通道组件验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本阶段修复 [rc76 真实 KVM](2026-11-07-inference-rc76.md)的查账失败，执行 [ADR-0082](../adr/0082-guest-inference-observation-admission.md)与[实施前自评审](../reviews/2026-11-07-inference-observation-admission.md)。这是宿主产品修复的组件证据，新候选及真实 VM 复核仍待完成。

已核对的 v7 root upgrade 使用有界 transport 入口，解析首个请求后再申请模型/网络工作槽。合法 bill/policy GET 保持身份、策略、审计和持久状态核验，独立于工作并发；POST invoke 与普通 HTTP/CONNECT 继续使用原全局/租户工作配额。速率令牌每次 upgrade 只计算一次。全局入口为工作并发加16、租户入口为工作并发加4，继续沿用头/正文、总期限及退出加入规则。

原实现的新增满载 UDS 回归以 `egress_busy` 失败，[失败记录]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-observation/regression-before-fix.json`）与 KVM 审计一致。修复后的定向 race 证明：模型占满时 bill/policy 返回 reserved；新模型和普通 v7 代理仍被拒绝且没有新消费；取消及 root close 保留 uncertain 全额占用；租户/全局慢头上限、断开释放及复用通过。全局测试首次误给租户64并发，被现有策略上限拒绝；改用合法16并发验证全局17入口上限，保留失败日志。

后续受影响检查冻结 **546 项**源码/验证输入及快照：

| 检查 | 结果 |
| --- | --- |
| Native race | [246 pass、0 fail、1 个专用崩溃 helper 预期 skip]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-observation/r1/native.json`）。包括推理、普通 egress/proxy、VM relay、MCP，及实际 Python/Node/C shim 客户端到 root/UDS/TLS 模型的既有进程链路 |
| vet | sandbox、MCP 与出口 CLI 通过 |
| ARM 编译 | 当前测试 ELF 静态编译通过，SHA256 为 `ed1a26f7360862675cb1373ebf25fa7adf076e8110af9564dbfd6dd7e367da73` |
| ARM 函数 | [无网卡、1024 MiB、TCG QEMU]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-observation/r1/qemu.json`）完成 [189 pass]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-observation/arm64-root.log`），与 native 同包 TestInference 集合[完全一致]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-observation/arm-case-set.json`）；一项崩溃 helper 预期 skip |

SDK、签名合同、实际 Linux/OSv guest 镜像和账单格式未修改。新宿主出口二进制仍须进入新双架构离线包，集中运行完整 CI、ARM 真包与 Linux/OSv cold/warm 实际 KVM，并完成相关原回归。当前测试中的 root/VM owner 是明确构造的夹具，不升级为实际 guest 或发布证明；API-04 和原性能/内存/长稳门禁仍开放。
