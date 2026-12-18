# 受监督解释器的独立控制通道验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-05；对应[ADR-0066](../adr/0066-interpreter-control-channel.md)、EXEC-01/02和代码上下文前置工作。正式共享监督库新增类型化解释器管道；真实Python、JavaScript、TypeScript经默认生产helper，在x64及aarch64的无NIC QEMU实际通过。发布基线仍为rc70，代码上下文服务/API/SDK/MCP及warm交接待实现，固定E2B仍23/34，原40项、64MiB和启动性能条件继续开放。

## 实现

[workload.rs](../../linux-guest/src/workload.rs)的spawn_kernel返回同一监督Process及两条独立匿名管道。父端非阻塞；用户fd3只读、fd4只写，stdio独立。root helper先保留3/4，避免覆盖Rust内部exec失败管道，再仅将这两个fd转交给UID10000的解释器；root监督socket和cgroup句柄不进入用户进程。实际用例检查管道方向及root句柄身份，Node自行复用某个已关闭fd数字不算泄漏。

Process不能跨线程迁移，编译失败测试约束该性质。后续常驻worker须在自己的线程内创建并持有Process直至清理；当前未通过短RPC临时线程接入该能力。Node输入改用内置net.Socket的事件驱动pipe读取；UV_THREADPOOL_SIZE=1时，用户的真实异步文件读写仍能完成。

## 实际验证

原始输入、二进制、binding、receipt和日志保存在项目 `results/2026-11-05-interpreter-control/`，由[阶段回执]（历史附件已缺失，原路径：`../../results/2026-11-05-interpreter-control/phase-receipt.json`）索引。语言验证器是guest PID1，调用正式共享Rust库；其helper是默认构建的/sbin/agent-init，没有用mock代替进程或cgroup。

| 矩阵 | x64 | aarch64 | 覆盖 |
|---|---:|---:|---|
| R4受监督解释器 | 17组 | 17组 | 缺入口/exec错误通道、UID和fd方向/身份、Python状态/双上下文/子进程/科学库/富结果/环境恢复/异步与错误/额度、CPU与已等待await中断后复用、脱离进程组后代回收及重启；JS/TS同类状态、错误、富结果、单线程池异步文件及各三轮CPU/await中断；最终零工作负载cgroup |
| R2共享监督core | 10组 | 10组 | 真实PID、普通stdin/洪泛、并发归属、退出及清理、定向SIGINT、启动失败、helper丢失拒绝复用 |
| R2实际命令pipeline | 5组 | 5组 | 实际run_job/run_job_stream，双输出/退出码、固定及交互stdin、Started/事件顺序、输出预算、取消与超时后的清理和复用 |

合计64组。R2和R4的正式Rust监督、主agent及依赖输入摘要一致；R4改变了语言Python脚本、语言验证器、定向回归和测试runner。R2未执行新语言脚本，因此不重复不受影响的30组；历史R10的fatal reset双架构证据保留，本阶段没有把它改写为新运行结果。当前helper摘要如下：

- x64：`0db1b8ab7e3f8d6726c6737e6d2665ac8efb8bd9e0fa748a95d61429479d8b9b`。
- aarch64：`7c7936b37e87741ba974070688d27c10383e1bd30fd524f8eb9b8f2911f817d3`。

两个默认helper均通过静态musl及mimalloc3.3.2/secure4检查。native Rust回归54通过、4项专用环境忽略；其中正式pipeline的两项PID1用例已在本矩阵实际运行。不可跨线程迁移的compile-fail doctest通过，含验证器的all-targets clippy -D warnings通过。新增Python定向回归在真实selector进入等待后发送SIGINT，再验证取消及同一事件循环继续执行，已纳入verify.sh。

语言夹具使用1536MiB，不是最小内存验收；R4工具耗时x64约79.30秒、aarch64约133.95秒，包含VM、所有语言任务和资产复核，不是warm启动时间。两架构均明确TCG/no NIC；x64 PC/max与既有BIOS，ARM virt/cortex-a72。没有安装宿主软件或改变全局配置，ARM KVM按用户要求免验，最终x64同包KVM仍待完成。

## 发现和修复

旧qemu64 CPU缺少固定NumPy二进制所用的SSE4.1 pinsrq，首轮实际触发SIGILL。反汇编和原日志留档；语言夹具改为TCG max CPU后实际通过。这说明当前x64科学运行时至少需要SSE4.1，不能宣称兼容只有基础x86-64指令的CPU；新模板发布时仍需补齐目标CPU基线检查。

首次后代清理夹具仅等PID文件出现，可能读到尚未写入的空文件；修为等待真实PID内容。另一项实际问题是Python在epoll等待期间收到SIGINT，仅Task.cancel会排入回调但不唤醒selector，系统调用可能重新等待600秒。R3的x64真实await中断未完成、ARM时序下通过；现改用call_soon_threadsafe调度取消并唤醒事件循环。R4两架构均先通过/proc/wchan确认真实await等待，再发pidfd SIGINT，中断后读取原变量通过。

受限sandbox允许创建Python socketpair但禁止send，导致asyncio的唤醒写入被拒绝；原始失败和明确EPERM探测保留。定向回归在限制外0.046秒通过。Rust回归的受限socket/loopback权限失败亦保留，限制外54项通过；没有削弱用例或将受限失败算成产品通过。

## 交付边界

本阶段实现并验证生产监督库的解释器传输接口，以及真实语言进程共存、中断和后代清理。上下文ID/代次、常驻worker、执行记录、独立vsock服务、会话授权、SDK及MCP尚待接入；现有模板不会自动宣称代码执行能力。完整候选CI、签名镜像/离线包和同包cold/warm验收将在公开功能冻结后集中完成。历史运行时来源锁及库仍在项目assets目录，验证副本可按归档后的精确清单清理。

本阶段已按[精确回执]（历史附件已缺失，原路径：`../../results/2026-11-05-interpreter-control/retirement-receipt.json`）删除11份结束的验证目录和已归档日志副本，共5,512,360,300常规文件字节，约5.13GiB；实际输入、二进制、各轮原始失败和通过证据均已归档。选定路径在删除前没有观察到进程引用或挂载，删除后全部不存在，双架构真实运行时逐文件封印和归档证据摘要复核通过。真实assets、Cargo工作构建、rc70及回滚包均保留；该数字不表示共享磁盘净空闲增量。

```bash
python3 scripts/test-linux-workload-qemu.py --architecture amd64 --kernels \
  --work build/validation/code-contexts/fd-amd64-new
python3 scripts/test-linux-workload-qemu.py --architecture arm64 --kernels \
  --work build/validation/code-contexts/fd-arm64-new
```
