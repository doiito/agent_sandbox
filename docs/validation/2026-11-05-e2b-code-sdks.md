# 2026-11-05：E2B代码解释器双SDK本地契约验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

状态：五项E2B代码适配完成本地验证，实际同包VM门禁待完成；[ADR-0072](../adr/0072-e2b-code-lifecycle.md)、[自评审](../reviews/2026-11-05-e2b-code-sdks.md)、[阶段证据]（历史附件已缺失，原路径：`../../results/2026-11-05-e2b-code-sdks/phase-receipt.json`）。当前发行仍rc70，兼容分子保持23/34，要求28项未达到。

Python run_code/create/list/restart/remove_code_context与Node runCode/create/list/restart/removeCodeContext接入真实原生SDK。Context保留id/language/cwd，生命周期方法等待真实过渡；执行保留原生已知ID，只发送一次，E2B观察失败负责独立取消并确认。原生观察断线语义不变。

本地测试使用带状态API夹具，覆盖全部五方法、同上下文与下一代次绑定、其他上下文保留、完成后剩余页、跨帧UTF-8、富结果/空字段/大JSON整数、用户错误和运行时故障、回调类型及顺序/重入查询、提交/创建ACK丢失、取消ACK丢失/未知提交占位、取消后临时404不得当作终态、回调失败/阻塞时deadline、Node AbortSignal及准备期取消、清理不确定请求owner close、配额/旧代次的已知拒绝、旧模板/输入/语言与owner校验。它们不执行真实解释器代码，不替代此前真实语言QEMU或后续SDK→VM证据。

Python新增16项、完整75项通过；Node新增18项、完整58个命名用例通过；固定TypeScript5.9.3的五接口/回调类型/language-context互斥正反例通过。运行命令为Python unittest discover与scripts/test-node-sdk.py，日志和输入快照保留。SDK仍仅标准库/Node内置模块，无新增外部安装依赖。

宿主代码HTTP把子对象not_found归一为code_not_found，原会话缺失仍not_found；真实Unix guest转发夹具→launcher→HTTP区分用例通过。21项TestCode带race通过，vet通过。这是本轮唯一宿主行为调整，guest编译输入保持33项与已接受双架构32组QEMU相同，不高频重跑VM矩阵。完整候选CI安排在MCP/模板/SDK冻结后。

执行默认60秒、0不限执行期、最大300秒，不延长租期；准备最多40秒。Python请求timeout单位秒，Node毫秒，默认10秒。取消确认独立8秒、单RPC最多2秒，失败请求owner close最多6秒并明确CodeCleanupError；owner关闭请求不被算作终态证据。Node异步回调等待可中断，Python独立定时线程在同步回调阻塞时仍取消guest；本地同步回调无法安全强制停止，返回后报告超时。Execution计数未对外提供，保持None/undefined。

尚待：MCP代码工具、签名代码镜像与pristine池交接、新离线候选、完整候选CI、指定x64服务器同包真实vsock/KVM双SDK cold/warm/回收、ARM新包离线/QEMU功能。64MiB和原启动性能门禁继续开放，完整40项未完成。
