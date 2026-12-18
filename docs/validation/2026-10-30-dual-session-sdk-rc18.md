# 2026-10-30：rc18 双语言会话 SDK 与双架构离线候选验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

历史包已无损压缩归档；正文摘要仍指原 tar。安装旧包前按[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）恢复，内容和签名保持逐字一致。

基于 [ADR-0020](../adr/0020-dual-language-session-clients.md)，Linux 签名模板的能力响应现在声明 session、持久工作区和 300 秒租期上限；OSv 后端不声明。包内 Python 标准库 SDK 和零 npm 运行依赖的 Node/TypeScript SDK 增加创建、连接、查询、执行和删除原生 session。创建绑定签名模板，session ID 和命令结果绑定均校验；不自动重试有副作用的请求。原生 API 不是 E2B 2.51.0 兼容声明。

| 测试签名候选 | SHA-256 | 验证 |
| --- | --- | --- |
| [x64 包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc18-linux-amd64.test-signed.tar.gz`） | `687b13b470dfb02a6d7880ec7115a1168bd5873efc2ff987a218c0575454af39` | Ed25519、架构、28 文件清单、Python/Node SDK 摘要与 SBOM 通过 |
| [ARM64 包]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.10.30-rc18-linux-arm64.test-signed.tar.gz`） | `5799fa99f41a751eb8c953133cb17f4353405f8fc3886a884dfa345282435215` | 同上；QEMU `-nic none` 11/11 |

`bash scripts/verify.sh ci` 通过；Python SDK 10 项、Node SDK 7 项契约测试，Go 能力与会话测试通过。TypeScript 6.0.3 对 `sdk/node/test-types.ts` 的严格类型检查通过。ARM64 QEMU 使用 Debian 6.1.0-50-arm64 测试内核从 rc18 真包验签并安装，检查包内 SDK、`mkfs.ext4`、agent 协议及 session 边界；[原始日志]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/arm64-qemu-rc18.log`） SHA-256 `6c0a0c3febbca9a7fca186b1789bc6d768456eb13a26f36c8b602088da3ac19b`。ARM64 KVM 部署按用户确认免验，真实运行依赖仍保存在项目 [`assets/offline/`](../../assets/offline/README.md)，`/tmp` 仅用于构建和验证暂存。

validation-host 上将 x64 真包验 SHA 后，安装到全新的 `v34` 隔离夹具，API unit 使用 `PrivateNetwork=yes`，未启用正式生产 unit。从已安装包导入的 [Python SDK]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/python-sdk-v34-rc18.json`） 和 [Node SDK]（历史附件已缺失，原路径：`../../results/2026-10-30-offline-release/node-sdk-v34-rc18.json`） 均通过 mTLS→API→launcher→KVM：一次性任务、同一 session 工作区写入与重连读取、跨租户 404、关闭后 404、错误模板 409、错误 token 401。两项证据记录包和已安装 SDK 摘要，结束时任务目录与 cgroup 均为空。夹具 unit、TLS 私钥、token 已清理；API 与 launcher unit 均为 inactive。

rc18 仍是 `-dirty-test` 的临时测试签名候选，有效期至 2026-11-28T00:00:00Z；正式发布需受控签名和干净提交。域名证书已过期，宿主 swap 使 production doctor 不就绪，生产流量切换未做。E2B 2.51.0 固定矩阵仍为 0/34，至少 28 项门槛未达成；文件、代码、端口兼容 API 及其双语言真机证据仍待实现。
