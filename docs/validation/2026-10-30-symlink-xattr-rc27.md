# 2026-10-30：rc27 链接信息、扩展属性与离线验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0028](../adr/0028-symlink-and-xattr-file-info.md)及[实施前自评审](../reviews/2026-10-30-symlink-and-xattr-file-info.md)，新增只读 `info` 动作，从已打开 inode 返回普通文件、目录、符号链接及特殊 inode 信息。链接目标只读文本，不跟随；现有 read/write/delete/stat 的链接拒绝继续通过。列表包含对应信息，普通 inode 的 `user.e2b.*` 扩展属性映射为 E2B metadata；写入属性在临时文件上完成后再原子替换。限制为 16 个属性、键最多 246 字节、总计 16 KiB、可打印 ASCII 值，信息响应最多 256 KiB。

| 架构 | rc27 测试签名包 SHA-256 | 验收 |
|---|---|---|
| x86_64 | `688b3201821dd7652fed9263738b43d247b1b15eaa00a5d7202bfebf7771b7ec` | validation-host 远端还原 tar 与独立验证器摘要匹配；验签后在 `/var/lib/osv-offline-validation-20261030-v44` 独立网络命名空间隔离安装；包内 Python/Node SDK 真实 KVM 正反例通过 |
| aarch64 | `8aa3b921162d6e2821877da04cac62aef5e175d36407f946606f57c9efb7203e` | 本地验签；无网卡 QEMU 真包安装、包内 SDK 摘要、mkfs 与 guest 功能 18 项通过；按用户要求免 ARM64 KVM 部署验收 |

[Python 报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-rc27.json`） SHA-256 `41a9cb48c03f343e0aea01444a4b3564781f54660f3623e2d21a2d17ef43273c`，[Node 报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/node-sdk-rc27.json`） SHA-256 `fa9391c47dd0f747299dfc35538999ef32bd5a2926b2adbab683ef73b4f20751`。两语言检查列表和单项文件信息一致、目录类型、链接类型与外部目标文本、xattr 写入及读回、非法属性不改旧文件、链接目录拒绝、缺失路径 404、原有文件/目录/租户拒绝和零残留。验收脚本摘要：Python `9ed0118fb4a1c3da127d288a88a36cb5569aa6418361ab11c83f63b68bbed35c`，Node `d0736fce3998a36148014f43b7bbffd6404e387a60ed90230d7c558f337a3a63`。

在同一包上通过两语言真实行为用例后，`files.list/get_info` 加入[固定证据索引](../contracts/e2b-2.51.0-evidence.json)。[矩阵审计]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/e2b-matrix-rc27.json`） SHA-256 `fd2bc96007ade001b565574112bc6a56aa70531f480a9d22805041261d83ecfb`，由 8/34 增至 **10/34**，距 28 项门槛差 18 项。显式适配层仍需原生 Client；默认单层目录、内存文本/字节和上述限额是本轮验收范围。

[宿主隔离报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-rc27.json`） SHA-256 `d33eaceff0a750553b1a8184c96846d6b3d60cebe21367bca1251b163a0ceef1`：27 项 API 回归通过，14 个受限 VM 被观察，结束无工作目录/cgroup/进程残留。测试单元及临时凭据已清理，报告保留。

[ARM64 QEMU 日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc27.log`） SHA-256 `eef603f280946c23f8def885cd8900a9b0f3d624bfd95f4436d89a0ba60ee93d`。初始 initramfs/tmpfs 测试目录无法设置 user xattr，验收环境改为挂载由包内 mkfs 格式化的 ext4，并载入匹配 Debian 测试内核的 crc32c/crc16/mbcache/jbd2/ext4/loop 模块。模块和测试内核仅供 QEMU 验证，不是运行发布依赖。QEMU 内验证目录项被替换后仍读取原 inode 的属性和链接文本。此结果不等于 ARM64 Firecracker/KVM 真机部署。

失败过程保留为 [initramfs]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc27-initramfs-failure.log`）、[tmpfs]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc27-tmpfs-failure.log`）和[缺 crc32c 模块]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc27-ext4-module-failure.log`）日志。测试内核/模块摘要见[验证输入清单]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc27-validation-inputs.sha256`）；通过 `ARM64_QEMU_KERNEL`、`ARM64_QEMU_MODULE_DIR`、`ARM64_QEMU_BUNDLE` 和 `ARM64_QEMU_PUBLIC_KEY` 指定输入运行 `scripts/test-offline-arm64-qemu.sh`。

`./scripts/verify.sh ci` 在允许 Unix socket 的环境退出 0；最初受限沙箱拒绝 bind socket，复跑是针对该环境限制。新增 QEMU init 经 go vet，文档/证据索引检查通过。与 rc26 的已验签[x64 逐文件比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc26-rc27-amd64-comparison.json`）、[ARM64 比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc26-rc27-arm64-comparison.json`）确认 rootfs、host、SDK、包内手册均更新。真实运行资产继续保存在项目 `assets/offline/`。

rc27 仍为测试签名 dirty-test 候选；宿主 swap、正式签名和有效域名证书门禁未通过。用户新增的 warm pool 已进入 [ADR-0029](../adr/0029-pristine-warm-pool-and-startup-gates.md)及[管理设计](../design/WARM-POOL.zh-CN.md)，当前无实现/性能证据，不包含在本包的已交付能力中。
