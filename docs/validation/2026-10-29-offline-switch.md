# 2026-10-29：离线版本切换与回滚验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

依据 [ADR-0013](../adr/0013-offline-activation-rollback.md)，静态发布工具新增 `switch`：复验签名 tar 与已安装字节，在持有 `.launcher.lock` 期间检查生产 unit 和运行资源，原子替换 `current` 相对链接。回滚复用旧版签名 tar 与相同命令；不会启停服务。测试候选默认拒绝，仅隔离演练显式允许。

单元测试覆盖 v1→v2→v1、被篡改/多余安装文件、错误当前链接、活动服务、launcher 锁、run_root/cgroup 残留、测试候选默认拒绝。安装器同时修复了 restrictive umask 下目录/文件权限偏离签名清单的问题。定向测试与完整 `bash scripts/verify.sh ci` 均通过。

指定 `validation-host` 在已停用的独立 `v9` 测试目录中，使用同一组测试密钥签名的 rc6 和 rc7 tar，静态工具 SHA-256 `aa6926a34f1b860382b7b428e83335bb6b3f4771a3c888c8fa03d660504cad59`。工具被放入 `sudo unshare -n` 的空路由命名空间执行，**8/8 通过**：测试候选默认拒绝、launcher 锁冲突拒绝、run_root 残留拒绝、切至旧版、回滚至新版、重复切换、生产服务 inactive。最终 `current` 为相对链接 `releases/2026.10.29-rc7-linux-amd64`；未启动或修改生产 unit。原始报告 [`results/2026-10-29-offline-switch/e2e.json`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-switch/e2e.json`） SHA-256 `017b062d2df8097bf45ed51c9f929f7a8984317fe9378684985906e37947c67f`。测试脚本 `scripts/test-offline-switch.py` SHA-256 `6f33920fd35347630043577f0ffa4dee1ff46b1c3d35684b9f91f1ccc1e92527`。

这证明隔离目录内的离线版本选择与回滚门禁，不等同生产流量切换、证书/密钥轮换或灾难恢复验收；宿主 swap、过期域名证书和正式签名仍阻止生产发布。

随后 [rc8 完整包验收](2026-10-29-offline-release-r8.md) 使用包内完全相同的静态工具，在指定服务器重复无路由切换/回滚 **8/8**；原始报告 SHA-256 `8fdb3d62acfa1e3c3dd9ba71b9f1335762762abf161176443f35fd4ea9b0128a`，最终隔离链接指向 rc8。

[rc9 定向回归](2026-10-29-offline-release-r9.md)使用收紧后的包内工具在指定服务器通过 **10/10**，新增额外安装目录和非验证根测试候选放行的拒绝验证。结果 SHA-256 `580a00d3f4ccf02875d8abec5db229e0a91b04c121ee69c49cddadda528c62dd`；最终隔离链接指向 rc9。API/VMM/guest 字节未变，故依据 ADR-0003 复用 rc8 的 28/28 KVM 功能证据。
