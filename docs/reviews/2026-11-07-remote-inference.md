# 远程推理实施自评审

日期：2026-11-07；设计见 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)。

实施前结论：现有 egress 已具备固定 DNS/IP、TLS、无环境代理、限额、持久审计及 root VM/lease 绑定，可共享。普通 fetch 没有任务费用和已知 ID 账单，不能作为该需求的完成证明。OSv 已导出主动 vsock ABI，guest 接入无需向 VM 放置 API 凭据，但其签名及 backend 网络权限必须单独接通。

采用端点别名与管理员凭据文件，配置时交叉核对原 egress 白名单；并行消费在持久保留预算之后发生，避免多个请求同时越限。金额用整数并检查溢出，外部字符串表示。原始输入/模型输出不持久化，账单只记录主机身份、状态和计量。重启保留未确认费用及已知 ID，不能在超时后自动重发 POST。

先完成共享策略和存储，定向测试价格溢出、预算并发、跨租户/lease、原子提交失败、状态重载及关闭/导出约束。实现核心时不增加对外可用能力；后续实际 guest 与同包真机后才关闭 API-04。不会以 mock 提供方通过替代两后端 guest 调用验收。

共享核心实施后评审：采用原有出口地址/TLS校验与网络配额，增加可选的HTTP连接就绪观测；完整错误响应结算已观测正文，连接之后中断则保留未知预算。主动禁用请求正文重建并保持单次连接，未知结果不补发。凭据只由核心构造时读取并缓存；发现只使用别名/价格/限额 DTO。所有调用和拒绝都在引擎关闭的 join 范围内，最终账单与审计完成前不返回模型数据。

[冻结核心验证](../validation/2026-11-07-remote-inference-core.md)通过本地定向 race 100项、vet、ARM64静态编译及QEMU核心64项。真实提供方是受控本地 HTTP/TLS 测试服务；SIGKILL恢复使用独立进程与持久文件。证据只覆盖主机核心，不证明公开服务、VM逻辑任务绑定、guest SDK或实际业务提供方接入。当前核心没有产品调用点，保持未发布；后续优先接 root 身份、关闭/恢复的账单生命周期与实际 guest 调用。

服务接入前评审：模型与元数据通道分离，避免所有主连接被长请求占用后 root 无法关闭。grant、关闭和调用重放依据持久记录，不依赖易丢的 active map；内存 drain 仅用于阻止并发新调用并加入已存在的工作。close 必须能创建空关闭记录，以覆盖 bind ACK 丢失与乱序；完成后查询不能再发送模型。

root 绑定意图必须先于 bind 持久化；若 bind 已被接受但客户端没收到 ACK，销毁及启动恢复均能以相同绑定重复 close。现有一般安全边界继续依赖 kernel UID、root workdir、固定服务身份和签名能力，不能信任 guest 自报 task。关闭中的调用、服务与 launcher 分别重启、跨 tenant/lease/VM、满网络槽下控制通道可用、旧 profile 不授予权限、去敏查询以及恢复失败保留 workdir 都列入本段验证。guest SDK/实际vsock及同候选真机仍单独跟踪，不能以 Unix 协议夹具宣称完成。

服务接入后：[冻结验证](../validation/2026-11-07-remote-inference-service.md)通过定向race203项、ARM64 QEMU88项、实际非root生产出口12组与既有代理8组。完整grant/close、恢复意图及回收前导出已贯通内部服务，默认配置不启用推理；Manager附着预留v7且检查租户许可，现有验证器仍拒绝v7。修复了hijack reader读错误取消外层连接造成的意外EOF，保留预读数据并验证旧代理。case集合核对发现Kernel筛选误排除了一个普通测试，按原输入单独补验；没有重跑整矩阵。一般安全仍采用既有API/egress同UID的主机服务信任边界，不宣称彼此独立的OS级凭据隔离。

下一段必须接公开API与root active owner确认、随包账单运维命令、双语言SDK/MCP、Linux与OSv guest及签名v7。服务测试中的结构体v7夹具只证明root授权判断，不证明合法签名产物或真实VM已接通；不能关闭API-04。

公开接口/运维段实施前：HTTP只携带session/调用ID，不接受物理VM、lease、URL或计价字段；API owner不是root owner的替代。独立launcher RPC使用kernel允许的API UID、session registry、nonce与root在启动时独立加载的租户策略，模型期限独立于shell控制锁。bill读取与模型并发分离，保持跨租户404及撤权后历史读取。策略摘要只出现在私有UDS，金额字符串保留精度，默认能力继续由尚未支持的签名v7阻断。

运维归档为必要的永久数据，采用root拥有的私有文件，内容不含prompt、输出或凭据。排他发布不得覆盖已有归档；中断后retire仍需重新校验并完成文件/目录同步，不能把export的失败当作可删除账单的确认。测试覆盖实际Unix服务、错误owner/nonce/策略、关闭与取消、同ID不重发、损坏归档及失败回收保留原文件；SDK/MCP再用mTLS进程链路验证。完整候选之前只跑受影响层，不重复完整CI/KVM。
