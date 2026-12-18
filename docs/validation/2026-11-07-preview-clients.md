# 预览授权客户端与离线手册组件验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

Python、Node 和 MCP 的预览创建、查询、撤销已完成组件验收。rc74 仍是此前测试签名包，本轮没有生成或正式发布新离线候选。NET-02 继续等待双架构新载荷、ARM 包 QEMU 与 x64 同包真实 vsock/KVM、进程退出验收。

双 SDK 新增 `session.ports` 下的一次创建与已知 ID 引用句柄，创建响应保留一次性 bootstrap URL。查询不重发密钥，撤销不冒充物理 guest 清理；所有响应检查 ID/SID/port、origin、期限和状态。纳秒精度校验避免把极短剩余租期变成零。网络结果未知时不重放创建，异常保留原授权句柄；默认打印不会展开 URL、客户端凭据。

MCP 增加 preview.create/info/revoke，授权归 API 会话所有，不加入当前 MCP 的本地端口表，也不因 RPC 取消或进程退出自动回滚。查询/撤销共享原来两个独立控制槽，普通工作槽占满时仍能处理；停止新建后按 ID 清理不依赖新模板发现。

| 检查 | 结果与证据 |
| --- | --- |
| Python SDK | [98 项通过]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-clients/python-sdk-r1.log`），包含新增 6 组创建未知、响应绑定、无效输入及独立清理检查 |
| Node SDK | [77 个命名用例和 TypeScript 声明检查通过]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-clients/node-sdk-r1.log`），新增 6 组预览检查，类型用例拒绝修改 ID 或从查询取密钥 |
| MCP race | [全包 42 顶层/74 叶通过，无跳过]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-clients/mcp-race-r1.log`），新增 5 顶层/28 叶；覆盖取消不回滚、控制槽、旧模板与严格响应检查 |
| 预览 race | [定向 17 顶层/22 叶通过，无跳过]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-clients/preview-race-r1.log`），包含已有真实浏览器检查和新增四条客户端进程路径；本计数仅对应 TestPreview 前缀，不替代此前其他名称的配置或主进程检查 |
| 客户端实际链路 | Python、Node、MCP 新/旧协议四条路径各 4 个 PASS 检查：创建及重复拒绝、进程退出后 bootstrap 和 30000 字节应用转发、策略停止新建后新进程查询/撤销、已撤销来源不可用。使用真实 mTLS API、UDS launcher、native codec 和应用 TCP；guest 协议端仍为夹具，非真实 VM/vsock |
| 离线签名安装 | [现有打包、签名验证、安装与篡改测试/race通过]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-clients/offline-race-r1.log`），新增 PREVIEW.zh-CN.md 文件许可、打包复制及安装内容断言。未生成新的完整应用包 |
| 编译与门禁 | [amd64/arm64 各 5 个静态 Go 程序通过]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-clients/compile-r1.json`），无动态解释器；相关 Go vet、文档、发布 shell 及 diff 检查通过。E2B 审计仍为 28/34，不把原生预览算为 get_host |

本轮先修正测试夹具中的类型名和“取消 RPC 应有响应”的错误预期，再冻结 270 个实际输入。其后 [10 项检查]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-clients/checks-r1.json`）及双架构静态编译通过，[输入复核]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-clients/r1-post-run-input-audit.json`）全部一致。最终只补充状态文档形成 R2 快照，原测试/产品源码保持不变；没有重复全项目 CI。阶段汇总见 [phase receipt]（历史附件已缺失，原路径：`../../results/2026-11-07-preview-clients/phase-receipt.json`）。

未新增第三方应用运行依赖，实际库与运行时保持在项目目录。临时证书、配置、客户端创建结果和编译验证程序仅用于验收，随临时目录回收；日志不输出 bootstrap secret。离线手册说明内部 DNS/通配 TLS 仍需管理员提前提供，Python/Node 使用方仍需对应解释器。

下一步重建源绑定的双架构 musl/mimalloc helper、基础及代码镜像，冻结完整新候选，再执行一次完整 CI、ARM 包 QEMU、106 服务器 x64 同包 cold/warm/端口/预览及 SIGTERM 回归。原启动性能、64MiB、真实任务分配器 A/B、长稳与其余 40 项需求尚未全部完成；一般安全基线按用户要求执行，K8s 与域名证书验收继续延期。
