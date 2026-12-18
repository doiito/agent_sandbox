# 远程推理双 SDK、MCP 与 mTLS 组件验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-07。接续[主机接口与账单命令](2026-11-07-inference-host-api.md)，设计见 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)，[实施前自评审](../reviews/2026-11-07-inference-sdk-mcp.md)先于本段开发。完整结果见[阶段收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-clients/phase-receipt.json`）。API-04 继续进行中。

Python/Node 增加 `Session.ml.invoke`、`Session.ml.bill` 及 client 级历史查询。发送前固定调用 ID、复制普通 JSON、读取实际 owner 能力，检查端点别名及限额；结果和错误保留 task/调用 ID。POST 尝试后的失败不自动重发，按 ID 查账。Python 请求超时、Node AbortSignal/总观察期限关闭 API 请求；底层账单继续保存未知消耗的预留。

MCP 增加 `sandbox.ml.invoke` 和 `sandbox.ml.bill`。调用要求显式 invocation_id；历史查询绕过新模板目录，使用有界观察通道，即使模型占满正常工作槽仍能查询。工具列表按实际能力声明，撤权或关闭会话后的历史不依赖可新建的模板。没有隐式模型重试或回滚。

金额保持规范 uint64 十进制字符串，Python 用精确整数、Node 用 BigInt 校验；共享 fixture 使用超过 `2^53` 的价格。回执与账单核对状态、绑定、预留/结算/占用及预算。Go 接收校验器供 root、launcher、MCP 共用；同时收紧账单不变量，超限响应不能标为 succeeded。默认能力仍要求尚未上线的签名 v7，旧模板不获得调用权限。

冻结 236 个输入，含两端 SDK、MCP、相关 Go 实现、测试和脚本；[当前输入]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-clients/inputs.json`）及源码归档保留在项目目录。

| 检查 | 结果 |
| --- | --- |
| 本机推理/客户端链路 race | 126 项通过，预期 CrashProcessHelper skip 1；包含 root RPC 错误 nonce/owner/计量/丢失结果及不重发 |
| MCP 完整包 race | 90 项通过，0 skip |
| Python SDK 回归 | 105 项通过 |
| Node SDK 回归及声明 | 85 个具名用例和 TypeScript 声明通过 |
| vet | sandbox、MCP、入口包通过；就绪夹具修改后补验 sandbox |
| 实际 mTLS 客户端进程 | Python 8、Node 8、MCP 9，共 25 组；API→真实 Unix launcher/出口→真实 TLS 提供方，共 9 次模型 POST |
| ARM64 静态构建 | sandbox/MCP 测试 ELF 及独立 MCP ELF 通过，无解释器；amd64 MCP 同样静态 |
| ARM64 QEMU sandbox | 122 项，46 个顶层测试，只有 CrashProcessHelper 预期 skip；与本机对应推理 case 集合一致 |
| ARM64 QEMU MCP | 10 项，5 个顶层测试，0 skip；与本机对应推理 case 集合一致 |

实际 mTLS 检查覆盖已知 ID 与精确金额、重复 ID 不再调用模型、别名拒绝、跨租户历史 404、模型等待时查账、取消后 uncertain/保留预算、约 420 KiB 原始 UTF-8 经 JSON 转义膨胀后的返回，以及会话关闭和目录失效后继续查询。提供方实际校验独立模型凭据与 TLS SNI；密钥只存在于验证夹具，结束后清理。

实际 MCP 客户端进程与保留的 amd64 构建字节摘要一致：

- amd64 MCP：`3587e80b18db026fc9d54d5941c9ba42394f21709235bdbf565f4f5478e3d087`。
- ARM64 MCP：`68684590a4f8caa3811405dbc67d708bcff9bb6613e68da534f7a3346e49ab9b`。
- ARM64 sandbox 测试 ELF：`9fbd3220b33787983d35cff0348c5d60aaa30d384f622f045f37190e0c35c613`。
- ARM64 MCP 测试 ELF：`583a1d199f1d2a76f3e41d81b83e377228f25cf63cfc8fb4e077b4333326273e`。

本段修正了两个验证环境问题，保留原始记录：

1. Python 全回归首次在受限环境停于原有端口超时用例；主线程等 Unix 读取、timer 等 reader 锁，单独探针复现 `shutdown` 的 EPERM。终止了已核实仍在运行的进程，仅在宿主重跑同一冻结 Python 输入，105 项通过。产品端口实现没有为这个限制改动。记录见 `restricted-python/`。
2. 首轮 ARM sandbox 的 guest EOF 用例在 root bind 前返回 unavailable。原夹具只等待 socket 路径存在；只改测试夹具，等待私有权限和只读 inspect/not-found 确认 HTTP 就绪。源码 r2 与 r1 唯一差异为 `inference_service_test.go`。重新编译 sandbox 测试 ELF、复验受影响 native/ARM 层；SDK、MCP 及其成功 ARM 检查按不变依赖复用，见[复用评审]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-clients/readiness-r1/reuse-review.json`）。原日志、摘要与 r1 源码保留。

范围限制：mTLS、客户端进程、Unix RPC、TLS 提供方与持久账单真实运行，VM owner 使用明确的未来 profile 结构体夹具。没有运行真实 guest/vsock、签名 v7、生产 API main daemon、完整新离线包或同候选 KVM。QEMU 无网卡、TCG、1024 MiB，只证明组件功能，不证明 64 MiB 密度或性能。完整 CI 和真机待完整候选冻结后按策略执行，原启动、内存、mimalloc 真实业务 A/B、长稳等门禁不变。

按[回收规则](../ARTIFACT-RETENTION.zh-CN.md)，本段已删除诊断完成的失败展开产物 7 个，以及成功验收后的重复程序/QEMU 文件 16 个，估算共移除约 128.56 MiB 的分配空间；保留约 23.67 MiB 的逐字校验程序归档及必要源码、日志、清单。实际依赖、当前候选和现行门禁输入保留。两次宿主引用检查均无引用或权限遗漏。
