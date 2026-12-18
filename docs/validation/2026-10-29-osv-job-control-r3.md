# 2026-10-29：OSv argv 边界与畸形帧真 KVM 验收

基线：[ADR-0008](../adr/0008-osv-job-control.md) 与[实施前自评审](../reviews/2026-10-29-osv-job-control.md)。本轮修正了 host、guest parser、模块加载 ABI 的参数边界不一致：最多 64 个用户参数，加 `argv[0]` 后最多 65 项；所有 argv 字符串含模块路径合计最多 32768 字节。

## 构建与本地验证

固定上游提交 `0e34e4dc2b278b7f64e4169abbf297b7de46fb6b`，`bash scripts/build-osv-native-agent.sh` 离线构建成功。真正运行的两个资源已更新到项目 [`assets/osv-native/linux-amd64/`](../../assets/osv-native/README.md)，不依赖 `/tmp`：

| 文件 | SHA-256 |
|---|---|
| `kernel.elf` | `78e4993ce81d93f06fa4f692e18a28f5a2840cd200f64a2f426287fed3db38d8` |
| `rootfs.raw` | `ccca9ce56451a6e112c516350e7a3db08c9b6a79b2f0721feb0bf5b01058ac55` |

`sha256sum -c SHA256SUMS` 通过。新增 Go 边界回归检查 64 个用户参数可编码、65 个拒绝，以及含模块路径恰好 32768 字节可编码、超 1 字节拒绝；API 准入与帧编码同界。项目 `scripts/verify.sh ci` 退出 0，包含 Go test/vet/race、Rust test/clippy 与构建；测试模块 `gcc -Wall -Wextra -Werror -fsyntax-only` 和 Python 验收脚本语法检查也通过。

## 指定服务器真 KVM

在用户指定的 `validation-host`，非 root SSH 登录后将上述镜像、kernel 和本轮 Go API 测试二进制传入隔离测试目录；服务器端 SHA-256 与本地匹配。`scripts/e2e-osv-job-agent.py` 以每任务新 Firecracker/jailer/只读 OSv VM 执行直接协议矩阵 **18/18**：正常任务、业务拒绝、成功、stderr、输出截断和 64 参数边界 6 项通过；非法 type、超长帧、magic、flags、保留位、大写 job ID、零超时、超限捕获、超限参数数量、路径/参数 NUL 与尾随字节 12 项均无结果帧并关闭连接。每项检查 UID 和 seccomp；最终测试目录与 cgroup 均不存在。原始结果 `results/2026-10-29-osv-job-control-r3/job-agent-result.json`，SHA-256 `330ac7bcd7d14a7d0ef45992494336c2c1ec233451a6b5dff36da12845c36c8f`。

`scripts/e2e-osv-job-api.py` 的真实 API→manager→jailer→OSv VM→agent 路径 **8/8** 任务通过，新增 64 参数模块返回 `OSV_NATIVE_64_ARGS_OK`。65 个用户参数和总 argv 字节数越界均在 HTTP 400 准入阶段拒绝；原有超时、客户端断连、guest 崩溃与恢复检查仍通过，最终测试目录与 cgroup 均不存在。原始结果 `results/2026-10-29-osv-job-control-r3/job-api-result.json`，SHA-256 `c1a2427785282d73b3270b66d8653cad5aad25da43bb8ab3bdf7ab8bf0512095`。

本轮仍为诊断 API：没有独立 launcher、签名 OSv artifact manifest、生产 mTLS/租户策略或多语言模板兼容矩阵。直接协议中的畸形帧扩大了覆盖，但不等于 fuzz、长稳、独立安全评审。`production=true` 继续拒绝 `firecracker-osv`。
