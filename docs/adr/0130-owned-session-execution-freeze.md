# ADR-0130：由 VM owner 冻结与恢复 Linux 会话执行

状态：Accepted；日期：2026-11-18；需求 LIFE-01/02/03/04、SEC-03、API-01/02/03、QA-01/02/03/05、REL-04。

## 背景与决定

2026.11.17 已完成当前范围的双架构离线发布，原 40 项需求仍有未完成部分。LIFE-03 的暂停/恢复和快照保留原范围；本决策先交付同一存活 VM 的执行暂停/恢复，持久快照另行设计和验收，不以冻结替代快照，也不增加 E2B 兼容计数。

现有 Linux backend 使用 `--no-api`。固定 Firecracker v1.16.1 的 API 有 `PATCH /vm`，但上游另有裸 pause/resume 后 vsock RX 被错误阻塞的修复。直接开放该 API 会同时涉及 VMM 行为变更和新控制 socket。使用现有每 VM 独占 cgroup v2，由 root launcher 写入 `cgroup.freeze`，并等待内核 `cgroup.events` 确认；保持现有无 Firecracker 管理 API 的启动方式。此选择不依赖 guest 配合，也不把 host 的 `SIGSTOP` 单进程操作当成整台 VM 冻结。

来源：[固定版本 API](https://github.com/firecracker-microvm/firecracker/blob/v1.16.1/src/firecracker/swagger/firecracker.yaml)、[固定版本 changelog](https://github.com/firecracker-microvm/firecracker/blob/v1.16.1/CHANGELOG.md)、[上游裸恢复问题与修复](https://github.com/firecracker-microvm/firecracker/pull/6100)、[Linux cgroup v2 freezer/kill 文档](https://docs.kernel.org/admin-guide/cgroup-v2.html)。上游缺陷说明是采用前的风险依据，不代替本项目固定二进制的实际测试。

## 不变量

- 只操作 launcher 当前持有的 Linux 会话 VM；核对专用 leaf cgroup、租约、PID start ticks、活进程、直接 domain 成员及没有后代 cgroup。禁止冻结 API、launcher、父 cgroup 或从用户请求接受任意路径/PID。
- 控制文件通过同一固定目录 FD 的相对打开访问，拒绝符号链接、普通文件系统和替换的身份。冻结写入成功不等于完成，必须确认请求值、`frozen`、`populated` 和同一 owner。
- 暂停仍占用物理预留、唯一 UID、活动租户配额与内存；soft TTL、hard lifetime 和已开始操作的 host 截止时间继续推进。恢复不延长任何期限，不重置 VM 出生时间，不将已使用 VM 放回 pristine 池。
- host 元数据、TTL 设置、恢复和整会话销毁可用。新的 guest 交互在暂停/转换中明确拒绝；先前已准入的操作保留原截止时间。缓存观察与需要 guest 回复的控制分开处理，不能因普通健康轮询而误杀暂停会话。
- 转换串行且有界；Close/TTL/owner 丢失不等待转换锁。写控制文件之后的超时、失联或身份变化属于状态不确定，不能返回成功或自行反向写入来猜测恢复；owner 按已验证身份进入回收，未知目标不得被当成已回收并释放配额。
- 销毁冻结 VM 使用现有 host 强制回收，验证所有相关进程死亡后释放资源；不等待冻结 guest 的优雅 shutdown 或把暂停隐式转成恢复。

## 接口与交付顺序

原生会话增加幂等 pause/resume；成功分别返回同一 ID 的 `paused`/`running` 信息。HTTP/native gRPC、Python/Node 原生客户端及 MCP 同步实现能力和错误语义。暂停状态不得被存活查询、分页、续期或 API 心跳误判为不存在。E2B pause/connect 的持久化语义保持显式不支持，直到其独立契约满足。

先完成[详细设计](../design/SESSION-PAUSE.zh-CN.md)和[自评审](../reviews/2026-11-18-session-execution-freeze.md)，再实现底层目录/身份/异步状态控制及普通/race 定向测试。随后在隔离内核夹具和实际 KVM VM 上验证停止执行、恢复后的新 vsock 连接及冻结期间强制回收。只有组件资格通过，才接入完整会话状态机、API/RPC、双 SDK 和 MCP。

受影响实现完成后集中冻结一次候选 CI、双架构编译、ARM QEMU 功能及 x64 同包定向 E2E；共享生命周期变化按影响追加原取消、TTL、端口、watch、代码任务和池回归。当前正式发布保持原样，昂贵启动采样仅在新候选进入发行验收时运行。组件通过不代表 LIFE-03 或原 40 项完成。

机器可读设计约束见[会话暂停契约](../contracts/session-execution-pause.json)。现阶段产品 `pause_resume` 能力保持关闭。
