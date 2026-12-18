# rc49：签名 ROFS 缓存策略与 128MiB Python 功能验证

本轮将固定 Python 科学模板的完整 20 项功能从原 512MiB profile 验证到 128MiB，使用相同 kernel、agent、CPython 与镜像。64MiB 完整科学任务仍超时，整体内存目标、完整性能与生产门禁继续失败或开放。设计和自评审先于实验与实现，见 [ADR-0042](../adr/0042-bounded-osv-rofs-memory-policy.md)和[自评审](../reviews/2026-11-02-rofs-memory-policy.md)。

## 已实现的策略

可选签名字段 `osv_rofs_cache="disabled"` 仅允许 OSv v2 使用，缺省保留原行为，未知值、参数注入形式和 Linux 使用均拒绝。Manager 从验签清单构造 backend，cold/pristine 生成同一固定 `--disable_rofs_cache` 参数；租户不能传任意 kernel 参数。准备池仍按签名摘要分隔，每次领取后销毁，不保留租户解释器状态。

签名 CLI 支持 `-osv-rofs-cache disabled`，测试模板构建脚本支持显式 `OSV_TEMPLATE_TEST_ROFS_CACHE=disabled`。旧验证器仍接受原清单，遇到新字段明确拒绝；当前验证器接受正确新签名，删除策略却不重新签名会失败。不能用旧管理端静默运行新策略。

新候选在 `dist/osv-python-science-rc49-linux-amd64-test/`；原版候选完整摘要准备前后相同。原 kernel/agent/CPython/rootfs 未改，仅更新管理端、SBOM 和签名策略。小页实验 kernel 与源码独立保留在项目 `assets/osv-native/rofs-memory/diagnostics/r2/`，未采纳到生产源码；工作目录 kernel 已重建并再次得到 rc48 同一摘要。

## 本轮验收

| 检查 | 结果 |
|---|---|
| 策略单测与验签 | 默认/disabled、未知值、Linux 边界、删除策略篡改、cold/pristine 启动参数及租户参数不进入 cmdline 通过；初次测试局部变量重名的编译失败保留并修正 |
| 完整 CI | 冻结策略后一次 `verify.sh ci` 退出 0；包含 Go test/vet/race、双 Rust guest、musl/mimalloc、SDK、签名/SBOM 与现有工具测试 |
| ARM64 构建 | 共享 Go 工具 `GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build ./cmd/...` 退出 0；本轮不声称新增 ARM64 OSv 功能或替代 rc46 离线 QEMU 证据 |
| 128MiB 真实 API/warm | 20/20：解释器、NumPy/pandas 导入、固定版本、stdlib、线性代数、CSV/聚合/合并/时间、线程、UTF-8 argv/env/二进制 stdin、路径隔离、stderr/真实非零退出、atexit、None/字符串退出、-V/-m/脚本 CLI、异常、两次新解释器 |
| 实际启动策略 | 在 ready VM 中读取真实 jailer config，核对启动参数与签名字段一致；全部 128MiB 功能任务使用 warm，消费过的 VM 不再留池 |
| 64MiB cold 解释器 | 成功，真实 API 冷路径结果有效 |
| 64MiB 完整科学任务 | 原工作量与 30 秒期限保留，超时/protocol_ok=false；总体 passed=false |
| 旧签名原生模板 | 新管理代码与缺省策略兼容：池 25/25、冷路径 API 33/33，超时/断连/故障恢复与零残留通过 |

科学套件本轮 22 项为 21 项成功、1 项内存目标失败。`functional_memory_mib=128`、`functional_profile_passed=true`，不会写成 `functional_512_passed=true`；64MiB 单独进入最终失败判定。新增只选择测试 profile，未删减原来的任何科学、清理、CLI 或隔离断言。

## 内存因果与未采纳实验

固定提交的 `fs/rofs/rofs_cache.cc` 另有常驻 inode/段缓存，没有接入通用 shrinker；通用 pagecache 的 borrowed-page 包装并不释放它。方案中“页缓存能回收”的说法不能直接用于这层 ROFS 缓存。

同 kernel/镜像/完整工作量的独立 KVM 对照中，缓存启用/关闭的最终阶段用量分别为 122.324/84.973MiB，约少 37.35MiB。该数来自 OSv sysinfo 分配器池，含缓存和诊断 ctypes/json，不是进程 RSS、峰值或最低 RAM。两种 64MiB 路径都超时。原 kernel 关闭缓存后，128MiB 完整任务与阶段探针均成功，随后才接入签名管理路径。

小页原型令普通稀疏 mmap 的计数增量由 32MiB 降至页池现有余量以内；显式 MAP_HUGETLB 和 MADV_HUGEPAGE 仍实际增加 2MiB，清零、数据保持与释放检查通过。但完整科学任务的各阶段用量完全未变，64MiB 也未通过，因此没有将合成测试成功当作本负载优化，生产修改已恢复。

额外 Python 统计显示：pandas 导入后小块分配器当前 27 个 1MiB arena、约 24MiB 活跃小对象，当前 guest 共 23 个线程。这个统计不能解释所有其余内存，也不能据此承诺替换 allocator 就能达到 64MiB；后续继续查只读映射回收、运行时和其他分配。

## I/O 代价

同一 512MiB 完整任务做一对有限观察，读取进程 `/proc/PID/io` 的执行区间增量：

| 策略 | VMM rchar 字节 | read 调用 syscr | 观测任务/控制通道耗时 ms |
|---|---:|---:|---:|
| 缓存启用 | 42,908,349 | 3,295 | 3,355.612 |
| 缓存关闭 | 33,526,093 | 13,059 | 3,600.210 |

两组 read_bytes 均为 0，宿主读取命中缓存；rchar/syscr 包含控制流量，不能等同纯磁盘或纯 guest I/O。读取调用增加，单对耗时也更高，不能宣称普遍加速。这是一对诊断，既不是分位数、统计显著性或吞吐结论，也没有通过原 2/5/10ms 门禁。两组实际 CPU=1 核预算、memory.max=640MiB、swap=0、pids=64 已核对。

## 制品、清理与边界

| 项目 | SHA-256 |
|---|---|
| rc49 签名 manifest | `2d972e0f53619ea9063af3fe93fc659aebf1440945363ad2e8cc387836a8f37b` |
| kernel，与 rc48 相同 | `3144fb53165fdc2af4027cf6bf55a2306341de0fca0b6e62e99efb154ee6e909` |
| rootfs，与 rc48 相同 | `df5c72e54e7c56ad865ee30db4088d6ee8dbfede55f0acbf9e74cebed71d3e52` |
| 新管理 harness | `817e67e46c56d057b7b7394280b6ca244e0b325ce19c225db6b8c9588f789584` |
| 前四轮诊断与退役归档 | `3956dcbc458680634ba802c548d893590bf297178d1c9796602be517b9d86c76` |
| rc49 三份 API 夹具最终归档 | `7364671562140b1c1b1ff9278d29bba78d3cf0c4c5b8363f0084a012af916a20` |
| I/O 夹具最终归档 | `7c0b0b41f8931822e0f6f814ec93940149193ffb22d7be4435c843b73274f08d` |

八份本轮夹具均核对无验证 PID、任务目录、父 cgroup 或临时凭据。服务器 27 个实际模板文件与本地候选逐一相符；归档含原始报告、实际源码/制品摘要。记录与机器可读验收在项目 `results/2026-11-02-osv-rofs-memory/`，生成器在 `build/validation/osv-rofs-memory/`。

Linux rc46 双架构包、实际运行依赖与许可证保留。后续用户要求磁盘清理，已核对删除重复 staging，并无损归档历史 tar；当前包及 rc49 候选摘要未变，1,623 文件/227 ELF 依赖复核通过，见[清理记录](2026-11-02-generated-artifact-cleanup.md)。文档/清理工具只做定向语法、链接、摘要和恢复检查，没有再触发整套 KVM 回归。

64MiB、解释器预初始化、其他语言、全库 SBOM/CVE、正式签名/离线发布、独立安全、长稳、完整启动性能与有效域名 TLS 仍开放。当前 OSv 生产准入仍关闭。
