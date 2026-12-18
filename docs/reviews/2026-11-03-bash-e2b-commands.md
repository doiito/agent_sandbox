# Bash 与 E2B 命令适配实施前自评审

对应 [ADR-0052](../adr/0052-bash-and-e2b-command-handles.md)。

| 关注点 | 设计与验证 |
|---|---|
| 用 sh 或 opaque ID 假冒上游 Bash/PID | 两架构真实 Bash，started 帧实际 child.id，使用 Bash 数组及 guest 内 $$ 真机核对。 |
| timeout 错当 guest kill | 观察期限独立于执行期限，超时只断观察，真实命令继续并能重连。 |
| pid 越界或复用 | 只解析所属 session 的运行记录，底层仍用命令 ID；无宿主裸 PID 操作。 |
| cwd/环境污染 trusted agent | 仅对子进程设置，降权后 chdir，保留配额/租期/认证，数据不进审计日志。 |
| 重复 wait 重新执行或重复回调 | 同句柄缓存终态与异常，增量解码分别维护两流；实际计数文件核对一次执行。 |
| 静态 shell 运行缺库 | 查 ELF/架构/链接来源，Bash 语言真任务与 ARM QEMU，真实依赖留项目。 |
| 未支持选项默默改变行为 | stdin/user/PTY 等显式拒绝；矩阵两项 stdin 保持未完成，不删分母。 |

## 实施与集成发现

- ARM C 链接最初误用 Rust compiler-builtins/unwind 导致 configure 的 dprintf 探针链接失败；改用保存于项目的真实 musl CRT/libc 与 C libgcc/libgcc_eh，未注入函数桩或伪造 configure 缓存。两架构 Bash 均无动态解释器/NEEDED；Bash 使用 musl C allocator，不宣称其使用 mimalloc，Rust guest/executor 仍保持 mimalloc。
- Node 受限运行环境可能只报告文件退出码，不能证明具名测试运行。新增门禁要求 16 个声明用例逐项成功，并使用项目内固定 TypeScript 编译器核验声明。完整 CI 在正常测试环境通过。
- 观察 RPC 与控制请求共用连接，增加只针对本地控制连接占用的有界等待；逻辑执行 busy 仍直接返回。定向 race 回归确认观察与控制并发不破坏会话，观察断连/期限不关闭控制 owner。
- 首次 rc54 QEMU 实测发现含 Bash 源归档的解包空间不足，以及真实 shell 缺少 `/dev/fd`。保留失败完整日志与候选摘要，未将其计为通过；rc55 在 guest 初始化标准 FD 链接，QEMU 夹具内存从 768MiB 调至 1536MiB。新候选一次完整 CI、双架构构建/验签和 ARM64 无网卡 QEMU32组通过。双 SDK 真机脚本也增加 Bash 进程替换断言，等待 x64 KVM 执行。
- rc55 ARM64 已实际通过 32 组 QEMU 检查，包含包内离线安装/SDK/动态工具闭包与 GNU Bash 数组、关联数组、进程替换和浮点 printf。真机与 QEMU 来源均为相同冻结代码；测试环境容量不作为产品性能样本。

- 同 rc55 包 x64 KVM 已完成双 SDK v7（E2B命令24/25项断言），warm29/API28/session26及实际预启动VM新路径7项；每套41文件逐项摘要一致。三套夹具退役确认无VM UID进程/任务/cgroup，重装副本清理完成。五项E2B操作计入17/34，完整目标未完成。
