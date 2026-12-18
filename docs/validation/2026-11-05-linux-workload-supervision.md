# Linux专属工作负载监督与命令共存验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-05；对应[ADR-0065](../adr/0065-linux-workload-supervision.md)、EXEC-01/02及持久代码上下文前置工作。共享Rust监督已接入正式guest普通命令路径，x64/aarch64同源码完成32组实际QEMU验证；native guest回归54通过、4个专用环境用例忽略，其中本轮新增的两个PID1用例已在QEMU实际运行。发布基线仍为rc70，新代码上下文API/SDK、同包KVM及完整新候选CI尚待完成，E2B仍23/34，原40项和性能/内存条件继续开放。

## 实现与选择

每工作负载PID namespace的旧原型有后代回收能力，但会让不同命令重复出现PID2，违背Bash $$和既有SDK commands.connect/kill/stdin的真实PID契约，因此正式实现采用guest内独立cgroup v2和专属root subreaper。保留session原PID空间及共享workspace；不通过修改断言或伪造PID解决冲突。

```mermaid
flowchart LR
    A[guest PID1 agent] -->|私有控制socket| B[root subreaper A]
    A -->|私有控制socket| C[root subreaper B]
    B --> D[UID10000 用户进程 A]
    C --> E[UID10000 用户进程 B]
    D --> F[A 的 fork / setsid 后代]
```

A及其后代在A的cgroup内，B在另一个工作负载cgroup内；可信subreaper本身位于用户cgroup之外。helper写cgroup.kill后以waitpid直到ECHILD，父进程验证完整ACK、helper成功退出、控制EOF、空组并移除目录后，才允许正常session继续使用。guest PID1的全局kill/reap已移除；waitpid(-1)仅由拥有单个工作负载后代的helper执行。

正式[agent](../../linux-guest/src/main.rs)与验证器共用[监督库](../../linux-guest/src/workload.rs)，通过新lib.rs链接。helper固定执行镜像内 `/sbin/agent-init`，实际验证也使用默认生产构建的该二进制。root helper环境清空，租户argv/env/cwd经私有有界通道传给降为UID/GID10000的入口；保留no_new_privs、rlimit和setsid。控制fd9/目录fd10均不传给用户入口。stdin/stdout/stderr独立，helper不往用户输出插入控制协议。

Started报告真实入口PID；Exited单独报告已知退出状态，Complete只表示全部后代已回收。父控制读写及stdin/输出非阻塞，Started先于流式输出，取消有界且幂等。正常清理保留另一个工作负载；helper异常或无法证明回收则将VM标为不可用，生产入口注册真实VM reset回调，阻止复用。没有增加第三方运行库，两个实际helper均通过静态musl+mimalloc3.3.2/secure4校验。

## 冻结源码的双架构矩阵

[矩阵索引]（历史附件已缺失，原路径：`../../results/2026-11-05-workload-supervision/matrix.json`）、各模式receipt/原始QEMU日志、源码快照、实际二进制和SHA256SUMS保存在项目 `results/2026-11-05-workload-supervision/`。同一架构三种模式使用完全相同的默认生产helper；两架构源码摘要相同。

| 模式 | x64 | aarch64 | 实际覆盖 |
|---|---:|---:|---|
| 共享监督core | 10组 | 10组 | 不同真实PID/$$、非零退出、UID/env/cwd、私有fd、正常退出及setsid后代回收、停止A保留B、真实stdin/洪泛、启动前取消/缺入口、空组、定向SIGINT、幂等停止、helper死亡拒绝复用 |
| 正式命令pipeline | 5组 | 5组 | 实际run_job/run_job_stream；stdout/stderr和退出码、固定二进制stdin/输出预算、Started PID与事件序号、交互输入ACK/EOF、取消/超时后复用 |
| fatal VM reset | 1组 | 1组 | pidfd杀死已启动helper，确认故障已注入，unusable回调调用真实poweroff，日志有实际VM restart并正常结束VMM |

pipeline直接把agent的专用Rust测试二进制作为guest PID1，调用实际命令/流式路径，helper仍是默认生产二进制；没有用mock代替进程、IO或cgroup。fatal使用观测包装打印故障标记后调用真实生产poweroff；故障注入前若出现意外poison会断言失败，不能冒充目标用例成功。

最终helper SHA256：

- x64：`2a47e0f8280950b5bd2ca58afc4e47a4d71fe21b15e8eb760a597b579708ad3b`。
- aarch64：`11e2dafbe82817e49b33e1e5ba4df4e23de584c1308a185a0fd0e28cd92e7f06`。

QEMU均明确TCG、无NIC、256MiB；x64使用项目实际6.18.56+内核和既有PC BIOS，ARM使用项目现有6.1内核。单次模式工具耗时约1.57–2.93秒，包含VM启动及整组任务，不是warm启动数据。没有登记为64MiB、KVM或生产性能通过。宿主全局配置未修改，未安装宿主新软件。

## 发现及修复

ARM首轮PID文件“已创建但尚未写完”导致验证器提前解析空字符串，改为等待可解析PID，保留原始失败。x64环境实际存在qemu-kvm但没有qemu-system-x86_64，且microvm BIOS名称不匹配；补齐既有工具/固件选择后，发现旧QEMU的TCG microvm偶发停在内核时钟校准。最终验证使用PC模型和明确BIOS；产品仍使用Firecracker，最终同包KVM验收没有被该功能夹具代替。

代码复核发现一次真实回归：在读取已有退出状态前检查时间，会把已结束的命令误判为超时。新增真实子进程测试先复现失败，再恢复“已知退出状态优先”的原语义；已知取消仍在推进启动配置前提交。失败源码、红/绿测试及最终全矩阵留档。

受限沙箱曾拒绝Unix socket/回环及部分临时文件操作，较早一次运行31通过、22权限失败、2忽略的日志保留；提高执行权限后运行既有回归通过。冻结最终结果为54通过、0失败、4忽略；新增两项guest-only测试在本矩阵实际通过。最终all-targets/含验证器clippy -D warnings通过。完整CI与最终应用API E2E将在代码上下文功能冻结后集中执行。

## 边界与后续

当前证明共享监督及正式命令路径，不等于完整vsock/launcher/API/SDK/MCP、pristine解释器ready或新离线包验收。父进程/线程退役、owner崩溃、TTL及实际KVM链仍保留在最终生命周期矩阵中。PDEATHSIG绑定创建线程，代码上下文必须由常驻worker创建并持有Process直至clean，不能在短RPC线程创建后转交。上下文仍属于同一tenant VM，不能当作彼此的安全边界。

回收[清单与回执]（历史附件已缺失，原路径：`../../results/2026-11-05-workload-supervision/retirement-receipt.json`）仅删除19份已结束的验证目录，合计198,530,522文件字节约189.33MiB。实际二进制、源码、receipt、原始失败日志先归档，删除前无选定路径的活动进程引用或挂载；删除后归档二进制摘要不变。真实Python/Node运行时、内核、Cargo工作构建、rc70及回滚资产均保留。数字不是共享磁盘净空闲增量。

```bash
python3 scripts/test-linux-workload-qemu.py --architecture arm64 \
  --work build/validation/workload-supervision/arm64-new
python3 scripts/test-linux-workload-qemu.py --architecture arm64 --pipeline \
  --work build/validation/workload-supervision/arm64-pipeline-new
python3 scripts/test-linux-workload-qemu.py --architecture amd64 --fatal \
  --work build/validation/workload-supervision/amd64-fatal-new
```

复现使用新的验证目录，依赖项目内真实内核/BusyBox/Bash和已安装的QEMU工具。仅guest-only用例会在隔离VM中挂载文件系统及reset；普通native回归不会执行这些操作。
