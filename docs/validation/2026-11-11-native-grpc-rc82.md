# rc82 原生 gRPC 离线候选验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

`2026.11.11-rc82` 的 x64 和 aarch64 测试签名包包含同一套 45 个原生 RPC、命令输出流和端口双向流。签名载荷交付 `.proto`、编译描述符、独立使用说明和六个静态链接 Go 模块的许可证声明。两架构 API 和安装器均为静态 ELF。构建机使用项目内固定 protoc、Go 插件和 vendor 源码，目标机安装时无需这些构建工具。 [ADR-0088](../adr/0088-native-versioned-grpc-control.md) · [实施前自评审](../reviews/2026-11-10-native-grpc-control.md) · [构建与验签收据]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-candidate-r1/receipt.json`）

| 验收 | 结果 |
| --- | --- |
| 完整 CI | 离线通过。契约生成、ABI、Go 测试与竞态、Rust guest、musl/mimalloc 和原门禁审计均在同一轮运行。[CI 日志]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-candidate-r1/ci.log`） |
| x64 安装 | 以 umask `0077` 安装并核对全部 90 个文件。UID 65534 读取新协议文件并运行实际生产配置 API。独立 Python gRPC 客户端与 REST HTTP/1.1、HTTP/2 共用 mTLS 监听器，SIGTERM 后测试 launcher 的最后一项任务完整返回。[安装与进程收据]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-installed-amd64-r1/receipt.json`） |
| aarch64 QEMU | 同一签名包通过 58 组，保留原 55 组并增加非 root 读取签名契约、已安装 API 的 gRPC 调用和 18 个传输测试项。首轮两组网络测试在 loopback 启用前运行，补验以相同包和探针启用 loopback 后通过。全程无网卡。[首轮收据]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-arm-r1/receipt.json`） · [合并收据]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-arm-transport-r2/reconciled-arm.json`） |
| 指定机 x64 KVM | 同一签名包覆盖原 15 套夹具，逐项核对原有 516 个命名用例及 90 个安装文件。新增 44 个原生 gRPC 用例覆盖实际冷、热 VM 任务及会话、租户和配额、二进制文件、命令流、端口双向流和推理账单及防重放。完成后复查 17 个目录的服务、任务、cgroup 和临时凭据。[真机合并收据]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-kvm-packet/kvm-reconciled.json`） · [终态核对]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-kvm-packet/host-post-kvm.json`） |

阶段内的 Go 竞态检查通过 79 项。共享 HTTP/2 监听器的排空、流首帧取消及 response writer 回收在独立测试中复现并修复。提交头测试验证客户端在业务返回前已收到该头。 [竞态检查]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/race-r1.jsonl`） · [提交头回归]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/commit-header-r1.jsonl`）

真机端口探针初版漏传连接 ID，且把多行 Python 源码作为参数传入。现有命令参数校验拒绝了控制字符。最终探针先写工作区文件、用路径启动，并传入显式连接 ID。保留首轮已通过的 13 套，只对两个端口夹具使用同一签名包补验。 [首次失败]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-kvm-packet/regression-failure-observation.json`） · [第二次失败]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-kvm-packet/ports-r2/failure-observation.json`） · [定向补验]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-kvm-packet/ports-r3/terminal.json`）

回收三份旧失败测试 ELF 的展开副本、两架构打包目录和本地 x64 安装副本。扣除新增 QEMU 探针归档，按分配块估算项目盘净回收约 2.45 GiB。两份 QEMU 临时目录另回收约 2.80 GiB。指定机的两份失败安装副本按同一签名清单逐项核对并回收约 2.44 GiB。当前两架构签名包、安装器和实际依赖保留在项目目录。 [本地副本回收]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/retirement-rc82-copies/receipt.json`） · [QEMU 回收]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/retirement-arm/receipt.json`） · [指定机回收]（历史附件已缺失，原路径：`../../results/2026-11-10-native-grpc/rc82-kvm-packet/failed-duplicate-retirement.json`）

rc82 通过当前支持范围的功能验收。真实 KVM 的启动性能、长稳及原方案其余发布门禁继续跟踪，当前包为测试签名。 [需求跟踪矩阵](../REQUIREMENTS.zh-CN.md)
