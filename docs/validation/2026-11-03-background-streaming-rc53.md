# rc53：后台命令、实时输出与取消后会话复用

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0051](../adr/0051-background-commands-and-streaming-output.md)完成 Linux session 的后台句柄、真实 SSE 输出、游标重连、列举/等待/取消和有界历史。双架构离线包、一次完整本地 CI、ARM64 无网卡 QEMU 与指定 x64 服务器 KVM 验收通过。继续执行用户“功能优先、基本安全保留”的 [ADR-0049](../adr/0049-functional-delivery-and-baseline-security.md)，未扩展全面 CVE 或独立安全审计。

## 行为与边界

新 API 与 SDK 用法见[生产手册](../PRODUCTION.zh-CN.md)、[Python](../../sdk/python/README.md)与 [Node/TS](../../sdk/node/README.md)。命令由 launcher 的 Session 持有，后台工作不依赖某个 SSE 观察者；观察断连可以重连。显式 kill 的布尔值表示首次接受取消请求，随后 wait 等待 guest 完成进程回收及可信终态；确认后原 workspace 可继续使用。会话关闭、TTL 或失去 API/launcher owner 仍销毁 VM。

每个会话执行一条命令，期间其他执行和文件操作返回 busy，观察与取消可用。事件含连续序号和 stdout/stderr 原始字节；序号表示采集顺序，不声称还原两个独立管道的跨流写入时序。事件最多 256 条，字节遵循既有输出预算且不超过 64 KiB，超限明确截断并继续排管道；旧最终 stdout/stderr 保持 UTF-8 文本语义。最近 32 条命令可查询，完成的最旧记录自动淘汰，每页最多 64 条数据事件。

原同步命令接口保留，原生 SDK 增加 start/list/connect、events、wait 和 kill。OSv 原生输出流、env/cwd、交互 stdin、E2B commands 适配仍待后续实现，不能将本批原生句柄计入完整 E2B 兼容。

## 实际证据

- [完整本地 CI]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/ci.log`）通过 Go test/vet/race、Rust test/clippy、Python/Node SDK、协议与静态构建。guest 30 项通过、1 项特权挂载留给 QEMU。新增四项以实际子进程验证退出前二进制输出、分段取消、已预读取消/静默断连、洪泛排空与截断。Go 定向覆盖帧序号/命令/nonce/字节校验、实际取消帧、分页、重复取消、HTTP/SSE 与租户边界。
- 自评审发现 HTTP 观察取消会触发旧 launcher exchange 的控制连接关闭，现只读观察以独立短时限完成 RPC；[定向 race 回归]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/go-stream-targeted.log`）验证请求取消时控制连接继续可用。guest 将请求读取器预读的控制字节传给执行器，取消不会因同一批收到请求与 cancel 而丢失。
- [ARM64 QEMU 回执]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/arm64-qemu-receipt.json`）和[完整日志]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/arm64-qemu-full.log`）：真实 arm64 包验签、安装、包内工具、guest/池/会话/allocator 检查 **31 组通过**，含四项实时执行测试。首轮测试夹具复制了没有执行位的 BusyBox，保留[原失败]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/arm64-qemu-initial-failure-full.log`）；仅修正 QEMU staging 的 chmod 后以同一包复验通过，未弱化断言或重建应用。ARM64 KVM 按用户范围免验。
- [x64 KVM 回执]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/kvm/kvm-receipt.json`）：两套独立 PrivateNetwork 夹具完成 warm pool **29/29**、API **28/28**、公开 session **26/26** 及安装包内 Python/Node **v6** SDK。两语言均实际验证输出早于退出、关闭观察器后命令仍运行、重新连接与游标重放、单执行限制、取消后子进程消失及会话/文件复用、退出 7、guest 超时、洪泛上限、跨租户 404、33 次新命令后历史仍为 32、旧句柄 404、重复观察不重复执行，以及活动命令随会话关闭。Python 记录 22 项断言；Node 记录 55 项，其中将 33 条历史命令逐条计数，两个数字不用于兼容计分。
- [额外 warm 流式路径]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/warm-stream/results/warm-stream.json`） **5/5**：实际领取预启动 VM，pristine nonce 绑定的实时输出、取消确认、同会话新命令及文件操作通过。这个补充只覆盖新路径，未重复整套 29 项池回归。

三套夹具安装后每套 **37 个文件**均与本地载荷逐项摘要相同。[来源绑定]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/source-binding-final.json`）记录 189 份源码/测试/脚本；原冻结快照保留，唯一后续修正为 QEMU shell 执行位，实际发布载荷字节不变。两个实际 KVM 归档摘要：

- 主验收：`4c5fbc898cdfe08b636f3496241c95cea71291347147fd094eece0639af1e631`。
- warm 流式补充：`97fcbb2bfe687fc37833d5102edf1a35049a939d3b5e85b838f09846e92ae622`。

## 离线交付与剩余范围

双架构测试签名包均验签通过，实际依赖、静态 mimalloc、许可证与 guest 制品保留在项目 assets；目标安装运行不从 `/tmp` 查找库、不联网下载依赖。

- `dist/osv-sandbox-2026.11.03-rc53-linux-amd64.test-signed.tar`：`9699b418580a88f9252741c7f8c191945e5858e684642314ab6519edb37a1365`。
- `dist/osv-sandbox-2026.11.03-rc53-linux-arm64.test-signed.tar`：`e158855a07c808471a5500de962095c0e9893e6a83b37ec50312361c4c10f0e9`。

对应独立安装器为 `dist/osv-offline-release-rc53-linux-amd64` 与 `dist/osv-offline-release-rc53-linux-arm64`，配测试公钥使用。它们及签名包保留，重复 staging/上传归档与 QEMU 临时镜像在核验后删除。

[固定 E2B 审计]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/e2b-matrix.json`）仍为 **12/34**，证据更新为同 rc53 包，旧 rc52 报告与索引保留；28 项目标未达到。[启动门禁]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/startup-gates.json`）仍 target_met=false。本批验证功能，没有把短任务或 QEMU 结果计成 1–2ms warm 启动通过；正式签名、生产宿主、用户延后的域名证书以及其余原矩阵缺口继续跟踪。OSv kernel/科学模板无变动，没有重复其完整昂贵矩阵。

[最终验收回执]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/acceptance.json`）汇总精确摘要；[三套服务器夹具退役核验]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/server-final-cleanup.json`）确认 unit、VM UID 进程、任务、cgroup 与临时凭据均无残留，实际安装文件逐项一致后删除约 519.3MiB 可重装副本，保留结果与审计。[本地清理]（历史附件已缺失，原路径：`../../results/2026-11-03-background-streaming/local-cleanup.json`）删除约 142.8MiB 项目重复 staging/上传归档及临时 QEMU 镜像，保留实际依赖、签名包和对应安装器。验收调用源保存在结果目录 validation-source，后续可按独立新夹具路径重现同类检查。
