# rc88 当前签名池场景阶段验收

2026-11-13，依据[ADR0118](../adr/0118-current-signed-pool-scenarios.md)及[实施前自评审](../reviews/2026-11-13-current-signed-pool-scenarios.md)。本批复用rc88原包，SHA-256 `02a44b5ff246f31234a2801dcae9d6e14231a7eeda523d12c2b50c9b0b49bcef`，1243项程序输入逐项未变。只运行定向验证，不重复完整CI、ARM QEMU或指定机原15套。

## 已独立核对的成功子场景

`results/2026-11-13-rc88-signed-pool-scenarios/verified-analysis.json`绑定原worker/business归档、规范化计划SHA、InvocationID、冻结的夹具源码及90项原包载荷前后检查。r1至r3父任务均保留失败；r1、r2只登记各自完整通过的子夹具，r4整项成功。

| 场景 | 实际结果 | 原任务 |
| --- | --- | --- |
| 同profile池空，on_miss=reject | 两个原warm VM被租户A持有，ready/booting均0；active/instances=2、可用身份2，全局及租户上限4。B单次请求429 busy，无B领取，原A任务继续完成 | r1，InvocationID `16c99a01cff54e1d8e714e16281425b1` |
| 同profile池空，on_miss=cold | 同样证明容量余量及供给为空；B任务 `75b0e9d8092336066784757c` 由新VM `9f9621ca7be3c68860684c6c` cold执行成功，唯一created/claimed匹配empty及同profile | 同一r1 |
| A→B签名镜像重启激活 | 两个派生镜像分别执行A/B标记；旧active/idle/booting进程代次回收，旧session不复活，旧摘要409 template_mismatch且无新领取。B任务 `3b063028e19a8fdbd578296e` 从新ready VM `285a1d40d67840017d78c5e2` warm执行 | r2，InvocationID `144c24ccca744b57a09818013393013f` |
| 已加载签名真实到期 | 新请求503、idle VM因template_invalid退休；原warm任务跨过真实到期成功完成，最后active/instances均0 | r4，InvocationID `68d2936686c745e8be810e7b7af17faf` |

两种池空控制窗口分别2.027及2.336秒，均在下一补池token之前；没有用quota满或profile mismatch代替池空。宽口径request_elapsed_ns还包含后续观察和持有者命令，不是精确HTTP时延或正式性能样本。

A/B镜像从原64MiB guest复制并离线写入不同`/etc/osv-pool-generation`，各自SBOM、镜像SHA和实际Ed25519签名覆盖新字节；原包及依赖保持不变。标记响应由冻结成功脚本断言，未单独存储原始A/B响应，分析收据明确记录这一证据边界。激活方式是stop/config-replace/start，不宣称热轮换或不断流。

r4首次准入时签名剩余195.862秒，请求超时216000ms，保持原job协议与配置300000ms上限。同一已加载摘要`cd731da3377b446b5fb3834af33f404a4af0989fe8aa42b99cc027609489906d`于2026-11-14T00:27:21Z到期；原VM `d620a52b594804ce61396879`的任务`aedc60cc849515b0e0618450`在00:27:26.265733838Z完成，stdout证明先准入后完成。到期后另一租户单次请求503；一个已知idle VM按template_invalid回收，审计无到期后的pool.claimed，最终active/instances为0。没有调系统时钟或替换已加载文件。

## 失败与尚未完成项

r1轮换未等待A的idle补齐，前置条件失败；r2只补轮换与到期，没有重跑两个池空用例。r2到期请求约445秒，超过当前Linux job准备协议300秒上限，审计仅有admitted后unavailable，没有claimed。它不是实际到期拒绝证据。

r3只补到期，增加11项守卫检查，约束45至270秒剩余窗口、跨期结果余量及job/config双重300秒上限。但4分钟签名于12:11:22Z过期，任务到12:19:44Z才启动，终态仍失败，InvocationID `8bd14f45fe3c4788b813d6f27fc62578`。原终态确认输入未变；完整业务归档及独立清理复查已于2026-11-14取回并核对。原日志确认首次加载前的窗口守卫失败，继而未创建launcher锁时清理助手又要求锁存在；两层错误均保留。不得将r3算为真实到期通过。

r1三个、r2两个及r3一个创建过的夹具均已独立核对：服务PID为0、无run/job或cgroup残留、凭证移除、进程引用为0；重复安装件经SHA与无引用核对后清理，唯一归档和项目实际依赖保留。r3原worker内检查626个进程、事后只读复查624个进程，均无引用；其失败终态不变，补充核对见`verified-supplement-analysis.json`。

r4成功后也完成相同独立清理核对，原90项载荷前后未变；其安装及派生资产重复件经SHA和无引用检查后移除。四个原任务均只执行一次，导出/SSH观察失败不导致业务重放。

## 当前门禁

warm规格为 **p50≤5ms、p95≤9ms、p99≤13ms**；机器契约、检查器及当前说明一致，11项门禁测试通过。原始历史样本及失败判定保留。

当前Linux三个专项已补齐；当前OSv原25项池验收、原18场景完整登记及rc88四必要路线正式性能继续开放。本批不是性能证据或发布完成；K8s仍暂缓，ARM只按既定编译与QEMU功能验收，不新增ARM KVM门槛。
