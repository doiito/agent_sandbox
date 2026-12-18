# Workspace 归档 API / SDK 接入验收（2026-11-16）

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

状态：接入组件与 ARM 功能通过；新发布候选、实际 guest 全链路及启动门禁仍待完成。对应 [ADR-0122](../adr/0122-bounded-workspace-artifacts.md)、[设计与接入复核](../design/WORKSPACE-ARTIFACTS.zh-CN.md)、[核心 r2](2026-11-16-workspace-artifacts-core.md)，完整摘要见[机器回执]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/receipt.json`）。原始 40 项需求分母保持，FILE-02 尚未关闭。

## 接入行为

REST 新增创建（201）、按范围读取（200）和删除（204），路径为 `/v2/sessions/{id}/artifacts` 及其 `{artifact}/read`、`{artifact}` 子路径。三个 launcher RPC 各用独立 UDS 连接，经过原有 peer UID 与 tenant/session owner 检查，并以独立 nonce 绑定响应。缓存读取取消保留 VM owner 连接；创建不确定时沿原会话清理规则处理，HTTP 创建响应失败会删除刚创建项。归档配额、SHA256、路径和生命周期约束与核心实现共用。

Python `create_artifact/read_artifact/download_artifact/delete_artifact` 与 Node/TS 对应 camelCase 方法已接入；下载验证绑定、偏移、总长、canonical base64、块 SHA256 和完整归档 SHA256，不自动提取、删除或重放创建。MCP 新增 `sandbox.fs.artifact.create/read/delete`，依照已存在会话的能力执行，不借用默认模板；模板停止接纳后仍能使用已有 owner 的归档。最大 512 KiB 块在 MCP 的 text/structured 双结果中也通过既有输出额度检查。

HTTP 注册数与原生 gRPC 都为 48，新 RPC 为 `CreateSessionArtifact`、`ReadSessionArtifact`、`DeleteSessionArtifact`。既有 45 项 RPC/字段编号由原编译描述符 ABI 基线校验，未更新基线绕过检查。416 范围错误映射为 gRPC OutOfRange。E2B 兼容分母仍为 34。

v8 保留原 code、port、preview、inference 能力的客户端和 MCP 校验，OSv 不获得 Linux v8 权限。离线构建增加 `RELEASE_WORKSPACE_ARTIFACTS=1`；code 模板增加 `--artifacts`。两入口均检查当前 guest artifacts 模块及 main 的构建来源摘要，拒绝为旧镜像仅添加新能力标志。子模板 BOM 的 inference 校验也涵盖 Linux v8。

## 证据与边界

| 验收 | 结果 | 原始证据 |
| --- | --- | --- |
| REST + production launcher dispatch + session/cache | 7 个定向顶层测试通过；覆盖二进制 tar、摘要、错租户/UID、满额、删除复用、读取消、创建回复失败回收 | [API 日志]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/go-api.jsonl`） |
| Sandbox/模板受影响回归 + race | 50 顶层、107 次含子测试通过 | [Sandbox race]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/go-session-template-race.jsonl`） |
| 契约、gRPC、MCP 包回归 + race | 175 次含子测试通过，三个 package 通过 | [adapter race]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/go-contracts-adapters-race.jsonl`） |
| Python SDK | 113 个测试通过，包含大于单块的二进制 tar 下载与完整摘要、既有超时唤醒及 v8 能力组合 | [Python 日志]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/python-sdk-v8-host.log`） |
| Node SDK / TS | 92 个具名测试及声明检查通过 | [Node 日志]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/node-sdk-v8.log`） |
| OpenAPI / gRPC 契约 | 48 操作、191 protobuf 消息，离线生成与原 ABI 兼容检查通过；独立契约测试 8 + 7 通过 | [gRPC 生成]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/grpc-contract.log`）、[HTTP 契约]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/api-contract.log`） |
| ARM64 QEMU，无网卡、768 MiB | 27 个顶层功能测试通过，进程退出 0 | [ARM 日志]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/qemu-arm64-api-r3.log`）、[输入摘要与模式]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/qemu-inputs.json`） |
| 发布元数据工具 | SBOM / manifest 包测试通过，构建脚本语法及 code staging 参数检查通过 | [metadata 日志]（历史附件已缺失，原路径：`../../results/2026-11-16-workspace-artifacts/integration-r1/release-metadata-tests.log`） |

REST/launcher 测试在真实 UDS 上使用模拟 guest 文件记录；gRPC 在真实本地 TLS/HTTP2 上验证 typed 请求/二进制转换；SDK 和 MCP 使用受控服务响应。ARM 运行实际编译的控制组件测试，guest 服务本身另有核心 r2 的静态 musl/实际 ARM mount 验收。这些组件证明不能替代新候选中 Go→vsock→Rust 的实际 Firecracker 联调、离线安装或完整发布验收。

Python 首次完整回归在 sandbox 的旧端口用例阻塞，独立 socketpair probe 确认 `shutdown` 返回 EPERM。核实 PID/命令后结束该测试并在宿主执行成功，未改动端口功能绕过测试。ARM r1 在任何用例前因 busybox 0644 失败；r2 运行时缺少共享 inference JSON。两次均保留日志与失败记录，r3 的可复验脚本包含执行权限与共享夹具，应用测试程序字节保持相同。

## 后续发布

保留 rc90 原包及原四路启动含义。下一步冻结新候选，集中执行一次完整 CI、双架构离线实包、指定机同包原 15 套/516 项与原 44 项 native gRPC，再加入归档 cold/warm、大文件、SDK/MCP/三项新 RPC 和资源清理。产品字节改变后重新执行受影响四路启动验收，规格仍为 p50≤5 ms、p95≤9 ms、p99≤13 ms。当前不宣称已发布或已证明 mimalloc 的整体性能收益。
