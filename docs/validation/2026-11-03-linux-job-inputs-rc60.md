# rc60：Linux 一次性任务的环境、工作目录和固定 stdin

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0055](../adr/0055-linux-one-shot-job-execution-inputs.md)补齐 Linux job 的 environment/cwd/二进制固定 stdin，覆盖冷启动与实际 pristine warm 领取。继续[功能优先、基本安全](../adr/0049-functional-delivery-and-baseline-security.md)，不恢复全面 CVE 深审；OSv 执行协议和特性准入未改，没有重跑其完整昂贵矩阵。

## 行为

`/v1/jobs` 和签名模板 `/v2/jobs` 使用同一执行字段。环境最多32项/8KiB，名称64字节、值1KiB；清空继承环境后添加默认PATH/HOME/LANG和本次变量。cwd 为 guest 绝对路径、最多1024字节，child降权后chdir，不存在/无权限返回明确guest错误，不建目录或回退。默认/workspace。OSv仍要求原签名特性并拒绝保留前缀和cwd，其他后端不静默忽略这些字段。

固定stdin最多16KiB，API为base64、SDK为bytes/Uint8Array；省略使用/dev/null，显式空输入关闭管道产生EOF。父端非阻塞推进，和stdout/stderr、deadline及回收共用监督循环，写完即关闭；程序可忽略输入，成功不代表消费了全部数据。该接口不增加交互输入或自动重试。租户载荷在warm领取/绑定后传输，不进入预启动规格、内核命令行或宿主环境。

双原生 SDK 新增 cwd，并保留实际 `startup_mode/startupMode`；服务端未报告时不伪造cold默认值。使用见[Python](../../sdk/python/README.md)及[Node/TS](../../sdk/node/README.md)。交互输入仍由既有session后台接口提供。

## 验证

- [完整CI]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/ci.log`）通过：Go test/vet/race、Rust test/clippy、静态编译、协议与固定矩阵检查；Python33项、Node19个具名用例和固定TypeScript声明检查。Go真实Unix/vsock交换验证冷/warm字段、绑定和nil/空/binary往返；Rust新增4项，使用实际4KiB管道、16KiB二进制、先输出后读、EOF/提前关闭及不读输入时的期限回收。guest共37项通过、1项特权挂载由QEMU补验。
- [ARM64无网卡QEMU]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/arm64-qemu-receipt.json`） **33组通过**，含实际签名包验签/安装、包内SDK/mkfs、guest/allocator及新增固定stdin组；Go新冷/warm协议测试进入transport组。ARM64 KVM按用户范围免验。
- [x64同包主回执]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/kvm/kvm-receipt.json`）：job/API28、session26、原包内双SDK v8与双语言生命周期各26项通过。独立warm pool29项在首轮同包已通过，续跑严格核对原归档、报告字节与41个安装文件后复用，未为纯夹具修正重复池故障全套。
- 新输入专项 **Python/Node × cold/warm，四组各23项**通过，共48次真实job执行。验证实际UID10000、只读/input中的cwd、Unicode/引号环境、真实16KiB二进制SHA-256、64KiB先输出后读、空/省略EOF、程序提前关输入退出7、不读输入的timeout、cwd缺失/权限拒绝、下一任务环境复位、v1/v2、SDK/API超限与无效输入拒绝及后续配额可用。warm逐次断言实际模式，不能接受cold回退。
- [warm会话补验]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/warm-stream/results/warm-stream.json`） **13项通过**，确认共用guest监督循环仍支持实时输出、取消/复用、Bash/PID/env/cwd、交互输入/EOF及跨旧期限续期/缩短到期。

共享[host检查器](../../scripts/check-job-input-pool-state.py)区分active任务和合法idle池：cold要求零实例/目录/cgroup；warm核对active=0、ready且无租户/请求的lease、PID代次/UID/cgroup、physical/profile账本及每台guest实际pristine ping。本次两语言各观察3台合法idle VM，未把它们误称为泄漏或零物理实例。最终停机再核对全部VM退出。

## 失败记录与来源

rc59首次完整CI发现30ms测试错误假设child一定先输出，改为先poll确认真实输出再启动测量期限；保持真实背压、stdout和快速终止断言。[拒绝记录]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc59-rejection.json`）保留。该修正仅在测试，两架构rc59/rc60发布agent实际哈希分别相同。

rc60首轮Python探针误将16KiB变量覆盖为短数据，所谓超限没有超限；第二轮错误要求warm的job-*目录全部为空。两份探针整体判失败，均未计验收通过；[自评审](../reviews/2026-11-03-linux-job-inputs.md)保留原因。仅修验收数据和池归属检查，在新warm3夹具验证；运行源码、SDK和签名包未改，不重复已通过的CI/QEMU/池专项。

[原冻结]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/source-binding.json`）为236份文件；[最终绑定]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/final-source-binding.json`）为237份，增加一个host检查器并明确双语言探针的差异，见[harness修订]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/harness-revision.json`）。主归档SHA-256 `9165cb8d2f70cf3717afc752de70c042f11ec28f5a7d2c85b86ba5d23d519d50`，warm补充 `13542a592ffcd4799fa90d76cd27a2964a1d393e432fddd7549d99215bd4892a`。

## 交付与剩余工作

- x64：`dist/osv-sandbox-2026.11.03-rc60-linux-amd64.test-signed.tar`，SHA-256 `76b0ea4f0a7d0afb84deb6fcdf8f1b1e1b106536acd8dd5805e70cd8fb56060d`。
- aarch64：`dist/osv-sandbox-2026.11.03-rc60-linux-arm64.test-signed.tar`，SHA-256 `84b4d1cdae1198371fcca384fef7fd4347b0f9db5372041723b2c45c05974b00`。

对应独立安装器 `dist/osv-offline-release-rc60-linux-{amd64,arm64}`，与项目测试公钥配对。每包41文件；新guest/rootfs、mimalloc库/来源、Bash和构建依赖均在项目。新stdin模块纳入musl来源校验；不新增目标机下载或运行依赖，不宣称mimalloc带来未经实测的整体性能收益。

[固定E2B审计]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/e2b-matrix.json`）仍 **22/34**，本轮44份报告全部重新绑定rc60，旧rc58索引保留；目标28项仍差6项。[启动性能门禁]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/startup-gates.json`）仍target_met=false。本批不关闭完整功能/生产目标；OSv cwd/流式、自定义用户/PTY、运行时/MCP/网络/观测及正式发布等继续跟踪，域名证书仍按用户要求延后。

[服务器清理]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/server-final-cleanup.json`）与[本地清理]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/local-cleanup.json`）记录已退役副本和重复staging/QEMU镜像的删除；实际rc60依赖、最终包、安装器、回滚版本与失败证据保留。[汇总回执]（历史附件已缺失，原路径：`../../results/2026-11-03-linux-job-inputs/rc60/acceptance.json`）绑定完整摘要。

本批服务器回收1,024,663,552字节，本地回收563,879,936字节，合计约1.48GiB。六套成功/失败夹具均核对41文件、unit/VM身份/任务cgroup与凭据退役；删除无用途scratch模板。rc59未发布构建只保留来源/元数据/失败证据，实际rc60 guest/rootfs、最终包与安装器、rc58回滚候选继续保留。
