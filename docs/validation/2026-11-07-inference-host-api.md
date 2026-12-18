# 远程推理主机 HTTP 与账单运维分段验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-07。设计为 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)，接续[出口服务验证](2026-11-07-remote-inference-service.md)。本段验证主机处理器、独立 root RPC 和随静态程序提供的账单命令；API-04 保持进行中。

`POST /v2/sessions/{id}/ml/invocations` 从 API 会话 owner 进入独立 launcher 连接。root 再核对 session registry、当前绑定的模板、租户许可及 VM/lease/task，使用启动时独立加载的策略摘要与出口核对；同步 shell 锁不阻塞该通道。同一调用 ID 重复提交返回冲突，不再发送模型请求。`GET /v2/ml/bills/{task}` 在会话销毁后继续按租户读取持久账单。

公开能力给端点别名、价格与限额，私有策略摘要、URL、凭据路径保留在服务内部。推理调用与历史账单分别声明能力；反复查询不重复添加方法，服务不可用时去除旧方法。当前签名验证器仍拒绝 v7，真实合法旧模板不开放推理入口。

同一静态 `osv-sandbox-egress` 增加 root 运维命令，常规 daemon 继续以非 root 用户运行：

```text
osv-sandbox-egress -config /etc/osv-sandbox/egress.production.json bill-export -tenant TENANT -task TASK_ID -output /var/lib/osv-sandbox-bill-archives/TASK_ID.json
osv-sandbox-egress bill-verify -archive /var/lib/osv-sandbox-bill-archives/TASK_ID.json
osv-sandbox-egress -config /etc/osv-sandbox/egress.production.json bill-retire -archive /var/lib/osv-sandbox-bill-archives/TASK_ID.json
```

导出要求账单已关闭，排他发布 0600 文件到受控目录并同步；已有文件不覆盖。`bill-verify` 不读取 daemon 配置，不需要运行中的服务。回收前重新验证规范记录、绑定、计量及 SHA-256，同步归档，再经控制 socket 请求服务按精确摘要删除 live 账单；归档继续保留。归档不保存模型输入、输出和凭据。未知参数与帮助在读取 daemon 配置前处理。

冻结 [184 个输入]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-host-api/inputs.json`），[完整来源归档]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-host-api/source.tar.gz`） 与[阶段收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-host-api/phase-receipt.json`）保留在项目目录。

| 检查 | 结果与范围 |
| --- | --- |
| 本机 sandbox 包 race | 738 项通过，0 失败；显式排除 5 个外部 KVM/cgroup 夹具，另有 3 个预期 skip |
| 运维入口包 race | 12 项通过，0 skip、0 失败，含帮助、参数拒绝和配置无关的离线校验 |
| vet | sandbox 与运维入口包通过 |
| ARM64 静态编译与 QEMU | 109 项通过，44 个顶层测试；推理 case 集合与本机完全一致，只有 CrashProcessHelper 预期 skip |
| 非 root 生产出口进程 | 14 组通过，UID 65534、production=true；真实本地 TLS 提供方共 5 次 POST，含 SIGKILL/SIGTERM 恢复与持久计量 |
| 随程序提供的账单命令 | 同一 amd64 ELF 实际执行导出、防覆盖、配置不存在时离线验证、精确回收，以及 daemon 停止后的离线验证 |
| 既有非 root 代理进程 | 同一 ELF 的 8 组回归通过 |

验证程序摘要：

- amd64 静态出口程序：`66a75ffb87e817845ba44347ced58a6e1970d47e8603cc5aaf357643e7a5ebf0`。
- ARM64 静态 Go 测试程序：`6bc331348e29bad38529ac934daeb97f6c08b0f2480a4717146dd5dc11691b94`。
- QEMU 无网卡、TCG、1024 MiB，使用项目已有固定内核与 BusyBox；这些只证明组件功能，不证明 64 MiB、性能或正式离线安装验收。

公开 HTTP 测试通过实际 Unix launcher/出口服务和受控 HTTP 提供方运行，VM 身份与未来 profile 由测试结构体构造。该证据不证明真实 guest、vsock、签名 v7、API mTLS 部署、Python/Node SDK、MCP 或同候选 KVM 已完成。本轮没有重跑完整 CI，也不关闭原启动性能、内存、长稳及发布门禁。

最初受限命令禁止本地 TCP/Unix 套接字，全包测试提前失败。原始记录保存在 `restricted-attempt/`，相同 184 个冻结输入随后在宿主环境通过；通过数取宿主结果，未删减失败记录或修改用例以绕过环境限制。

验收结束即[回收本轮中间产物]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-host-api/retirement.json`）：273 个宿主进程检查无引用，归档并逐字核对两个验证 ELF 后删除 7 个展开文件，包括重复程序和 QEMU initramfs，共移除约 50.64 MiB 的分配空间，验证程序归档约 13.61 MiB。必要依赖、源码冻结、原始日志和运维命令实际产生的私有账单归档保留在项目目录。
