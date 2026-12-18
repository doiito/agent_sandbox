# 2026-10-29：生产配置根信任拒启验收

按 [ADR-0002](../adr/0002-host-enforced-isolation.md) 和 [RV-09 自评审](../reviews/2026-10-29-reliability.md) 推进。生产配置是 `production`、制品公钥、租户策略和 TLS 路径的根信任输入；改动要求正式 API unit 显式传 `-require-production`，并在读取 `production=true` 文件时验证原始绝对路径逐级无符号链接、root 所有、组/其他用户不可写。诊断配置仍可在未传该参数时使用。

定向 Go 测试验证受信系统路径、非绝对路径、可写文件、可写父目录、符号链接、非生产配置被强制模式拒绝，以及不强制时诊断配置仍可加载。`go test ./cmd/... ./internal/...` 与 `go vet ./cmd/... ./internal/...` 通过。

指定服务器使用验证专用静态 API 二进制，SHA-256 `a9c9f547d3b10217c0e9c1b98c8af248b791dcdd6e8122ebde17388442d8b5d7`。`scripts/e2e-config-trust.py` 检查 4/4：诊断配置在 `-require-production` 下退出 1、用户目录生产配置退出 1、符号链接生产配置退出 1、更新后的生产 API unit 通过 `systemd-analyze verify`。验证脚本创建的符号链接已清理；未启动监听或修改正式服务。原始 JSON 位于 Git 忽略的 `results/2026-10-29-config-trust/config-trust-result.json`，SHA-256 `6db8af3485e1f44a5bb1680f59d2584c63d99691e7353b057851cb629d77b380`。

本项验证的是配置入口的失效关闭，不代替签名制品、mTLS、OSv 生产链路或有效域名证书验收。
