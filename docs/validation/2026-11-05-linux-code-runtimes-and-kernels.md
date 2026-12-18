# Linux双架构代码运行时与持久解释器原型

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-05。对应[ADR-0063](../adr/0063-linux-language-runtime-closure.md)、[ADR-0064](../adr/0064-persistent-code-contexts.md)及原OSV-02/API-02。双架构运行时和持久语言进程原型已通过实际功能验证；正式Rust监督、代码上下文API/SDK/MCP、pristine预热及新发布包尚未完成。当前已验收发布基线仍为rc70，固定E2B保持23/34，完整40项、64MiB、2/5/10ms与生产条件继续开放。

## 运行时资产与闭包

最终真实库、loader、解释器、预装包、证书和来源均保存在项目 `assets/runtimes/linux-code/linux-{amd64,arm64}/`，没有使用/tmp作为真实依赖。固定输入见[来源锁]（未随公开源码上传，原路径：`../../assets/runtimes/linux-code/source-lock.json`）。CPython3.12.16源码编译；Node22.23.4使用分别锁摘要的官方x64/arm64归档，TypeScript5.9.3使用既有固定归档。Python预装NumPy2.5.4、pandas3.1.0、python-dateutil及six，包含pip25.0.1；Node包含npm10.9.9。目标机无需Docker、编译器、pip/npm下载或系统动态库安装。

| 架构 | 文件/链接 | 实际ELF | runtime-inventory.json SHA256 |
|---|---:|---:|---|
| x64 | 7000 | 179 | `b6ab5c1d5a0686c8f92257da86f55ece6fa1348bf095c63fc8b4847d3056bf8e` |
| aarch64 | 6999 | 178 | `4ad843d8ba39ca72cfe9bd963fd2419e2452a7a55fdcaa8d657d927a054bc70a` |

构建在禁网的已准备镜像中运行，记录实际镜像ID、原编译脚本快照、编译器、configure参数及dpkg版本。arm64使用交叉编译器和目标架构库，构建Python来自已编译的同版本native资产。每个文件记录来源和摘要，系统运行库的实际包归属与许可证随资产保存。递归解析每个ELF的PT_INTERP、DT_NEEDED、RUNPATH及符号版本；复制后再次禁止外部provider验证完整闭包，不允许用宿主库补齐缺项。

Rust静态musl+mimalloc发布路径保持既有实现；Python/Node在独立进程使用自身运行库和分配器。本次没有端到端分配器性能结论。新增代码模板将显式容纳较大的磁盘闭包，不能据此宣称64MiB运行内存达标。

## 实际功能结果

x64在禁网容器的独立根目录以UID10000执行；aarch64使用现有Linux内核、1536MiB、无NIC的QEMU系统模拟，以同一普通用户实际执行目标二进制。两者均通过：

- Python实际版本及SSL、SQLite、ctypes、readline、压缩、socket、multiprocessing信号量；
- NumPy矩阵乘法/线性代数、pandas分组统计和Unicode CSV文件往返；
- Python真实子进程、stdout/stderr和pip本地版本查询；
- Node实际版本、crypto/压缩、Unicode文件、真实子进程、Promise异步；
- 固定TypeScript编译器的真实转译、执行、变量复用，以及npm/tsc版本查询。

规范证据为[运行时证据索引]（历史附件已缺失，原路径：`../../results/2026-11-05-linux-code-runtime/evidence-index.json`）中的R3日志、receipt、invocation及源码快照。ARM guest运行时测试记录65,212ms，包含整套功能任务，不是启动延迟。native receipt的elapsed_since_prepare包含准备后的等待时间，同样不能作为性能指标。原始源码、运行时清单、证据摘要均被绑定。

初始失败保留：native验证器的Path.chown与chroot PATH两处启动问题；ARM实际发现OpenSSL默认CA查找路径缺少链接。最终补齐 `/usr/lib/ssl/cert.pem` 和 `certs` 的guest内链接后重验通过。这个修正仅增加数据链接，原构建清单及脚本留在各资产build-history。交叉构建曾生成29个未封存native字节码缓存，经逐项比对确认没有原文件变化后删除；后续构建Python显式使用-B及禁止写缓存。

## 持久语言进程与中断

[Python kernel](../../linux-guest/code-kernels/python.py)和[Node kernel](../../linux-guest/code-kernels/node.cjs)使用专用fd3/4和4字节长度前缀JSON，stdout/stderr保留为真实进程管道。代码/控制帧、临时环境、富结果项数和累计大小有界。它们仍为待接入的语言原型，不能单独作为租户隔离或完整资源监督。

同一R6源码在x64和ARM QEMU通过真实Python、JavaScript及TypeScript进程测试：变量/函数/声明持久、两个进程上下文隔离、stdout/stderr及子进程输出、临时环境恢复、Python富结果与DataFrame HTML、JS显示数据、语法和运行错误、await成功/拒绝、显式新进程重置。CPU死循环与未完成await均实际发送SIGINT，中断后继续读取原变量；每种Node语言连续三轮CPU/await循环通过。

原型失败和修复没有用放宽断言掩盖：Node REPL的运行错误绕过eval回调，增加固定版本domain错误通路；Python默认asyncio首次SIGINT不能终止无await的CPU循环，改为在cell任务内捕获异常并分别处理中断/挂起取消；Node的全局SIGINT监听与REPL/VM watchdog发生冲突，改为仅在同步eval返回且await仍未完成时安装监听，并在终态移除。这里的实现依赖固定Node行为；[固定上游watchdog源码](https://raw.githubusercontent.com/nodejs/node/v22.23.4/src/node_watchdog.cc)及实际二进制内REPL/VM源码作为诊断依据。升级时必须重验。

最终绑定见[R6 native receipt]（历史附件已缺失，原路径：`../../results/2026-11-05-code-kernel-prototype/r6/native-receipt.json`）、[ARM receipt]（历史附件已缺失，原路径：`../../results/2026-11-05-code-kernel-prototype/r6/arm64-receipt.json`）及同目录SHA256SUMS；早期错误的源码/日志分别留档。ARM解释器任务83,179ms、整次QEMU工具计119,906.787ms，均为功能验证耗时。普通SIGINT通过不保证用户修改信号处理、native阻塞等情况能保留状态；正式监督仍必须有界升级为failed，禁止静默重建。

## 工作负载归属原型

[QEMU验证PID1](../../tests/qemu-code-kernel-init/main.go)为每个工作负载创建独立guest内PID namespace，可信监督器为该namespace PID1，解释器为UID10000。实际Python执行fork并setsid创建脱离原进程组的持续后代。QEMU通过三组验证：停止A清理其整个namespace且B的heartbeat继续；一次性命令正常结束清理其脱离进程组的后代且保留B；最后三个namespace的归属进程计数归零。

这只是监督机制原型，尚非正式Rust生产代码。现有普通命令的guest-wide kill(-1)/waitpid(-1)必须迁移，才能和新持久解释器共存；父进程死亡、控制面并发、输出洪泛、取消宽限、VM TTL、warm ready/领取及API到SDK整链路仍需实际实现验收。ARM KVM按用户要求免验；x64最终包cold/warm KVM和完整CI在功能冻结后集中执行。

## 回收与复现

闭包的三个定向测试覆盖guest绝对链接、错误目标ELF架构、真实动态库缺失及符号版本不满足，均通过，已接入verify.sh。两个QEMU验证init的Go构建通过，没有将“无Go测试文件”登记为运行功能通过。完整CI尚未为本阶段新候选执行，原rc70的历史完整CI仍保留。

[清理回执]（历史附件已缺失，原路径：`../../results/2026-11-05-linux-code-runtime/retirement/receipt.json`）记录删除16个精确生成路径，包括8份根目录副本、5份initrd及已用完的Python构建对象/展开源码，共5,713,240,184字节约5.32GiB，按文件块统计5,858,525,184字节。所有小日志、输入快照、构建config/Makefile及失败材料先归档，选定路径无活动进程引用或挂载。普通沙箱删除UID10000生成的npm缓存时权限失败，提升权限后仅恢复原冻结清单；初始计划、错误和恢复回执保留。删除后两个真实资产清单及所有实际文件再次一致。数字是选定文件体积，不是共享磁盘净空闲增量；rc70、回滚及真实输入归档均保留。

```bash
python3 scripts/fetch-linux-code-runtime.py --offline
python3 scripts/build-linux-code-runtime.py --architecture all --verify
python3 scripts/test-linux-code-runtime.py --architecture amd64 \
  --work build/validation/code-runtime-native-new
python3 scripts/test-linux-code-runtime.py --architecture arm64 \
  --work build/validation/code-runtime-arm64-new
python3 scripts/test-code-kernels-qemu.py \
  --work build/validation/code-kernel-arm64-new
```

复现使用新的验证目录。native验证需要已准备的构建镜像；ARM只需项目内内核及QEMU，不联网安装依赖。真实资产不会被验证副本回收脚本删除。
