# 远程推理出口服务与 root 生命周期

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

日期：2026-11-07，API-04、NET-01、LIFE-01/02、REL-04。设计与自评审见 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)、[评审](../reviews/2026-11-07-remote-inference.md)。本段结果见 [phase receipt]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/phase-receipt.json`），只证明出口服务、root/内部协议和相关生命周期，完整远程推理需求尚未完成。

已实现可选 inference 持久存储配置、非 root 生产服务入口、独立 root 控制 socket、持久 grant 与关闭记录、主通道模型调用、认证账单查询和 root 导出/按摘要回收。main socket 的64个HTTP连接或模型并发槽满时，独立控制通道仍可关闭任务；关闭先阻止新调用、取消并加入该任务已进入的调用，再写关闭账单。关闭记录先到时迟到 bind 不能重新开放任务。

root 代理携带逻辑 task、物理VM和lease，guest 内层头不能改写。Manager 的真实代理附着入口、VM Destroy 和 orphan reconciliation 已接恢复意图：bind 前写 root 意图文件，确认关账后才删除 workdir；失败保留物理保留量并沿用 cleanup-failed。只有预留的新签名 profile 与租户许可同时满足时才附加推理标记；现行签名验证器尚不支持 v7，旧 v1..v6 不提升权限。当前没有公开 API/MCP/SDK 推理能力声明。

冻结175项源、程序、测试和部署输入，见 [摘要]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/inputs.json`）；每个检查前后均无摘要变化。

| 检查 | 结果与范围 |
|---|---|
| [定向 race]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/race.json`） | 推理、认证/租户、egress、guest/VM代理、warm pool、atomic warm claim、VM销毁和orphan恢复等202项测试/子测试通过；辅助子进程入口单独运行预期skip1，父测试实际执行SIGKILL。明确不运行KVM/内核专项 |
| [peer补验]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/peer.json`） | 普通服务身份/通道测试名称含Kernel，被前述skip表达式误排除；单独补验1项通过，未重复202项。合计203项，后续筛选改用精确的硬件专项名称 |
| [vet]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/vet.json`） | sandbox和出口CLI静态检查通过 |
| [双架构编译]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/arm64.json`） | ARM64静态测试ELF、[amd64实际出口程序]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/daemon.json`）均无INTERP，CGO_ENABLED=0 |
| [ARM64 QEMU]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/qemu.json`） | 无网卡TCG，40个推理核心/服务/意图测试及48个子测试，共88项通过；辅助入口预期skip1。[串口]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/arm64-qemu.log`）包含实际loopback HTTP/TLS、Unix服务及进程终止恢复 |
| [实际生产进程]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/process-r2/process-receipt.json`） | 实际CLI、production=true、UID65534、磁盘状态目录，12组通过；5次真实TLS提供方POST，含活动调用中SIGTERM及SIGKILL重启 |
| [既有代理进程]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/legacy-proxy/nonroot-process-receipt.json`） | 同一个amd64程序，推理配置缺省关闭，原非root生产HTTP/CONNECT代理8组通过 |

冻结amd64程序SHA256：`6f1f7b55506be043bde8e5842b8354caa8b980c8fa45365a6da1df367729a337`；ARM64测试ELF：`3d878fd594c33b7e80fc6e0fd90854ca939d3fa9f78f29557171fd5fb59fae73`。实际进程记录包括配置/策略/CA摘要、TLS版本、提供方请求计数、内核及工具版本。测试使用root拥有的配置、私有服务凭据和提供方CA，未使用用户域名证书。

生产进程验证了实际API服务UID经服务RPC可以读去敏策略，但不能创建grant或进入root控制listener；租户不能读其它租户账单。这不表示同UID主机服务之间的OS文件隔离。模型槽占用时账单查询与root close仍成功，取消后费用保留。SIGKILL恢复不重发已知ID，SIGTERM加入并持久化活动模型结果。策略撤销后root仍可关闭历史账单，原租户可读自己的历史；导出文件与目录同步、核对digest后才显式retire。

初次guest测试发现成功响应意外EOF，原因是hijack后的reader仍使用net/http的取消钩子，停止读监视会取消外层请求。修复为保留预读字节后分离reader，并定向复验新增guest及原GuestProxy/VMProxy。初次观察记录见 [故障说明]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/reader-fault-note.json`），后续冻结验证通过；没有降低正文、计费或超时限制。

实际进程的guest输入是root Unix升级后的HTTP协议；QEMU也执行Go服务/协议测试。它们不证明Linux PID1/OSv guest SDK、真实vsock、完整签名v7、公开mTLS/API/双SDK/MCP、离线发布安装、KVM、64MiB、启动性能或长稳。systemd新增StateDirectory及启动顺序已落文件，实际unit运行留到同候选部署验收。完整CI及两后端真实VM在完整候选冻结后执行，原性能门禁不变。

测试凭据/CA私钥与完成的进程workdir已由夹具清理；测试ELF和必要输入保留压缩归档，QEMU展开副本及启动容器在宿主引用核对后回收，见 [回收记录]（历史附件已缺失，原路径：`../../results/2026-11-07-remote-inference-service/retirement.json`）。当前rc75发行候选与真实依赖保持保留。
