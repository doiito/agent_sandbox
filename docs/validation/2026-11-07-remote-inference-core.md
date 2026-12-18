# 远程推理共享核心验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-07。关联 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)、API-04。阶段结果见 [receipt]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/phase-receipt.json`）。本阶段只证明共享策略、持久账单及主机推理引擎；完整需求继续开放，未发布远程推理能力。

冻结162项源输入，源码归档及摘要见 [inputs]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/inputs.json`）。变更限于租户推理策略与新核心、既有 HTTP 出口的可选观测点和扩展审计字段；不改 guest、签名、公开路由或 SDK 的能力声明。此核心没有产品构造调用点。

| 验证 | 结果与范围 |
|---|---|
| [定向 race]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/race.json`） | 推理、egress、guest proxy 与认证97项测试/子测试通过；辅助子进程入口单独运行时预期跳过1项，父测试实际启动并 SIGKILL 该子进程 |
| [租户补验]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/tenant.json`） | 原有独立速率、entrypoint/并发及 session 持额3项通过；只补原筛选遗漏的名称，不重复上述97项 |
| [vet]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/vet.json`） | 包及测试静态检查通过 |
| [ARM64 编译]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/arm64.json`） | CGO_ENABLED=0，ARM64静态测试 ELF 编译通过 |
| [ARM64 QEMU]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/qemu.json`） | 同一 ELF 在无网卡 TCG Linux 中执行24个核心测试及40个子测试；64项通过，辅助入口单独运行预期跳过1项；真实 loopback HTTP/TLS 和独立进程终止均执行。原始串口见 [日志]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/arm64-qemu.log`） |

主机端真实 TLS 验证固定 DNS/IP 与证书身份，注入私有凭据且不读取环境代理。端点、正文、预算和超时拒绝在提供方调用之前发生；已知ID重复不重发。并行8次调用在预算只允许2次完整保留时，仅2次到达提供方，其余6次立即拒绝。现有网络并发槽与已获准 guest 通道复用，不重复取槽。

完整错误状态、重定向、错误媒体类型及非法 JSON 返回本地错误并结算已观测字节；超限只额外观测1字节且费用封顶。部分响应、调用中取消、超时和引擎关闭保留未知费用；未派发取消、DNS/IP拒绝、拨号和TLS失败不产生尝试费用。测试同时检查取消后的槽回收。

持久存储包含并发预算、精确整数溢出、跨 tenant/lease、调用次数/任务容量、关闭/导出/精确回收、损坏文件拒绝及写入故障。完成提交前与 rename 后的故障都阻止返回模型数据并停止新消费；重启按规范文件恢复未知保留或已知完成。独立进程在实际 POST 已到达提供方之后被 SIGKILL，随后恢复保留金额，验证进程锁已释放且相同ID未重发；启动和拨号审计在终止后仍完整存在。

一般安全检查覆盖凭据文件权限/所有权、硬链接、末级及父目录符号链接、头注入与大小；账单、发现及审计没有 prompt、输出或凭据内容。计量是配置的本地 microcredits，不能当作提供方实际扣款证明。

所有检查前后162项源摘要一致。本阶段不重复完整 CI/KVM；在 root/API、两个 guest、双 SDK 和 MCP 接通并冻结完整候选后按既定策略运行。QEMU使用1024MiB测试夹具，结果不证明64MiB、启动时延、ARM KVM或完整离线发布。完整原性能/长稳门禁不变。

已结束的 QEMU 展开目录、启动容器和重复 ELF 在保存并校验 [程序归档]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/validation-programs.json`）、串口及源证据后回收；宿主引用检查和回收量见 [retirement]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-core/retirement.json`）。真实运行依赖和 rc75 候选不在本次回收范围。
