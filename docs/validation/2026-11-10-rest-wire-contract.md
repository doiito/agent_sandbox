# 完整REST契约与rc81本地验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

2026-11-10，按[ADR0087](../adr/0087-offline-rest-wire-contract.md)完成当前REST线协议、双架构离线包及本地验收。[汇总收据]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/acceptance.json`）绑定各阶段原始结果、源码、签名包与实际程序。本地阶段当时尚未执行指定机同包KVM，保留[rc80](2026-11-10-kvm-rc80.md)基线；后续[rc81指定机原15套/516项](2026-11-10-rc81-kvm.md)已通过，见独立的新合并收据。gRPC与原性能/生产门禁仍开放。

## 实现范围

[canonical OpenAPI](../../api/contracts/openapi.json)包含45个实际注册操作与74个schema，SHA-256为`ba78d43b16fd7b368ce2a637b0cfdf4588b9c07113d75b2cd554963bce20ea47`。请求与响应使用各自真实Go wire类型；生成器逐项核对路由和handler，拒绝未知自定义序列化器、遗漏/额外路由和陈旧输出。固定官方元schema、许可证及原有Python校验依赖均保存在项目，检查器禁止网络ref。生成器只进入开发工具，不进入API运行时。

覆盖legacy v1、健康/就绪、JSON、SSE事件及HTTP/1端口101协议；独立preview origin继续透明代理上游body，不虚构固定上游响应。JSON schema描述类型和静态约束，实际权限、状态、动态能力及策略仍由服务判断。推理错误原本已有可选`invocation_id`，本轮为它单独建模，保持原响应字节；通用两字段错误没有放宽为任意对象。

完整CI后发现离线安装器需要允许两个新增文档路径；实际Pack旧行为拒绝证据已保存。只开放`docs/contracts/openapi.json`和`docs/API-CONTRACTS.zh-CN.md`，相邻私钥/任意文档仍拒绝。新增文件参与原签名清单和篡改检查；历史包不强制补齐新文档。随后普通安装测试发现：调用者`umask 0077`使嵌套目录不可被非root读取。安装器现根据已验签payload归一化全部父目录为0755，文件仍为0444/0555，私有incoming根目录最后开放，再原子发布并同步。

## 原始失败与覆盖

所有原始失败保留，不改写为成功：

- [实现前证据]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/before/receipt.json`）：实际推理writer成功，旧通用schema拒绝既有`invocation_id`。
- [校验器r1]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/validator-r1/receipt.json`）：离线样例解析根缺少components，修正工具解析上下文后通过。
- [native r1]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/native-targeted-r1/receipt.json`）：生成器用例已通过，sandbox测试因多余import未编译；只修该import，复用已绑定的生成器结果，补齐[native r2]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/native-targeted-r2/receipt.json`）。实际Go encoder产生43个样例，真实HTTP处理器产生56个交换，均由独立离线校验器核验。
- [安装权限失败]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/bundle-delta/failed-r1.json`）：实际安装后的嵌套目录为0700。修复后普通4项通过；[r2驱动失败]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/bundle-delta-r2/failed-driver.json`）发生在驱动错误期待无测试文件CLI的测试ELF时，不是产品用例失败。
- [完整ARM首次夹具失败]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/arm-full/receipt.json`）：适配init漏带同目录辅助源码，QEMU尚未启动；补齐夹具后执行原整包分母及新增检查。

[完整canonical CI]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/ci-r1/receipt.json`）通过，1039项输入执行期间无变化。随后只有安装器实现与原有测试两个已冻结文件发生产品差异；[完整受影响补充]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/bundle-delta-r3/receipt.json`）核对实际Go依赖图，复用相同输入/ELF的普通4项，补齐race 4项、vet与两架构静态CLI。无测试文件的CLI由Go list确认，不伪造测试ELF。其余CI不重复执行。

## 当前完整离线包

[构建收据]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/rc81-build/receipt.json`）绑定1047项输入，所有五套原签名模板/BOM及完整包验签通过。两包均携带同字节OpenAPI及独立使用说明；目标机使用文档不依赖Python或生成器。

| 架构 | payload文件 | 完整测试签名包SHA-256 |
| --- | --- | --- |
| x86_64 | 86 | `effcffdfde1d9e04e0bf61f1952c6efd8c4c2690d83903584ae0123c768e368e` |
| aarch64 | 71 | `fdb59c1d7645818ebc58c1c028323e8c1da5ce6d2a4aed2cd0311e5957b67a6d` |

- [实际x64安装]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/native-installed/receipt.json`）：独立静态bootstrap验签安装，86项payload逐项核验；`umask 0077`下所有payload父目录0755，UID/GID 65534实际读取安装后的schema。实际安装API同UID运行，mTLS HTTP/1.1与HTTP/2共10次请求通过并退出，未调用launcher。内部进程探针的`test_signed_package:false`仅表示其自身不负责验签；外层安装器已独立证明它执行的是同包payload。
- [ARM定向QEMU]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/arm-focus/receipt.json`）：无NIC运行实际ARM程序，原7组加推理错误组共8组通过；实际ARM生成器输出匹配canonical，实际签名API以UID/GID 65534完成两HTTP协议10次请求后退出。
- [ARM完整签名包QEMU]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/arm-full-r2/receipt.json`）：保留原54组，增加非root读取安装后契约，共55组通过，含双SDK、v7推理、OCI、MCP、egress、OTLP、guest/host池和musl/mimalloc原检查。使用既有整包功能夹具6GiB/600秒预算，无NIC；不作为生产内存/启动速度证明，ARM KVM按用户要求不验收。
- [官方Distribution独立互操作]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/registry-interop/receipt.json`）：同包实际amd64 CLI处理两架构五套模板，mTLS+Basic、push/pull/import、原签名字节、重复push无blob上传、拒绝错误认证及官方OCI schema通过；不是ARM ELF联网执行，也不代替实际VM。
- [官方Collector与实际非root API]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/official-api/receipt.json`）：同包API与官方Collector通过mTLS、require-production、三信号、敏感哨兵不外泄和最终请求排空。7次HTTP请求包括真实404/405，导出状态和`unmatched`路由正确；API/Collector均退出。root launcher为脚本夹具，不能计作KVM或root持久审计验收。

## 后续边界

rc81本地结果本身不替代指定机原15套同包KVM；后续同包KVM已有独立通过证据，两个阶段收据保持历史状态，也不关闭原40项总需求。gRPC、剩余运行时兼容、真实warm/cold/snapshot性能与样本量、mimalloc实际任务A/B、长稳/密度/故障和生产恢复等仍按原门禁推进。K8s和过期公共TLS证书按用户要求暂缓。

本轮副本清理记录见[清理规则](../ARTIFACT-RETENTION.zh-CN.md)与[回收收据]（历史附件已缺失，原路径：`../../results/2026-11-10-rest-wire-contract/cleanup-r2/receipt.json`）：宿主无引用后回收21个路径，独有实际程序字节压缩保留；扣除证据归档后项目卷估算减少2.53GiB，另释放tmpfs约1.85GiB。完整包、有效基线、真实项目依赖和所有失败/通过日志保留，清理后两包及bootstrap摘要复核通过。
