# 2026-10-29：rc8 双架构离线包与受控切换

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

在 [ADR-0013](../adr/0013-offline-activation-rollback.md) 和 [切换验收](2026-10-29-offline-switch.md)之后，把修复后的安装器及 `switch` 编入双架构测试签名包。工作树未提交，构建设置 `RELEASE_ALLOW_DIRTY_TEST=1`，revision 含 `-dirty-test`；这些包不是正式生产发行。

| `dist/` 制品 | SHA-256 |
|---|---|
| `osv-sandbox-2026.10.29-rc8-linux-amd64.test-signed.tar` | `98579cff5bbc7a4e4fbc6e58ac38e1505e87cd62eed1dad926813066254ebab7` |
| `osv-sandbox-2026.10.29-rc8-linux-arm64.test-signed.tar` | `81cecf997318053d28d8b4e6c55f3b9a7b45304b65bed81cbf51c676cb73395d` |

独立静态 x64 验证器对两包均验签通过，各包含 22 个 payload 文件；ARM64 验证显式使用 `-arch arm64`。x64 本地安装成功，包内 `osv-offline-release` SHA-256 与指定服务器已演练的切换工具完全相同：`aa6926a34f1b860382b7b428e83335bb6b3f4771a3c888c8fa03d660504cad59`。rc7 与 rc8 包内 API、launcher、Firecracker、guest kernel 和 rootfs 的 SHA-256 逐项相同，旧版的 [28/28 KVM 功能结果](2026-10-29-offline-release-r7.md)只按这些未变运行字节复用，不把它当成新包的完整服务器验收。

ARM64 QEMU 使用真实 rc8 包通过签名验证、离线安装、包内 mkfs、agent 协议和边界五项，输出 `ARM64_QEMU_TEST_PASS`。原始日志 [`results/2026-10-29-offline-release/arm64-qemu-rc8.log`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/arm64-qemu-rc8.log`） SHA-256 `1cca1c4e0a3b823b19ffd8cfef50953a928d73c6005b9fea258f0a67de990fe0`。这不是 ARM64 KVM 真机验收，按用户明确范围不执行后者。

指定 x64 服务器 `validation-host` 接收压缩传输副本后，解压得到的**原始 tar** SHA-256 与本地一致。独立验证器在 `sudo unshare -n` 空路由命名空间中通过签名及 22 文件完整性检查；新工具在同环境安装 rc8 到隔离版本目录。使用**rc8 包内** `osv-offline-release switch` 在隔离目录切至 rc8，随后该工具执行 [8/8 切换/回滚回归](../validation/2026-10-29-offline-switch.md)，包括默认拒绝测试签名候选、活动锁与任务残留拒绝、旧版切换/回滚。原始 [`results/2026-10-29-offline-switch/e2e-rc8.json`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-switch/e2e-rc8.json`） SHA-256 `8fdb3d62acfa1e3c3dd9ba71b9f1335762762abf161176443f35fd4ea9b0128a`。最终隔离链接指向 rc8，未启用生产服务。

独立 `v10` 临时 systemd fixture 的 API 和 launcher 都使用 `PrivateNetwork=yes`，两者路由表为空。经回环 TLS 1.3 mTLS、租户 token、Unix launcher、jailer 到真实 KVM Linux guest，**28/28 API 用例通过**，观察 14 台 VM，UID/GID、seccomp、capabilities、cgroup 限额无违规，最终目录/cgroup/进程零残留。原始 [`results/2026-10-29-offline-release/v10-results.tar.gz`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/v10-results.tar.gz`） SHA-256 `693f7e8d52d7277f21d72b729e4ff7b43ca7c2526eb4d84f9dd23890d4c3591f`，含 `api-e2e.json` 与 `host-inspection.json`。v10 临时 unit 已停用并移除，测试 TLS 私钥、token、配置已删除，`systemctl` 显示两个 unit 为 `not-found`。

完整 `bash scripts/verify.sh ci` 在本次代码修改后通过；发布包构建及最终文档/脚本检查单独验证。宿主 doctor `ready=false`、结果 `production_validated=false`：宿主 swap、有效域名证书、正式签名与生产流量切换/回滚门禁仍未通过。隔离切换与测试 CA 不代替这些正式上线条件。
