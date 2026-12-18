# 精确客体监听超时：忙轮询复现与定向功能验收

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0107](../adr/0107-precise-vsock-accept-timeouts.md)及[执行前自评审](../reviews/2026-11-12-precise-vsock-accept.md)，将 Linux guest 共用 accept 函数的整数毫秒 poll 改为保留正剩余时间的 ppoll。原绝对截止、1s 单次上限、CID2 校验及 5s 收发超时不变；原控制帧写入、CPU/内存配额和补池策略保持。当前完整功能发行基线仍为 rc86，本改动尚未进入新完整候选。

## 机制证据

检查程序从原/新 `main.rs` 快照逐字提取实际 accept、地址和套接字超时函数，证明只改变等待表达式。计数 shim 直接转发真实 libc poll/ppoll；CPU 另测不含 shim 的原函数，避免将计数开销当作收益。

| 每段等待，共 8 次 | 原零超时 poll 次数 | 新 ppoll 次数 | 新零超时次数 |
| --- | --- | --- | --- |
| 250µs | 14840 | 8 | 0 |
| 25ms | 43568 | 8 | 0 |
| 100ms | 51349 | 8 | 0 |

原函数将不足 1ms 的剩余时间截为零，循环在绝对截止前持续 poll。新函数保留正 timespec，所有计数窗口均未发现零超时、超出 1s 或时间回退；注入一次 EINTR 后为两次 ppoll，并重算同一绝对截止。此为错误注入检查，不冒充真实内核信号测试。

无 shim 的 A1/B1/B2/A2 每组执行 40×25ms + 10×100ms。原两组合计线程 CPU=91.4144ms，新两组=1.5505ms，减少 98.30%；每个实现合计等待约 4s，新函数的有界调度超出截止也照实保留。它证明本机空闲等待成本减少，不能直接推导 microVM warm 分位数、整个 guest CPU 或 mimalloc 收益。[完整机制回执]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-poll/r1/mechanism-receipt.json`）

## 功能与构建

| 检查 | 结果 |
| --- | --- |
| 新边界用例 | 4 项通过：已过期截止不访问 FD，空监听含亚毫秒等待，非 socket 错误返回，非 vsock peer 被关闭且不延长截止。使用 Linux abstract Unix 地址，无磁盘 socket 残留。 |
| 受影响 guest | 原 88 项加新 4 项，共 92 项通过；原 6 项环境检查忽略；all-targets clippy 通过。 |
| 双架构 musl | x64/aarch64 锁依赖断网编译，readelf 核对架构和无动态解释器；实际 mimalloc C3.3.2 / secure=4 与源锁检查通过，未新增依赖。 |
| ARM 无网卡 QEMU | 新 ARM 测试程序实际运行 7 组/14 项，其中新 accept 4 项、原 pristine 5 项及原协议/会话 5 项；正常退出。它验证 ARM 编译功能，不冒充 ARM KVM 或整包 59 组。 |

[定向验收回执]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-poll/r1/acceptance.json`）、[guest 检查]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-poll/r1/host-receipt.json`）、[构建]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-poll/r1/build-receipt.json`）、[QEMU]（历史附件已缺失，原路径：`../../results/2026-11-12-precise-vsock-poll/r1/qemu-receipt.json`）。分配器检查最初参数误用 --output 的退出保留在验收回执，改用工具实际 --report 后两架构均通过，无需重编。

x64 ELF SHA-256：`e879b4c386c6932ef06631983c140498f705cc9a02bd977f22b10a731f568538`；ARM ELF：`b867f6812c5290591f74aeca47daa5476771e7f51ea4c4172959818c4cee176a`。新源文件仅含测试；原 1241 项程序输入仅 main.rs 改变，其他 1240 项保持。实际 ELF、源码与依赖证据存项目目录，/tmp 仅编译缓存。

## 后续与门禁

后续[实际 API ABBA](2026-11-12-precise-vsock-api.md)已完成，532 次请求全部成功，真机空闲 VM 平均 cgroup CPU 由 5.2685%→1.2396% 核，下降 76.47%，两次 B 一致；保留修正进入完整新候选回归。新函数短窗 warm=3.299/9.473/18.230ms，未达标；原 rc86 正式千次仍为 3.341/8.281/14.481ms，当前目标保持 **p50≤5、p95≤8、p99≤10ms**。

每函数短窗不登记千次门禁，原四必要路线、40 项需求、一次领取/隔离/恢复、资源/长稳、整体 mimalloc 收益和正式发布条件继续开放；K8s 继续暂缓。
