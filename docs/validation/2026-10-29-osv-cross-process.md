# 2026-10-29：OSv 签名模板跨进程 KVM 验收

本轮按 [ADR-0010](../adr/0010-osv-cross-process-preproduction.md) 增加仅用于验收的独立 API/launcher 入口。非生产 OSv 配置可以声明完整签名模板；manager 在启动和任务准入时验证模板。`production=true` 对 OSv 的拒启保持有效。验收二进制位于 `tests/`，未进入 x64/ARM64 离线包。

在指定 `validation-host` x64 服务器上，由普通 SSH 用户通过 `sudo -n unshare -n` 建立路由表为空的网络命名空间。root launcher 和 UID 999 的非 root API 作为独立进程运行，共用私有 Unix socket；API 只监听命名空间内回环地址，使用临时 TLS 1.3 mTLS 证书及租户 token 策略。launcher 使用已签名 OSv v2 模板、jailer、cgroup v2 和真实 `/dev/kvm`。测试结束后临时证书、token、配置、进程目录和 cgroup 均清理。宿主本身未物理断网，域名证书未参与验收。

| 证据 | SHA-256 |
|---|---|
| 测试签名 manifest | `4a6dff7e0b621f13381c71b6cc427af923a392f631d09308ad27d4dc1e3a8d29` |
| 本轮验收二进制 | `82d0ea74c64794baef39e73e59e6919dad49165de3fd0974c221fa5efc970c39` |
| `results/2026-10-29-osv-cross-process/result.json` | `6b21174e389e43cc3bb73f16fbddcac4efd708354b3f5551815b744eff0564bb` |

12/12 用例通过：签名错误拒启、OSv 生产门禁拒启、doctor、租户鉴权拒绝、未签名入口拒绝、模块成功与非零退出、宿主超时、root 同机 peer UID 拒绝、客户端断开后 VMM 清理、带租户身份的持久审计、任务目录无残留。`cleanup.fixture_absent=true`、`cleanup.cgroup_absent=true`。本地 `go test ./internal/sandbox ./tests/osv-preproduction`、`go vet` 和完整 `bash scripts/verify.sh ci` 通过。第一次 CI 在脚本运行期间被同步编辑，因读取到不完整脚本行退出；脚本稳定后完整重跑通过。

验收还需扩大到并发压力、模板兼容矩阵、独立安全评审以及正式发行签名。此测试使用临时 CA 和测试签名，不构成生产 OSv 激活或域名 TLS 验收。
