# OSv 管道元数据与显式退出：rc48 验证

本轮修复 Python 初始化与 `sys.exit` 结果回传，保留 CPython 正常初始化、finalization 和每任务销毁 VM。512MiB 下全部 20 项真实 Python 功能用例通过；64MiB 下相同完整科学任务超时，整体内存目标仍失败。该结果不关闭 OSV-02、完整启动性能或生产门禁。

## 修改与证据

[ADR-0040](../adr/0040-osv-pipe-stat-metadata.md)为匿名 pipe 补齐不可变共享 stat 元数据、饱和 inode 和创建失败的 RAII，修正 isatty 的 ENOTTY/EBADF 约定。原内核有效管道的读写与 fcntl 正常，但 fstat 返回 EBADF；相同 32 项模块/rootfs/VMM 只替换 kernel 后全部通过。pipe_buffer、读写热路径与 socketpair 未改。Linux 参考初版两个 IO 更新时间断言不成立，实施前据实证修正，失败原件保留。

[ADR-0041](../adr/0041-osv-task-exit-result-bridge.md)增加一次注册的版本化内核 exit 通知；agent 对 main 返回和后台线程 exit 竞争同一个完成权。只有赢家清理捕获、发送绑定 ID/nonce 的真实结果和等待 ACK，之后关闭 VM。回调上下文保持有效到 VM 销毁，ACK 与完成等待受任务期限约束。显式退出不额外 flush C FILE，避免破坏 `_Exit`；正常 main 返回保持原刷新行为。OSv 既有 C atexit 空实现仍不是完整 POSIX exit 兼容。

CPython 3.12.16、NumPy 2.5.4、pandas 3.1.0 和 Python 共享入口未改。入口摘要仍为 `07058411d60ca8ebeb14d9c6bb655f818f357c209ce75eb5ddc51bc713de2eff`。项目内 1,623 文件/227 ELF 依赖闭包再次核验成功；没有把真实运行依赖放在 /tmp。

| 检查 | 结果与范围 |
|---|---|
| pipe 原生探针 | 修订后 32/32；旧内核对同一探针保留预期失败 |
| 注册与一次完成 | 16 个注册竞争者、32,768 次通知、32 个完成竞争者；版本/重复/发布/重入通过；ASan/UBSan 通过 |
| 原生 KVM | 首轮退出 12/12；随后原 37 项协议加退出 12 项共 49/49，截断/stdin/非法帧/显式退出/后台竞争/缺 ACK/断连通过 |
| 签名原生模板 | 共用 pristine 池 25/25、跨进程冷路径 API 33/33；含超时、断连、故障恢复与清理 |
| Python 512MiB | 20/20：解释器、独立 NumPy/pandas 导入、版本、stdlib、线性代数、pandas CSV/聚合/合并/时间、线程、UTF-8 argv/env/二进制 stdin、路径隔离、stderr/exit(7)、atexit、None/字符串退出、-V/-m/文件 CLI、异常、两次全新解释器 |
| Python 64MiB | 完整版本+NumPy 线性代数+pandas workload 在 30 秒期限内未完成；cold 路径、protocol_ok=false；总体 passed=false |
| 完整本地 CI | `verify.sh ci` 退出 0；Go test/vet/race、Rust test/clippy/musl、SDK、签名/SBOM、闭包、协议、原子状态和静态 mimalloc 检查通过 |

64MiB 用例仍保留完整工作量和三个成功标记要求。测试先收集结果，再分别计算 `functional_512_passed`、`memory_64_target_passed` 和整体 `passed`，不以功能通过替代内存目标。额外内存探针属于诊断，不替代这条失败记录。

## 内存阶段诊断

同一签名候选的独立诊断通过 OSv 导出的 sysinfo 查询分配器 total/free，在固定 x64 布局下计算已用字节。该值包含内核分配器管理的缓存与映射，不是进程 RSS、峰值或最低可运行 RAM；诊断自身还导入 ctypes/json。不能据此把 128MiB、64MiB 或其他配置标为通过。

| 512MiB VM 内的阶段 | 分配器已用 MiB |
|---|---:|
| 解释器与 ctypes/json | 24.953 |
| NumPy 导入后 | 45.379 |
| pandas 导入后 | 119.902 |
| NumPy 线性代数后 | 120.676 |
| pandas 完整 workload 后 | 123.348 |
| 显式 gc.collect 后 | 123.348 |

另外分别验证：64MiB 的解释器、NumPy 单独导入成功；pandas 单独导入在既有 30 秒期限内未完成；128MiB 完整科学任务也超时。结合上述阶段增量，内存压力是后续排查方向，尚未证明全部超时都由某一具体分配、缓存或回收缺陷造成，也没有宣称修改 allocator 就能解决。正式 64MiB 完整 workload 和固定库版本均保留。

首轮探针的多行 argv 被现有参数控制字符规则拒绝，HTTP 400，没有执行 guest 代码；测试工具随后因假定请求已领取 VM 而报告错误的退役断言。原报告保留。复验只把同一诊断 Python 源码编码为单行 exec 字符串，未放宽服务端输入规则；工具的 VM 消耗断言改为只针对已接受的 HTTP 200 请求。诊断报告始终 passed=false/production_validated=false，另用 measurement_complete 表示采样完成。

两份内存诊断夹具均核对退役，实际 kernel/rootfs 再次与签名清单及本地候选匹配。原始结果及清理归档 SHA-256：`95178856ab8d96c3d3560be7a2ce3cde70750bdf645f9bcfe3fa9a5fb80b629e`。阶段统计和采样边界见项目 `results/2026-11-01-osv-pipe-stat/science-memory-summary.json`。

## 保留的失败与测试工具修订

- rc47 只修管道时，前 10 项真实 warm Python 任务通过；第 11 项 sys.exit(7) 导致关机/EOF。新退出桥解决了回传缺失，没有修改 Python 用户代码或跳过 Py_FinalizeEx。
- rc48 首轮已正确返回 stdout/stderr、runner_status=0 和 exit_code=7，但旧工具错误要求状态 `failed`。既有 API 实现、单测和 warm 回归明确规定非零 guest 退出为 `guest_error`。修订工具同时加强宿主/guest 退出码、ok、身份与超时核对，新增 7 组正反例；复验使用同一候选，原判负报告不覆盖。
- 原生 pipe 首版控制器错误要求 VMM exit=0。固定 OSv 的无 ACPI 关机使用 reset/triple fault，Firecracker no-API 可报告特定 Shutdown(GenericError)/1。完整探针和有序关机后的该路径允许；任意 code 1、缺结果、内核 fault 仍拒绝。原报告与同一串口的离线复核分开保存。
- ASan/UBSan 的 pipe 首轮受 ptrace/LeakSanitizer 环境限制失败；原程序沙箱外复验通过，未关闭检测。退出桥 sanitizer 也通过。

## 候选与可复核输入

所有新候选用独立名称，clone 后先解除变化文件的硬链接再写入；前版完整摘要在准备前后逐一核对不变。签名为现有测试密钥，不是正式发布签名。

| 制品 | SHA-256 |
|---|---|
| rc48 kernel，两种模板相同 | `3144fb53165fdc2af4027cf6bf55a2306341de0fca0b6e62e99efb154ee6e909` |
| rc48 agent，两种模板相同 | `b004586e13edd4094be0eda428a724b31d81748fab381d44d6c58d28c7c9e53c` |
| Python rootfs | `df5c72e54e7c56ad865ee30db4088d6ee8dbfede55f0acbf9e74cebed71d3e52` |
| Python 签名 manifest | `b11d96539ef769a577f048b017b609b4c704f87fbbaa0eefa274c5b78eb7a606` |
| 原生 rootfs | `111ed14bcb0c50b7fc03edfdd228a9241a7f06a8a19e6525b9de9ffdb11051d1` |
| 原生签名 manifest | `8dac1aeb73d0233a2b545f36c59a955802b84c4a07db6a0c4f1b543148de1024` |
| 前五份诊断夹具最终证据归档 | `58d9bf5cdc6281541dbdec1da6338a6623564cc181cb372d156289545a677e9c` |
| rc48 五份夹具最终证据归档 | `701824500244fefaad6d2963a23855a00d64bc4afb6f522d5bfafadd2011daaf` |

两组共十份夹具的验证 UID 无存活进程、run 目录无活动任务、父 cgroup 已删除，临时 TLS/auth 已删除。最终归档保留原始结果、实际文件及脚本摘要；冷路径夹具按原工具删除，报告中分别确认 fixture/cgroup 均不存在。

完整候选分别在 `dist/osv-python-science-rc48-linux-amd64-test/` 与 `dist/osv-native-template-pool-rc48-linux-amd64-test/`。真实库、内核和镜像位于 `assets/osv-native/`，生成器在 `build/validation/osv-pipe-stat/`，原始报告/CI/清理记录在 `results/2026-11-01-osv-pipe-stat/`。Python 报告绑定实际测试脚本摘要；仅调整测试工具不会修改运行时或重新构建库。

## 仍开放的门禁

64MiB、全库 SBOM/许可证/CVE、其他语言和 ARM64 OSv 模板、正式密钥/离线发布、长稳/独立安全与域名 TLS 仍开放。当前 warm 池预启动 agent，Python 初始化仍在领取之后；没有宣称解释器初始化已摊销或 2/5/10ms 性能目标已达成。

Linux musl allocator 与 rc46 双架构离线包未变化，保留其本地/ARM64 QEMU/x64 KVM 证据，不把它们登记为新 OSv 语言模板验证。mimalloc 的混合/跨线程微基准改善及小块回退结论不变，未宣称普遍加速。
