# rc73 代码执行超时与同包回归

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

rc73 的 SDK 超时修复、代码 cold/warm 与显式模板选择通过；原默认 shell 的 cwd 拒绝后清理故障阻止整个候选验收，当时验收基线仍为 rc70；后续由[rc74](2026-11-06-code-template-rc74.md)修复并完成同包验收。[ADR-0078](../adr/0078-code-deadline-error-classification.md)与[ADR-0079](../adr/0079-terminal-supervisor-channel-reset.md)分别跟踪两项问题。

| 检查 | 结果与证据 |
| --- | --- |
| 超时边界 | Python80、Node63和TypeScript声明通过；提交/查询分别覆盖截止前后传输失败、保留原异常cause、一次提交及终态取消，回调异常保持原样。[定向记录]（历史附件已缺失，原路径：`../../results/2026-11-06-code-deadline/unit-receipt.json`） |
| 冻结完整CI | [444项输入未变]（历史附件已缺失，原路径：`../../results/2026-11-06-code-deadline/rc73/ci-receipt.json`），313.896秒，通过；原始源码快照保存 |
| 签名与BOM | [5个模板配置]（历史附件已缺失，原路径：`../../results/2026-11-06-code-deadline/rc73/artifact-verification-receipt.json`）验签/镜像摘要/官方CycloneDX schema通过 |
| ARM离线包 | [无NIC QEMU48组]（历史附件已缺失，原路径：`../../results/2026-11-06-code-deadline/rc73/arm64-qemu-receipt.json`）通过，实际包验签/安装、双SDK摘要、静态musl/mimalloc及功能检查；6144MiB为安装夹具，不是产品或64MiB内存验收 |
| guest复用 | rc72 guest与镜像未改，[68组输入与实际agent字节核对]（历史附件已缺失，原路径：`../../results/2026-11-06-code-deadline/rc73/guest-functional-binding.json`）一致；该证据不包含后续ADR-0079修复 |
| 实机代码 | [同包KVM记录]（历史附件已缺失，原路径：`../../results/2026-11-06-code-deadline/rc73/kvm/kvm-receipt.json`）：每路径Python33/Node32/MCP25，共180项通过，含执行期限、确认取消与后续会话可用 |
| 显式模板 | 默认保持shell，cold/warm各10项通过，核对签名digest/backend、共享cwd、双SDK运行、MCP owner能力及全局租户额度 |
| 原默认回归 | API28/session26与14个VM基础隔离检查通过；随后Python旧SDK的权限不足cwd返回503。尚未执行到后续交互stdin检查，不将此前监督器QEMU证明算作这次实机通过 |

模板选择脚本曾读取SessionInfo不提供的template_id；在冻结包完成后修正为实际backend和签名digest，未改发布载荷。原冻结脚本、[修订摘要]（历史附件已缺失，原路径：`../../results/2026-11-06-code-deadline/rc73/harness-revision.json`）和各诊断失败记录均保留。最终上传脚本及载荷全部摘要绑定。

监督器单独100次拒绝cwd/复用通过，但包含生产命令处理逻辑的QEMU第二次即出现ConnectionReset，随后清理超期；正式agent pipeline的新增回归也在修复前失败。已按ADR-0079修复，后续新guest/候选继续验收。rc73的[原始KVM日志]（历史附件已缺失，原路径：`../../results/2026-11-06-code-deadline/rc73/osv-rc73-kvm.log`）及完整结果保留，五个夹具的服务、VM和凭据已清理，四个成功夹具删除安装副本，失败安装包保留诊断。

| 架构 | 测试签名包SHA-256 |
| --- | --- |
| amd64 | `c1bd088494969cd0d35278e1f5dd16db740954c01fd3dfc07dcc10b6b500e7ec` |
| arm64 | `23b6bb184c194716efb0ad49d14a4c27f11e9d68e5a2f2b5ff256ab1936937ae` |

真实依赖继续保存在项目中；rc72已完成验证的ARM夹具和差分往返副本经归档后释放2,837,704,704字节。功能和既定性能门禁合格、一般安全基线通过后即可发布，增强安全审计不作为前置；K8s暂缓。当前未宣称整个候选、性能、64MiB或原40项需求完成。
