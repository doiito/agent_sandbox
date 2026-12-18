# 2026-11-06：活跃会话的绑定能力查询

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

状态：宿主与双SDK本地功能验证通过；[ADR-0074](../adr/0074-active-session-capabilities.md)、[实施复核](../reviews/2026-11-06-active-session-capabilities.md)、[阶段证据]（历史附件已缺失，原路径：`../../results/2026-11-05-active-session-capabilities/phase-receipt.json`）。证据目录沿设计开始日保留，验收日期为2026-11-06。

新增GET /v2/sessions/{id}/capabilities，输出原CapabilityReport加session_id。API创建时保存已认证模板的独立快照，每次通过owner短连接查fresh session-info，核对ID/backend/digest，再应用当前tenant策略。模板停止新VM准入不撤销原会话的已验证运行时合同，原TTL/硬寿命和每次API授权继续约束。POST sessions/jobs和全局CapabilitiesFor仍验证签名有效期。

模板目录不可用条目保留已有代码会话所需的code profile/语言/limits，Available继续false，不承诺one-shot或新VM可用。Python session.capabilities及Node session.capabilities校验session/backend/digest和认证；代码发现改用该路径，避免在活跃会话控制前重新进行新准入。MCP后续将使用该入口，代码工具本轮尚未实现。

五项新增Go顶层测试与相关TestSession/TestCode/TestDirectoryWatch/TestTemplateCatalog带race通过（14.610s）；vet通过。验证缓存与原manager的map/slice不共享、当前tenant允许语言变动不污染其他结果、跨tenant404、launcher失联或fresh身份变化失败、真实Unix下h.mu和Session.opMu被占仍可查询、请求取消不关闭owner、legacy控制忙429后仍可用，以及已停止新准入时拒绝再次创建VM。fresh identity校验不使用只刷新租期的旧helper快照。

双SDK各新增2项，Python完整77项、Node完整60个命名用例及TypeScript正反例通过；已实现的E2B五项及原生代码合同一起回归。SDK使用标准库/Node内置模块，无外部新增运行依赖。guest未改，不重复原32组QEMU，不把API夹具当作真实签名到期KVM验证。

当前发布仍rc70。MCP代码工具、代码镜像签名、新双架构离线包、完整候选CI、指定x64同包真实vsock/KVM cold/warm与ARM离线/QEMU尚待。E2B23/34、要求28未达到；64MiB、启动性能和完整40项继续开放。
