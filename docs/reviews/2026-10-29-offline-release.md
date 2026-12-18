# 离线发布实施前自评审

后续 rc8 完整包在指定服务器无路由 28/28 KVM 验收通过，见[rc8 验收](../validation/2026-10-29-offline-release-r8.md)。rc9 收紧发布工具后双架构验签、ARM64 QEMU 与指定服务器包内 10/10 切换回滚通过，见[rc9 定向回归](../validation/2026-10-29-offline-release-r9.md)；运行 payload 字节未变，按回归策略复用 rc8 的 KVM 功能证据。仍使用测试签名，未打开正式发布门禁。

基线：ADR-0007。用户确认只需目标机离线安装/运行；原证书续期未完成。先建版本化发布和验证门禁，再做隔离安装/真机测试。

| 风险 | 严重性 | 实施/测试约束 |
|---|---|---|
| 把“零依赖”误写成无宿主内核能力 | 高 | 两种架构均明列 KVM、cgroup v2、systemd；宿主不达标明确拒绝激活 |
| x64/ARM64 制品混用或把 QEMU 功能结果说成 ARM64 KVM 结果 | 高 | 各架构独立签名，安装检查 ELF/宿主架构；ARM64 本轮以交叉编译与 QEMU 功能测试验收，KVM 真机结果明确未覆盖 |
| 包内公钥自证、验证器被替换 | 高 | release 公钥与验证器摘要由带外可信渠道固定；包内公钥只作说明 |
| tar 路径穿越、重复路径、symlink/hardlink、解压炸弹 | 高 | 固定 allowlist、文件数/大小上限、仅 regular 文件、先完整验证后安装，负向测试无写入 |
| 签名覆盖遗漏或打包时泄露密钥/证书 | 高 | 规范化 manifest 包含全部 payload，未知文件拒绝；secret/private/key 路径拒绝且私钥只作为构建侧输入 |
| Go/firecracker 静态但 `mkfs.ext4` 隐式依赖宿主库 | 高 | 随包携带 loader/动态库闭包或静态 mkfs；真机用隔离运行路径验证，不调用宿主 mkfs |
| 部分写入、磁盘满、升级打断导致混合版本 | 高 | 同文件系统临时目录、fsync、rename；旧版本保留；故障注入检查 |
| 过期 TLS 或 token 被默认打进包 | 高 | 秘密与证书外置；未满足 mTLS/策略及 doctor 不启动生产服务 |
| 只做归档校验即宣称可离线运行 | 高 | 断网真机运行完整 API→launcher→VM→guest；镜像/配置/审计证据一致 |
| 工作树未提交却把 HEAD 写作发布源码 | 高 | 正式打包先拒绝脏工作树；仅显式测试候选允许 `-dirty-test` 标记，测试签名不等于正式发布；双架构候选验证 manifest 的修订标记 |

复核：rc5 双架构测试候选均带 `-dirty-test`，独立验证器通过；ARM64 QEMU 五项通过，指定 x64 服务器无路由安装、包内 `mkfs.ext4` 及隔离 API→launcher→KVM guest 22/22 用例通过。完整结果见[rc5 增量验收](../validation/2026-10-29-offline-release-r5.md)。

后续 CI 发现：确定性归档回归在两次 `Pack` 调用中分别计算 `time.Now().Add(24h)`；跨秒边界时，测试输入的 `valid_until` 不同，会误报 `nondeterministic archive`。严重性：中。修复约束：两次打包必须复用同一期限值，继续逐字节比对完整 tar；修复后复跑定向 race 与全套 CI，不修改归档实现来掩盖输入差异。

复核：输入期限固定后，`go test -race ./internal/offlinebundle -run TestPackVerifyInstallAndTamper -count=3` 与 `scripts/verify.sh ci` 均通过，归档完整字节比对仍保留。

rc6 增量复核：能力契约加入后按同一 ADR-0007 门禁重建双架构测试包。独立验证器通过，ARM64 QEMU 五项功能通过，指定 x64 服务器空路由表安装与隔离双服务真实 KVM 24/24 通过；清理后无临时 unit/证书/token。详情见[rc6 增量验收](../validation/2026-10-29-offline-release-r6.md)。未提交源码和测试签名仍阻止正式发行，宿主 swap 与已过期域名证书仍阻止生产就绪。

rc11 网络边界复核：原 ARM64 QEMU 脚本未指定网络选项，QEMU 启动日志出现默认 `virtio-net`。这不会推翻包内验签/安装/功能结果，但不能用来证明 guest 无网卡离线运行。严重性：中。将命令固定为 `-nic none`，对同一 rc11 真实包重新运行五项，全部通过，日志无 `virtio-net`；[新原始证据](../validation/2026-10-29-launcher-crash-rc11.md)记录脚本与日志摘要。今后更改 QEMU 启动参数时需重新验证此边界。
