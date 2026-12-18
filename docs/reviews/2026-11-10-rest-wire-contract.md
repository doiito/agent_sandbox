# REST线协议实施前自评审

设计：[ADR-0087](../adr/0087-offline-rest-wire-contract.md)。按设计、自评审、失败证据、实现、验证顺序推进。

验收后复核：当前45个操作/74个schema已通过实际encoder/HTTP响应和离线正反例，完整CI与两文件安装器差异补充通过。真实签名安装暴露的umask嵌套目录缺陷已有原始失败、修复及双架构非root读取证据；未扩大任意文档路径白名单。rc81本地与ARM完整55组、五模板registry、实际非root API/官方Collector通过，见[验收记录](../validation/2026-11-10-rest-wire-contract.md)。工具编译/驱动失败与产品权限失败分别保留；本地阶段当时的指定机同包KVM缺口已由[rc81原15套/516项](../validation/2026-11-10-rc81-kvm.md)补齐；gRPC、其余运行时和原性能等仍开放。

| 发现 | 严重性 | 处理与验证 |
|---|---|---|
| 推理错误附带invocation_id，上一轮通用错误说明漏掉此扩展 | 高 | 保留实际身份字段，为推理单独建schema；先保存旧通用schema拒绝实际推理错误的证据，不把已派发调用变成可重试失败 |
| omitempty不能证明请求字段可缺省；默认/null和response required语义不同 | 高 | 生成输入/输出两种schema，required显式来自业务；以实际解码/响应和反例核验 |
| InferenceUnits、time与RawMessage不能由底层Go kind猜测 | 高 | 明确专门映射，未知自定义marshaler使生成失败；验证大于JS安全整数的decimal字符串与nil/时间 |
| schema清单和服务路由容易各自漂移 | 中 | AST核对pattern及handler，类型编译绑定；陈旧产物、缺路由/重名operation/path参数遗漏均拒绝 |
| 任意object/map兜底会产生看似完整但不可用的契约 | 中 | 请求及固定外壳闭合；动态payload/字典仅在实际支持的位置开放并说明。根输入/成功JSON响应必须为具名、具体schema |
| SSE/101和preview不是普通JSON接口 | 高 | 独立媒体类型/帧schema和既有协议说明，真实SSE/端口回归验证；preview不虚构应用body |
| 静态schema不能确认租户权限、镜像能力和实时限额 | 中 | capability链接及动态约束说明，保留服务端检查；schema通过不代表准入成功或性能达标 |
| 文档目录被CI忽略会漏掉契约变更 | 中 | canonical文件置于api/contracts，CI显式生成检查及离线元schema验证；签名包携带同字节文件 |
| 为schema增加运行时反射或全包验证会损害主路径性能 | 中 | builder仅链接开发CLI；API使用普通wire结构，不做每请求schema验证，不新增运行依赖 |

实施前结论：按此设计推进，未要求额外用户确认。一般安全沿用现有边界，增强审计不增加发布前置；gRPC和完整候选/性能等仍独立验收。
