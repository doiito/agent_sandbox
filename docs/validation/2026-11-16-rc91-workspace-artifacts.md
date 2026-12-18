# rc91 Workspace 归档候选验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

状态：双架构离线包、完整 CI、x64 非 root 本地安装及四类真实 KVM 归档夹具通过；完整 ARM 分母、原基础 KVM 与新启动门禁仍在验收。当前是测试签名候选，FILE-02 和原始 40 项目标尚未关闭。

对应 [ADR-0122](../adr/0122-bounded-workspace-artifacts.md)、[设计](../design/WORKSPACE-ARTIFACTS.zh-CN.md)与[前一接入阶段](2026-11-16-workspace-artifacts-api.md)。OSv 只读输入仍使用已验收的 rc90 v7 镜像，本候选保留该能力；归档只属于新签名的 Linux v8 基础和 code 模板。

## 发布构建

[候选 r3 回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/candidate-r3/receipt.json`）记录完整 CI、冻结输入、双架构签名、SDK/BOM/契约一致性与六个实际链接 Go 模块。基础镜像与 code 子模板都签名 `workspace-artifacts-v1`，新 guest 使用项目内 secure mimalloc musl 构建。补齐了离线脚本向 code staging 透传 `--artifacts` 的构建遗漏。Rust 连接处理器以结构体传递四类服务，Clippy 全目标检查通过。

| 架构 | 包内文件 | 包 SHA256 |
| --- | --- | --- |
| amd64 | 91 | `b279e3b6f231b41dbcb68c8953f3f94b958b4abf5c34d1b696856dea52a32032` |
| arm64 | 75 | `1d8577c544dd68cb306288e3bc97e5ac2cd1a134f199d18ad29fb71fdad8d70f` |

[x64 本地验收]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/rc91-installed-amd64-r1/receipt.json`）按 0077 umask 安装，核对全部文件，并由 UID/GID 65534 执行实际 API 与独立 grpcio 客户端检查。48 项描述符、REST HTTP/1.1 与 HTTP/2、mTLS、错误映射及退出清理通过。此项使用受控 launcher 响应，真实 VM 联调单独列在下节。

第一次 CI 失败于旧测试写死启动门禁必须未通过，现以隔离夹具覆盖两种门禁状态。第二次失败于 Rust 的空表达式及参数数量警告；修复后重建双架构 source-bound 镜像，第三次完整 CI 通过。前两次日志与冻结输入保留，没有把失败重写成成功。

## 真实 KVM 归档

[独立回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/kvm-artifacts-r3/verified-analysis.json`）绑定指定服务器上的同一 amd64 包，job 为 `rc91-artifacts-r3`，InvocationID 为 `a3736342ad434c258344724d44bb5481`。四类夹具为 shell cold/warm 与 code cold/warm，共 8 个不同会话。每类包含 36 项主检查、6 项 Node 检查及 9 项原生 gRPC 检查；子检查与主流程有关联，不将三者之和宣称为独立场景数。

所有导出走实际 Go → vsock → Rust → workspace。已检查 Unicode/二进制、大于 512 KiB 的多块下载、块与整体 SHA256、tar 清单/安全元数据、确定性、缓存不受随后源修改影响、单文件与空目录、两项缓存额度、EOF/越界、错租户、链接/FIFO/保留名拒绝，以及包含 tar 开销的 32 MiB 上限。安装包内 Python/Node、现代与旧版 MCP、三项 typed gRPC 均参与；删除、关闭及 TTL 后不可读取。

完成后另行检查四个根目录的服务 PID、cgroup、运行目录、完整宿主进程引用与 owner 锁，确认安装副本、TLS 和 token 已按既有规则移除。全部结果与落地配置保留在回执所列证据中。本批使用 96 MiB scratch，以容纳 32 MiB 边界源文件；归档额度仍为 32 MiB。此项是功能验收，不作为启动性能样本。

## 夹具修正与范围

KVM 第一次夹具的 scratch 为 32 MiB，尚未调用导出就无法写入边界源文件；第二次容量设置被后续默认值覆盖，实际仍为 32 MiB。第三次在生效位置调整，回收后独立读取落地配置确认 96 MiB。前两次 job、InvocationID、失败日志及清理证据保留，各次使用新任务和新根目录，没有重放同一工作。

ARM 第一次增加的宿主归档边界用例耗尽原有 32 MiB ext4 测试盘；第二次为宿主另挂 192 MiB tmpfs 后，该用例通过，但 guest 的同尺寸改写用例遇到 tmpfs 时间戳粒度限制。第三次保持 guest 测试使用生产的 ext4，全部 VM 内测试通过；汇总器仍拒绝验收，因为旧 inference 探针只识别 v7，跳过了 v8 包，缺少原分母中的一组。第四次补齐 v8 签名/BOM 探针并保留原 62 + 新 3 = 65 组分母，验收结果以对应回执为准。

文件变化检查比较 inode、size、mtime/ctime 和最终目录集合；它不是原子快照，同一时间戳粒度内、保持元数据的改写不保证被发现。返回的实际归档字节由块与完整摘要覆盖，不能把此检查称为强一致文件系统快照。

这些夹具修正没有改变候选包字节。源码、依赖、实际镜像仍位于项目目录，只有验证 scratch 使用 `/tmp`。[重复测试程序清理]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/cleanup-duplicates.json`）与[失败镜像无损压缩]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/cleanup-r2/receipt.json`）分别释放 103,473,152 和 51,208,192 分配字节；均核对宿主无引用，保留需要的程序、证据或可恢复压缩件。

## 剩余验收

原 15 套 KVM/516 项、44 项原生 gRPC 和两项 OSv 只读输入夹具保留原分母，对当前包重验；ARM 实包须满足完整 65 组。之后完成受影响池管理与四路线启动验收，warm 规格保持 p50≤5 ms、p95≤9 ms、p99≤13 ms。rc90 原性能只保留历史含义，本阶段不宣称已发布或已证明 mimalloc 的整体性能收益。K8s、ARM KVM 与过期域名 TLS 继续遵循用户已作出的延期决定。
