# rc50：有界 ROFS 读取与科学模板字节码

本候选修复无缓存 ROFS 大读取与固定 Firecracker 块描述符布局的不兼容，并保留源码语义地预编译科学模板。完整 64MiB 科学任务、其他语言、全库 SBOM/CVE、正式签名与生产基线是独立门禁，本报告不将它们视为完成。

## 发现与复现

旧内核 `3144fb…6e909` 的字节码实验在 128MiB 通过 20 项完整 API 功能，但 64MiB 返回 pandas 导入 `SyntaxError: source code string cannot contain null bytes`，同时有 Firecracker `InvalidDataLength`。这不是已证明的 Python MemoryError。最初 wire 工具在发现异常退出码时丢弃捕获内容，现已在校验 frame 身份及长度后保留有界失败内容，测试结果仍为失败，原始报告没有覆盖。

固定 [Firecracker v1.16.1 解析器](https://github.com/firecracker-microvm/firecracker/blob/v1.16.1/src/vmm/src/devices/virtio/block/virtio/request.rs) 取一个数据描述符及随后的状态描述符；OSv 的普通 malloc 在大请求或碎片化时可改用 VMA，既有 virt_to_phys 正确地逐页产生 SG，而无缓存 ROFS 未限制请求或保证物理连续。块请求状态又预设为成功。代码审阅支持这一不兼容路径；不能倒退 virt_to_phys 的正确性修复来掩盖它。

独立测试不导入 pandas：在 128MiB guest 对固定 libpython 执行 `pread(2096640, 0)` 并核对 SHA256。旧内核的 cached 路径通过、uncached 路径超时；新内核两个路径都通过，结果均为 `41b380b71debf1c667c0c5fbe4e329e3df178ba0f56a6ab7662a44a2d673cb04`。这证明该大读取回归被修复，不证明原科学栈已经能在 64MiB 运行。

## 变更与边界

按 [ADR-0045](../adr/0045-bounded-rofs-block-reads.md) 和[实施前自评审](../reviews/2026-11-02-bounded-rofs-read.md)，无缓存读取采用最大 32KiB 的物理连续、页对齐数据缓冲，逐段复制并及时释放；实际分配还包含底层 allocator 的页对齐元数据。零长度/EOF 不分配，失败不拷贝未读内容，已完成 uio 进度保留。块设备状态初始化为 IOERR，设备真正写入 OK 后才算成功。cached 路径、通用 SG 支持、租户参数限制不变。

分配显式使用 block=false；固定分配器仍可能等待 emergency 水位，外部 VM 期限仍有必要。该实现没有新增 emergency reserve 绕过，也没有宣称所有压力情形下均无等待。ASan/UBSan 测试覆盖完整大读取、偏移与短尾、EOF、ENOMEM、IO 与复制失败、释放次数；overlay 幂等复核及内核编译通过。

字节码部分按 [ADR-0044](../adr/0044-checked-source-python-bytecode.md)，固定解释器生成 1,111 个 checked-hash、optimize=0 的 pyc，保留所有源文件、文档和断言。逐项与重新编译的代码对象核对，源码同大小/mtime 变更仍使缓存失效；Linux 与 OSv 均证明缓存可被使用。原始 1,623 文件闭包保持不变，新闭包 2,735 文件、227 项 ELF 依赖；详见[导入阶段诊断](2026-11-02-python-import-memory.md)。

旧内核上同工作负载的一对诊断，字节码使最终分配器用量从 84.973MiB 降至 82.023MiB，下降 2.949MiB；wire 任务时间为 4041.795ms 与 1670.754ms。只有一对样本，未控制缓存、顺序和噪声，且该内核另有上述大读取缺陷，故不作为合格性能、warm start 或最低 RAM 证据。

## 冻结候选与验证范围

kernel SHA256：`bec0d4e859e0b90f3c6d7baf0a812edf01abeedcafcedfcacaa4fae5019a9878`。科学镜像保持字节码实验镜像 `4c054a40b72bc051755ebff43cfe67e1f10eb66a92c97226f20bc766d7000d78`，agent/wrapper 与 rc49 相同。两个测试签名包在项目 dist 内：

| 候选 | manifest SHA256 |
|---|---|
| osv-python-science-rc50-linux-amd64-test | `3eaea7d29750cf6a80b481244683080a95e672d59ff76abf6c688f41bfa39bc6` |
| osv-native-template-pool-rc50-linux-amd64-test | `af37bcfe7c937074a314f55c2b1d8921e10b507f528b7c8b46b95c86a0ae496b` |

冻结后的完整 CI 已通过（`results/2026-11-02-osv-residency/rc50-full-ci.log`、`rc50-ci-receipt.json`），包括新增内存安全检查。单独字节码实验的一轮 CI 发生在发现并修改 ROFS 内核之前，其日志另存，没有被当作 rc50 的 CI。

服务器已逐文件核对两个候选。冻结后的组合 E2E 实际结果如下：

| 检查 | 结果 |
|---|---|
| 原生协议、return/exit/_Exit、线程退出、竞态、ACK | 49/49 通过 |
| native pristine warm pool 生命周期 | 25/25 通过 |
| native 冷 API、故障与回收 | 33/33 通过 |
| Python 128MiB 完整功能 | 20/20 通过 |
| 64MiB 冷解释器 | 通过 |
| 64MiB 原始完整科学任务 | 失败：guest 报 Out of memory，原 30 秒期限超时 |

64MiB 的记录含 `Current memory: 0 Kb`，本次没有 InvalidDataLength；没有收到完整有效结果，protocol_ok=false，science 总体 passed=false。该用例在功能子矩阵的 mandatory=false 不代表跳过独立内存门禁；memory_64_target_passed 仍参与总体判定，保持失败。这里确认的是当前失败记录，不据此保证所有未来压力场景都已覆盖。

本地已核对归档报告摘要、实际脚本、两份服务器候选完整文件清单与本地 dist，以及原生实际 kernel/image/VMM 输入。验收收据为 `rc50-acceptance.json`，原始报告为 `rc50-{python-science,native-protocol,native-pool,native-cold}.json`。没有因纯 OSv x64 变更重复已验收的 Linux ARM64/QEMU 套件。

## 已保留的证据

`results/2026-11-02-osv-residency/` 保存原始与派生结果。字节码诊断 r8/r9、大读取旧内核 r10 的归档为 `bytecode-final-evidence.tar.gz`，SHA256 `e102d1cbfe33303427064c5ddba46978d816601928c3ded7015281b173207ffe`。旧内核字节码完整 API 归档为 `api-final-evidence.tar.gz`，SHA256 `cafa12f644b4e879278e9134ca81f4f6f109b50ab002a2915415924225688f4a`。新内核 r11 大读取归档为 `bounded-integrity-final-evidence.tar.gz`，SHA256 `e8f22bf7715ba7585dc2ba8efeea15d560fa6946dbff2e9d27f7e116693fd123`。均含实际脚本/配置/输入摘要；本地已验完整包哈希，未归档私钥或临时认证材料。

传输包首轮因 tar 硬链接被严格安装器拒绝；改为常规文件成员。非 root 安装遇到受保护的跨所有者硬链接后，校验并移除未使用的不完整副本，再使用按文件复制回退。候选内容与签名没有改变，完整清单最终在服务器匹配。实际安装器、原始失败说明与修正摘要保存在 `transport-corrections.json` 及构建验证目录。

rc50 组合回归的归档为 `rc50-final-evidence.tar.gz`，SHA256 `32db8ddd4bcde395cd287f570588126d3244f2f8cf33552f5a7ee7d7629cd024`，包含 97 个证据成员；归档时三个 fixture 无 VM/验证进程、无 cgroup、临时 TLS/auth 已删除，冷 API fixture 已移除。目录退役另以 `rc50-retirement.json` 记录，不能仅凭测试进程退出推断清理。

原始资产、已签名候选及归档全部保留在项目。确认无进程打开、候选内容逐文件匹配后，删除了三个已无用途的本地传输 tar 副本，保守回收 103,197,541 字节（约 98.4MiB）；详情见 `transport-cleanup.json`。必要库、源包、密钥和结果没有删除。
