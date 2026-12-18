# 第二轮自评审：准入持久性和进程收尾

本轮设计基线为 ADR-0005，工作树保留第一轮修复和证据。上轮归类为 progress：已经产生代码、设计文档和指定机器真实运行证据；没有仍在执行的 VM 测试需要等待。

## 实现前审查

| 项 | 原代码证据/影响 | 本轮约束与验证 |
|---|---|---|
| RV-05 | linux-guest run_job 在主进程退出后直接 join 两个阻塞 pipe reader；后台/setsid 进程可持有 pipe 直到 host timeout。 | 非阻塞有界采集；主进程结束即收尾；全 guest kill 仅 PID 1；host 测试仅自身 process group。 |
| RV-06a | AuditSync 仅在 Manager.Run 后执行；slog 不向调用方暴露 write 错误，fsync 成功也不能证明先前 write 成功。 | 显式 writer 检查 write/short-write/sync；前置持久准入；I/O 失败锁存；backend 零调用的负向断言。 |
| RV-06b | manifest 只在 NewManager 校验一次，Doctor 把 artifacts 恒定报告为通过。 | 缓存已认证窗口并在 Run/Doctor 校验；runtime unavailable 映射 503；不在每个请求重新 hash 镜像。 |
| RV-08 | Type=simple 只表示进程已创建，API 可先于 launcher socket 启动。 | Type=notify，主进程在 socket 和审计就绪后发送 READY；一次同时启动、无自动重启的真机断言。 |

实施前风险：不能在 host 单元测试里测试 kill(-1)；不能把在 test helper 中报错当作 VM 从未执行的证据；必须检查 audit 后端实际调用次数。审计错误恢复要求重启，禁止一次成功 sync 擅自清除前次 write 丢失状态。已有任务与新准入的有效期语义须按 ADR-0005 区分。

新增 RV-09：input staging 在创建文件前把目录改为 0555，且 mkfs 前将 image 设为 0400，依赖 root 的 CAP_DAC_OVERRIDE，普通 CI runner 会失败。修复为私有 0700 暂存、格式化前应用只读元数据、格式化后 image=0400，并删除原始输入暂存。以 nobody 用户运行相关集成测试通过。

## 修复复核

RV-05：改为非阻塞双流采集、主进程终止检测及 PID 1 全 guest 收尾；host 测试只清理自己的进程组。Rust 6 项通过，真 KVM 后台 pipe/setsid 后代用例通过；env/cwd/stdin 和完整流式接口仍在 EXEC-01/02 跟踪。

RV-06a：显式 writer 检查 write/short-write/fsync 并锁存失败。测试证明前置失败时 backend 调用数为零，完成失败后拒绝确认及下一任务；真机 ENOSPC 4 项通过。审计有 16 个准入/15 个完成或拒绝，恰好 1 个注入故障任务为结果未知。启动增加不完整尾记录检查，真机拒启且保留原文件。远程归档和 API 级拒绝审计仍待交付。

RV-06b：Run/Doctor 检查已认证 manifest 的运行时窗口；过期/未来窗口不调用 backend 且 HTTP 503 回归通过；未做真实长期等待过期演练。

RV-08：Type=notify；指定机器只启动 API unit，由 Requires 拉起 launcher，两个 unit NRestarts=0，API 执行不早于 launcher ready，验证通过。

CI 同等检查通过，新增尾检查后对 Go 全 sandbox race/vet 复核通过。完整范围见[第二轮验证](../validation/2026-10-29-r2.md)。本轮未重复未修改的 OSv guest 基准，未放宽 host swap 门禁。
