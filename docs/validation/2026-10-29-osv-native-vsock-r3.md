# 2026-10-29：OSv vsock guest 并发定向验收

基线为 [ADR-0006](../adr/0006-osv-native-vsock.md) 和[自评审](../reviews/2026-10-29-osv-vsock.md)。此前的 8 个 host 同时建立连接由 guest 单线程逐个处理；本轮增加固定 8 个 guest 工作线程分别主动连接 host，host 屏障等待全部连接发来标识后才放行，因此 8 条 flow 确实同时存活。每条 flow 传送 64 KiB 带独立模式的数据并核对回执。测试仍为原生 C 诊断模块，不是产品 agent。

固定 OSv 上游提交 `0e34e4dc2b278b7f64e4169abbf297b7de46fb6b`；对 overlay 应用、C 语法检查、Python 语法检查和 `bash scripts/build-osv-native-vsock-test.sh` 通过。内核配置/导出符号检查通过；本轮驱动代码未改动，诊断模块和 raw 镜像已重建。`bash scripts/test-osv-vsock-protocol.sh` 的 ASan/UBSan 及 100000 个确定性属性样例通过。镜像在指定服务器 `validation-host` 的独立 Firecracker/jailer fixture 中运行。

| 制品 | SHA-256 |
|---|---|
| `loader-stripped.elf` | `41b8a640de034e44a3a749ce4923cd5b0ba4d981b9f19cfc080d2288440cd5b3` |
| `osv-native-vsock.raw` | `4d333009f1dd6bd8a8eb8c1c9b6d836c4b5f34330b8c25f5a3be44a9429255e1` |
| `vsock-test.so` | `2aa7c4863ea98992325885d2f0069460b90b74b96c10d5e91bb694864eed4f3d` |

真机结果 `ok=true`，14 项检查通过。新增的 `guest-eight-parallel-flows` 已通过；原有 1 MiB 跨信用窗口回显、8 个 host 同时连接、双向建立、拒绝端口/连接、接收超时、半关闭等定向项也通过。jailer 实测 UID/GID 220200、Seccomp=2、CapEff=0；memory.max=256 MiB、memory.swap.max=0、cpu.max=`100000 100000`、pids.max=64。VM 结束后 fixture 目录和 cgroup 均不存在，原始结果含 `VSOCK_DONE`。原始 JSON 在 Git 忽略的 `results/2026-10-29-osv-native-vsock-r3/e2e-result.json`，SHA-256 `b8ebf6e183ceb330fcf254fb09d599bfe75306758e2a09d9d2f26e8f73e2c197`。

本轮仅对受影响的 OSv 通道做定向构建和真机回归，没有重复离线包、Linux API 或完整 CI。transport reset、畸形 virtqueue 帧、持续压力和产品 agent/API 绑定仍未验证，OSV-01 继续保持部分完成。
