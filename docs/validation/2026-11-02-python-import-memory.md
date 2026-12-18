# Python 导入阶段内存诊断

驻留与 tracemalloc 诊断在指定 x64 服务器的隔离 KVM 中，以 rc49 的相同内核、agent、科学镜像和 `--disable_rofs_cache` 执行完整科学任务，其输入未修改内核、库版本、断言、解释器清理或原 30 秒期限。这里的 sysinfo、mincore 和 tracemalloc 都是诊断，不能关闭 RSS、64MiB、warm pool 性能或生产门禁。随后发现并修复的块读取问题及字节码组合候选另见 [rc50 验证](2026-11-02-bounded-rofs-rc50.md)。

## VMA 驻留

512MiB、128MiB 两次诊断均完整通过。先对未触及匿名区验证 mincore 为零，再写一页验证仅该页驻留；探针不会因遍历 VMA 而主动提交所有虚拟页。

512MiB 测量如下，单位 MiB，三位小数：

| 阶段 | 分配器使用量 | 匿名 VMA 驻留 | 只读权限文件驻留 | 可写权限文件驻留 | 分配器减 VMA 之和 |
|---|---:|---:|---:|---:|---:|
| interpreter | 20.477 | 6.789 | 3.785 | 1.230 | 8.672 |
| numpy | 33.293 | 11.465 | 6.387 | 1.598 | 13.844 |
| pandas | 84.281 | 31.012 | 13.480 | 2.066 | 37.723 |
| numpy-linalg | 84.281 | 31.012 | 13.777 | 2.070 | 37.422 |
| pandas-workload | 85.281 | 31.012 | 15.012 | 2.070 | 37.188 |
| after-gc | 85.281 | 31.012 | 15.012 | 2.070 | 37.188 |

128MiB 的最终分配器用量为 85.270MiB，只读权限文件和匿名驻留与上表相同。这些数是映射驻留，可能包含重复物理页；只读权限不证明可安全丢弃，RELRO 页可能曾被写入。约 37MiB 的差额也不能全部称作内核堆：OSv 普通 malloc、临时分配后的保留空间等未必逐项呈现在这些 VMA 中。

最终驻留最多的文件依次为 libpython（5,251,072 字节）、NumPy `_multiarray_umath`（1,921,024 字节）、libcrypto（1,499,136 字节）。OpenBLAS 虚拟区较大，但实测文件驻留仅 569,344 字节，不能把其虚拟长度当作最低物理内存。

即使把全部 15.012MiB 的只读权限文件驻留视作上界，仍不足以把约 85MiB 降到 64MiB。因此暂不实施页回收；[ADR-0043](../adr/0043-reclaimable-readonly-osv-mappings.md) 的所有权、COW、TLB、锁序与有界回收约束继续保留。

## Python 活跃分配

512MiB 的 tracemalloc 诊断也完整通过。探针在导入 NumPy/pandas 前开启，after-gc 活跃分配为 36,820,441 字节（约 35.115MiB），此前峰值 47,258,045 字节。追踪元数据本身占 19,460,976 字节，且追踪时分配器用量升到约 111MiB；它不能代替无探针的 85MiB 测量，也不包含 start 前已有的分配。

最大单一 traceback 归属是 importlib 的调用包装帧（25,491,723 字节），这不是已识别的某个库或某类对象。当前一层 traceback 不支持把这部分全部归为字节码、文档字符串或内核分配。既有 27MiB pymalloc arena 统计也仅覆盖 Python 小对象池，不能代表 Python 总用量。

## 字节码实验

按照 [ADR-0044](../adr/0044-checked-source-python-bytecode.md) 和[实施前自评审](../reviews/2026-11-02-python-bytecode.md)，建立独立项目资产 `assets/osv-native/python-3.12-science/candidates/checked-bytecode-r1`。固定 CPython 3.12.16 以 optimize=0 生成 1,111 个 checked-hash pyc，共 25,687,712 字节。保留全部源文件、库版本、文档字符串和断言；原始 1,623 文件闭包与新 2,735 文件闭包均通过完整清单核对，ELF 依赖均为 227 项。

Linux 构建参考的五项原工作负载通过；456 个源码模块的导入禁止 fallback 源码编译后仍通过；同大小、同 mtime 的源码变更使旧缓存失效；`__debug__`、失败断言和 NumPy/pandas 文档保留。额外逐项验证 1,111 个 pyc 与固定编译器重新进行 optimize=0 源码编译的代码对象相同，包括嵌套代码与 guest 文件名；负对照拒绝 optimize=1/2 的代码。仅有合法 source-hash header 不能证明没有剥离断言，此语义核验结果单独保存在 `bytecode-semantic-verification.json`。

实验镜像构建后确认 kernel/agent/wrapper 没有改变，临时构建清单已恢复。Linux 参考不是 OSv 验收，KVM 结论另行记录，当前不采纳为正式模板。

## 证据与清理

原始报告和派生数据在项目 `results/2026-11-02-osv-residency/`：`r6-report.json`、`r7-report.json`、`memory-analysis.json`、`linux-bytecode-reference.log`。实际上传的脚本、payload、jailer 配置、报告与输入哈希保存在 `residency-final-evidence.tar.gz`，SHA256 为 `1dd14d523563045cdb003d92fda70ef0a263adf757c08892d8268fbcf2b5b745`。本地已校验压缩包哈希和两份 fixture 审计；没有存入认证材料或私钥。确认无进程、无 cgroup、输入和报告均匹配归档后，已删除 r6/r7 的服务器测试目录；正式输入与归档继续保留，退役结果记录在 `fixture-retirement.json`。

输入 kernel SHA256 为 `3144fb53165fdc2af4027cf6bf55a2306341de0fca0b6e62e99efb154ee6e909`，原科学镜像为 `df5c72e54e7c56ad865ee30db4088d6ee8dbfede55f0acbf9e74cebed71d3e52`。128MiB 功能已通过的结论仍以 [rc49 的完整 API 验证](2026-11-02-rofs-memory-rc49.md)为准；完整 64MiB 科学任务仍未通过，其他语言及全量生产验收仍开放。
