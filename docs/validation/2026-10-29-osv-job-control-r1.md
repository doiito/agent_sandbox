# 2026-10-29：OSv 镜像内模块执行可行性门禁

按 [ADR-0008](../adr/0008-osv-job-control.md) 和[实施前自评审](../reviews/2026-10-29-osv-job-control.md)，先验证固定镜像内模块能否由 host 的 vsock 请求触发并把退出码经同一通道返回。此测试使用诊断协议和上游 `osv_run_app` 的固定路径调用；**不是产品 agent/API 绑定验收**。产品入口仍需安全加载包装、严格帧协议、输出捕获、取消与完整 E2E。

上游固定提交 `0e34e4dc2b278b7f64e4169abbf297b7de46fb6b`。检查 `include/osv/run.hh`、`core/osv_c_wrappers.cc` 与 `fs/vfs/kern_descrip.cc` 发现：OSv 有 `osv_run_app` C 导出，FD 表全局，C 包装在加载失败时断言；这些发现已写入设计与自评审。本轮只允许硬编码的 `/task-probe.so`，参数长度至多 32 字节。模块随只读镜像构建，不从 host 或请求中加载二进制。

`bash scripts/build-osv-native-vsock-test.sh` 离线构建通过，内核配置/导出符号检查通过；模块与 64 MiB raw 镜像重建后传到指定服务器 `validation-host`。Firecracker/jailer 真 KVM 测试 16/16 项通过，新增两项分别把 host 提供的参数传给真实模块并经 vsock 收到退出码 7（有效参数）和 64（无效参数）。串口的 `OSV_NATIVE_MODULE_RAN` 只作为模块实际运行的辅证，不作为任务结果来源。原有 1 MiB 信用窗口、8 条 guest 并发 flow、拒绝/超时等检查继续通过。

| 制品 | SHA-256 |
|---|---|
| `loader-stripped.elf` | `41b8a640de034e44a3a749ce4923cd5b0ba4d981b9f19cfc080d2288440cd5b3` |
| `osv-native-vsock.raw` | `53a51364d3c67ca97d0351a4b59162c7b8f9ba15d0863966f302b52a27b1cbc3` |
| `vsock-test.so` | `9dab349fe44b048a5830b73388b1a9cf1e0cf8f53977e67b1b88bbbb52f5e015` |
| `task-probe.so` | `e088d8cb199c2f4269501e889987909be0b3073ef65fde7d84a72823afd60d82` |

测试进程仍由 UID/GID 220200 的 jailer 运行，Seccomp=2、CapEff=0；memory.max=256 MiB、swap.max=0、cpu.max=`100000 100000`、pids.max=64。完成后 fixture 目录和 cgroup 均不存在。原始 JSON 在 Git 忽略的 `results/2026-10-29-osv-job-control-r1/e2e-result.json`，SHA-256 `017ba5026a703458de0ab21d5333f1bfdb15059dca5e0a0dd84823e6f1350691`。

第一轮证据证明固定签名镜像内模块可经原生 vsock 触发并返回退出码；它尚不证明未知路径错误安全、stdout/stderr 捕获、产品任务协议、API→launcher→VM 全链路、模板兼容或生产就绪。生产配置继续拒绝 OSv backend。

## 第二轮：有界安全加载 ABI

新增 [`osv_sandbox_run_module`](../../osv-native/include/osv/sandbox-run.h) 的内核 C ABI：只接受规范化绝对 `.so` 路径，至多 64 个参数、每项至多 4096 字节、合计至多 32768 字节；通过返回码区分加载失败与模块自己的退出码，不再让普通路径错误触发上游 `osv_run_app` 的断言。该 ABI 仍不能替代 agent 对签名模板的精确 allowlist；它没有为 OSv 单地址空间增加进程隔离。

重建内核/镜像后，在同一指定服务器的独立 r5 fixture 中执行 19/19 项真机检查：有效模块退出码 7、业务拒绝码 64、缺失模块返回 `-ENOENT`、路径穿越返回 `-EINVAL`，随后再次执行有效模块成功。原有传输并发、信用窗口、拒绝/超时、jailer 限额和清理检查继续通过。ASan/UBSan 协议属性测试 100000 样例通过。构建第一次因 C 头文件与 C++ 实现的异常声明不一致失败，修正后重编内核并完成真机复核；没有把失败构建计为通过。

| r5 制品 | SHA-256 |
|---|---|
| `loader-stripped.elf` | `d60a114d9cbe234d89b53446313eed0a9df1d6ad5f8e448d4346f4b0920e5d61` |
| `osv-native-vsock.raw` | `804ff94566b625015fe05c2d0bfef1f99907cc5732edb61653c71aa5be6493d2` |
| `vsock-test.so` | `300bd569d37a2db4c7def1a5b553f38824a864b050e0e4745a2467de1f27fbdf` |

原始结果 `results/2026-10-29-osv-job-control-r1/e2e-result-r5.json`（Git 忽略）SHA-256 `805a7e4644dd02bd5bf3ab7f04f439716a8439001e113c40a1daa1e856f81f3e`，`ok=true`、19 项检查、fixture/cgroup 均不存在。输出捕获、完整产品帧协议、任务身份绑定、API→launcher→VM 链路与模板兼容仍待实现，生产门禁未放宽。
