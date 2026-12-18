# 2026-11-05：原生代码上下文双SDK

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

状态：Python/Node原生session.code本地验证通过；[ADR-0071](../adr/0071-code-client-handles.md)、[实施复核](../reviews/2026-11-05-code-native-sdks.md)。[阶段证据]（历史附件已缺失，原路径：`../../results/2026-11-05-code-native-sdks/phase-receipt.json`）保存源快照及日志，依赖仍为标准库/Node内置模块。

提供create/default/get/list/restart/remove、已知执行ID的execute、connect observer、poll及cancel。上下文不可修改且带归属/代次，执行绑定session/context/generation/language；突发断线或ACK身份错误后保留ID，不重放源码。create异常也保留自动生成的context ID。准备状态、取消ACK、移除ACK均不冒充执行完成。

两个SDK各新增12项：上下文生命周期/代次、零超时及空源码、断线句柄保留、创建回包丢失保留ID、完成后分页、取消占位/淘汰、二进制输出/空错误、伪造身份/序号/终态、错误context及重复list、旧模板/语言拒绝、输入预算/选项、修改ACK绑定。Python全59项及Node全40个命名用例通过；TypeScript对新接口和readonly/错误语言/源码类型/未知选项的正反例通过。源码未改guest/宿主，承接上一阶段真实32组QEMU和宿主race/vet证据，未重复计算为新增VM验收。

执行源码64KiB，environment64项/16KiB，单值8KiB，执行超时默认60秒、0无限制、最大300秒，均不延长租期；单次code RPC和初次能力查询默认10秒，Python参数秒、Node毫秒。原生事件保持MIME/base64；分页最多64条，末页与终态分开判断。Python大JSON整数保留，Node使用标准number精度。取消和remove的ACK只确认请求接受，仍需后续观察。

当前发行仍rc70，本工作区新增能力尚未进入离线包。E2B的run_code/create/list/restart/remove_code_context五项、MCP、代码模板签名产物、最终候选完整CI/指定x64同包vsock/KVM、ARM新包离线安装及实际SDK→VM尚未验收。E2B仍23/34、要求28未达到；64MiB、启动性能及完整40项继续开放。
