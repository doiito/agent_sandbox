# 2026-10-29：rc7 双架构离线包与 v2 显式模板选择

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

在 [rc6 验收](2026-10-29-offline-release-r6.md)后加入 `POST /v2/jobs`，以同一组临时测试密钥重新打包。工作树未提交，构建显式设置 `RELEASE_ALLOW_DIRTY_TEST=1`，revision 含 `-dirty-test`；制品仅用于验收，不能作为正式生产发行。

| `dist/` 制品 | SHA-256 |
|---|---|
| `osv-sandbox-2026.10.29-rc7-linux-amd64.test-signed.tar` | `bb7aa3b56140ce94c39e24ba8136e21512436ebc096cdd82aa787fa2305aac69` |
| `osv-sandbox-2026.10.29-rc7-linux-arm64.test-signed.tar` | `0fa00b65ee30adbd039c6db44008c3a96e824fa6b3913f2203ce9715d94e078d` |

独立静态 x64 验证器 SHA-256 `1bdd197638b8f3fd57f6c3b7a99c17121de339b02f829c23647a5c2db2aed1bb` 对两包 `verify` 均通过，均为 22 个 payload 文件；ARM64 校验显式指定 `-arch arm64`。x64 本地安装成功，API 与 launcher 为静态链接；包内 loader、库和 `mkfs.ext4` 将 32 MiB 文件格式化，`dumpe2fs` 证实 ext4。真正运行依赖在项目 [`assets/offline/`](../../assets/offline/README.md)，`/tmp` 只承载临时构建与验证。

ARM64 QEMU 使用真实 rc7 包完成签名验证、离线安装、包内 mkfs、agent 协议、边界五项，输出 `ARM64_QEMU_TEST_PASS`。日志 [`results/2026-10-29-offline-release/arm64-qemu-rc7.log`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/arm64-qemu-rc7.log`） SHA-256 `c66bd8d64f7b0a6121be53869d35f7c7ce437528443efa308a3ea3e1d162748e`。按用户明确范围，ARM64 KVM 真机不在本轮验收中。

指定 x64 服务器 `validation-host` 的整包 SHA-256 与本地一致；独立验证器在 `sudo unshare -n` 的空路由命名空间中再次验签。用包内安装器建立独立 `v9` 版本目录，启动两个 `PrivateNetwork=yes` 临时 systemd unit；API 和 launcher 命名空间路由表均为空。经回环 TLS 1.3 mTLS、租户 token、Unix launcher、jailer 到真实 KVM Linux guest，**28/28 API 用例通过**。新增四项验证 v2 缺选择字段 400、错误 backend 409、旧 manifest 摘要 409、正确绑定执行成功。宿主观察 14 台 VM，UID/GID、seccomp、capabilities 和 cgroup 限额无违规；最终任务目录、cgroup、进程残留均为空。

原始归档 [`results/2026-10-29-offline-release/v9-results.tar.gz`]（历史附件已缺失，原路径：`../../results/2026-10-29-offline-release/v9-results.tar.gz`） SHA-256 `bfe7415bc8af4397d1f547806f7229e280d474c4ed5c1e51e923e7702f88d625`，含 `api-e2e.json` 与 `host-inspection.json`。验收后已停用并移除 v9 临时 unit，删除测试 TLS 私钥、token 和配置；保留无秘密的已安装版本和结果证据。宿主 doctor `ready=false`、结果 `production_validated=false`，不能据此宣称生产就绪：宿主 swap、有效域名证书、正式签名、生产激活与回滚门禁仍未通过。

v2 代码变更后的完整 `bash scripts/verify.sh ci` 通过；构建后文档与脚本检查 `python3 scripts/check-docs.py`、`python3 -m py_compile`、`git diff --check` 均通过。云端 CI 及正式发布未据此宣称完成。
