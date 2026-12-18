# 2026-10-29：OSv 原生产品任务通道第二轮验收

基线为 [ADR-0008](../adr/0008-osv-job-control.md)。本轮实现了独立 `firecracker-osv` backend 和镜像内 `osv-job-agent.so`：模块路径及 argv 不进入 boot args，而由 host 在 job 专属 jailer UDS 上用有界 `osv-job/v1` 帧发送。host 核对 24 字节 job ID、16 字节随机 nonce、长度、状态、单帧及 EOF 后，才转为现有 API 的 `osv-agent/v1` 结果。串口仅做诊断。

## 制品与本地检查

OSv 固定上游提交 `0e34e4dc2b278b7f64e4169abbf297b7de46fb6b`。`bash scripts/build-osv-native-agent.sh` 使用已有离线 Docker 构建环境通过，生成 64 MiB raw 镜像。真正运行所需的 kernel/image 保存在项目 [`assets/osv-native/linux-amd64/`](../../assets/osv-native/README.md)，`sha256sum -c SHA256SUMS` 通过：

| 文件 | SHA-256 |
|---|---|
| `kernel.elf` | `0d4894e92d1b7f5e468e03d75e211b9f4857239b0b789ad180ae1e773b622d47` |
| `rootfs.raw` | `e2a8dc54b0b462098a226b01e604ef78b54b79a17fe967ff928414c923029d1c` |

`go test ./cmd/... ./internal/...`、`go vet ./cmd/... ./internal/...`、guest C 的 `-Wall -Wextra -Werror` 语法检查、Python 验收脚本编译和 `git diff --check` 均通过。`go test ./...` 会把单独固定的 `osv-upstream/` 源码树也扫入，因其自带 `gccgo-example` 混合 C/Go 文件及 `golang-net-iterate` 的 vet 问题失败；限定路径的项目测试通过。Go 负向测试覆盖畸形类型、flag、身份、nonce、长度、尾随数据、超大帧，并用本地 UDS 模拟了主机交换和 ACK/EOF。

## 指定服务器真 KVM

在指定 x64 服务器用 Firecracker v1.16.1、jailer、只读 OSv rootfs、无 NIC、非 root UID/GID 220210 执行。每个测试任务启动独立 VM。`scripts/e2e-osv-job-agent.py` 直接使用产品二进制帧协议，最终镜像 7/7 用例通过：有效参数退出 7、业务拒绝退出 64、成功退出 0、stderr 捕获、128 KiB stdout 洪泛被 4096 字节总预算截断，以及非法帧 type/超大长度均在无结果帧情况下关闭连接并关机。正常用例验证 job ID/nonce 与 ACK/EOF，最终 fixture 和 cgroup 均不存在。首次扩展测试脚本误将合法截断 flag 视为非法头，已修正断言并完整重跑；产品协议实现未因该误判修改。最终原始结果 `results/2026-10-29-osv-job-control-r2/job-agent-result.json`，SHA-256 `3bc0eba6f0aaf2bf2a4d56dfefa7d3a7c7ae522f0801ae13cb93ef16a0015a1e`。

`scripts/e2e-osv-job-api.py` 在隔离 localhost 诊断配置中启动真实 Go API→manager→jailer→OSv VM→agent→镜像模块路径。doctor 就绪；最终 7 个任务通过：退出 0、退出 7/64、stderr、洪泛截断、后台线程持有输出 FD 后主函数完成、宿主 500 ms 超时后的再次成功。后台 FD 用例在约 253 ms 返回，未等待 10 秒后台线程。超时任务在约 642 ms 返回 `timed_out`；另一个 20 秒任务在 HTTP 客户端断连前实测 VM 进程和 cgroup 存在，断连后两者及运行目录均按时消失。主动 `abort()` 的 guest 在宿主 3 秒期限到达时返回 `timed_out`、`protocol_ok=false`，没有假成功；未列入允许清单的模块路径返回 HTTP 400。所有成功/业务失败任务结果按 API job ID 绑定，fixture 和 cgroup 均不存在。最终原始结果 `results/2026-10-29-osv-job-control-r2/job-api-result.json`，SHA-256 `d79f078e3db1ae6c3d3f0137208ae9b4561f3a4b582ca06613dab7b6577420f1`。

首次后台 FD 真机测试未通过：`osv::run_and_join` 在主函数返回后仍等待该 application 的后台线程，任务到 10 秒宿主 TTL 才结束。随后安全加载包装改用 `osv::application::run` 的 `post_main` 回调取得退出码，保留模块实例到 VM 关机；重编内核/镜像后，后台 FD、其余 API 用例及直接协议 5/5 全部复核通过。失败测试未计入通过数。

## 尚未关闭的门禁

本轮 API 是非生产诊断配置，由 root 直接运行 manager；**没有通过独立 launcher、签名 artifact manifest、mTLS/租户生产策略**。镜像内的 `/task-probe.so` 仅为固定测试模块，尚未证明 Python/Node/JVM 模板兼容。后台 FD 持有的单一用例通过，不代表所有后台线程/资源模式已覆盖；guest 崩溃仅验证 TTL 下 fail closed，未验证快速检测。畸形帧真机只覆盖两个样例；重放、压力长稳、独立安全评审仍待完成。`production=true` 继续拒绝 `firecracker-osv`；现有双架构离线 Linux 发布包不含该 OSv 诊断镜像。缺少续期证书仍阻止域名 TLS 验收。
