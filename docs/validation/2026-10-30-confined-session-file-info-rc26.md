# 2026-10-30：rc26 受限文件信息与双架构离线验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0027](../adr/0027-confined-session-file-info.md) 和[自评审](../reviews/2026-10-30-confined-session-file-info.md)，Linux session 的 `list/stat` 增加路径、类型、长度、mode/权限、属主、属组及修改时间。guest 从受限目录 FD 取得 inode 属性；host 核对类型、路径、名称、长度和权限，元数据响应限制为 256 KiB。显式 E2B 2.51.0 Python/Node 适配层为默认选项下的单层 `files.list` 与 `files.get_info/getInfo` 提供普通文件/目录子集。符号链接与特殊文件不进入信息列表，直接查询链接返回 403；上游 E2B 可报告链接类型与目标，因此这两项**尚不计入行为兼容矩阵**。递归深度、自定义用户/超时、用户定义 xattr 也未支持。

| 架构 | rc26 测试签名包 SHA-256 | 验收 |
|---|---|---|
| x86_64 | `aa9762ad8e3276732915687952d5c30318488e61b8d8c4409f2b6495e00bcd90` | 指定服务器 `validation-host` 的还原 tar 和独立安装器 SHA-256 与本地一致；独立安装器 `af419cda32db4214f6e8c31cfc0aaac0184be5a139f85d832f85e7742ae88d68` 验签并隔离安装到 `/var/lib/osv-offline-validation-20261030-v43`；独立网络命名空间内包内双语言 SDK、真实 Firecracker/KVM 正反例通过 |
| aarch64 | `5be00688150811c7dc9feb794a82dfd29ec045f93b92395b893e2fb96a8d096a` | 本地验签和包内 SDK 校验；`-nic none` QEMU 中真实包安装、mkfs 与 guest 协议/边界功能 16/16；ARM64 KVM 按用户范围免验 |

[Python 实机报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-rc26.json`） SHA-256 `27515faba12cd1c9c1de6bd0b2359c6257417a77112d48475dd4a94f70753ba8`、[Node 实机报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/node-sdk-rc26.json`） SHA-256 `517bfe55a60aad2770a682c74451a18ea7c3828d249b5d1ebc7815ca31a0f91c`：两者均从已安装 release 读取 SDK，检查普通文件的完整信息与目录类型、列表和单项信息一致、列表忽略链接、链接路径拒绝、租户隔离与零残留。新增方法的子集报告保存在[Python list]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/e2b-rc26/python-files.list.json`）、[Node list]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/e2b-rc26/typescript-files.list.json`）、[Python get_info]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/e2b-rc26/python-files.get_info.json`）及[Node get_info]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/e2b-rc26/typescript-files.get_info.json`），仅供后续补齐语义时参照。计分方法的正反例保存在[固定证据索引](../contracts/e2b-2.51.0-evidence.json)。[矩阵审计]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/e2b-matrix-rc26.json`） SHA-256 `652c55fd3c9e6df663102f01580f44b4726dc459696d65e9a370507676600c1b`，仍为 **8/34**，距 28 项门槛差 20 项；适配层仍需显式传入原生 Client，并非未经修改的官方 E2B SDK。

[宿主进程隔离报告]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/host-inspection-rc26.json`） SHA-256 `2aad97e7272b68eab853b15725819765e19230aab9d1897a5e5158713c44e2b1`：同一隔离安装候选完成 27 项[API 用例]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/api-e2e-rc26.json`），观察到 14 个受限 VM，结束后无工作目录、cgroup 和进程残留。首次从宿主网络命名空间运行旧检查脚本时无法连接隔离服务；改在服务网络命名空间内执行后全部通过，失败属于验收入口选择错误。隔离测试单元及临时 TLS/租户凭据已清理，证据保留。

[x64 逐文件比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc25-rc26-amd64-comparison.json`）和[ARM64 比较]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/rc25-rc26-arm64-comparison.json`）均确认运行载荷发生变化：rootfs 内新 agent、host 二进制、双语言 SDK 与包内手册已更新。[ARM64 QEMU 原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc26.log`） SHA-256 `7fcb19813b17090bf562f23cb0ebe67696ae1061afa2d75c6b3364e958a491ab`。`./scripts/verify.sh ci` 退出 0；真正运行所需两架构内核、rootfs、BusyBox、Firecracker、mkfs 库保存在项目 `assets/offline/` 和签名包，不依赖 `/tmp` 持久保存。

rc26 是临时测试密钥签署的 dirty-test 候选，不是正式生产发行。宿主 swap 仍使 production doctor 未就绪；域名 TLS 验收等待有效证书。
