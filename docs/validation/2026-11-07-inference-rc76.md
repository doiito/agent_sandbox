# rc76 推理离线候选：包与 ARM 通过，KVM 拒绝

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

本轮将 [v7 实际镜像](2026-11-07-inference-v7-images.md)接入完整双架构离线构建，对应[实施前自评审](../reviews/2026-11-07-inference-offline-candidate.md)。rc76 是测试签名候选，**未替换 rc75 功能基线**；真实 KVM 查账失败阻止验收，修复按 [ADR-0082](../adr/0082-guest-inference-observation-admission.md)继续。

完整 CI 冻结 896 输入，用时 193.485 秒通过；保留源码快照及[收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc76/ci-receipt.json`）。首轮受限命名空间不允许 Unix socket，保留失败后在宿主重跑同输入。缺失可选 go.sum 的冻结脚本问题发生在 CI 开始前，独立保留。

| 候选 | 文件数 | SHA256 |
| --- | --- | --- |
| [x64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.11.07-rc76-linux-amd64.test-signed.tar.gz`） | 81 | `892c343698b7ec97e88aa393ae037f7035f198fbcac31cb38a89c706e6ab062c` |
| [ARM64]（历史附件已缺失，原路径：`../../dist/archive/osv-sandbox-2026.11.07-rc76-linux-arm64.test-signed.tar.gz`） | 66 | `c99e9c6aa5c5211f927c70cf90f43732c1812d9e528077c2def4767716656f36` |

双层签名、实际 SDK 文件、五套模板的签名/镜像/BOM及官方 CycloneDX schema 均通过，见[构建收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc76/build-receipt.json`）。Linux 基础模板继续为 v6；代码与 x64 OSv 模板显式 v7。`RELEASE_INFERENCE=1` 要求 proxy、代码模板及明确选定的 SDK 资产，不升级旧镜像。Node 文档校验器补齐打包时相对链接改写的精确校验；SDK 源码和已生成 x64 包字节未变，继续验签同包。

ARM 实际包在无网卡 QEMU 完成 **50 组**检查：[收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc76/qemu-r3-receipt.json`）、[串口日志]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc76/arm64-qemu-r3.log`）。包含验签/安装、已安装 v7 模板的生产验证器、账单/推理 root 函数、MCP、普通代理/TLS、mimalloc、shell、文件、pristine/pool、配额及生命周期。6144 MiB 是容纳完整发行包的验收 VM 内存，不能算生产任务内存、64 MiB、性能或 ARM KVM 证据。未在此 VM 内启动 Firecracker 的生产签名 guest。

ARM 夹具先后修正 Cargo JSON 读取器提前关闭管道、漏带 inference-sdk.json 及过长 Unix socket 临时路径；后者继续挂载同一 ext4 到短路径 `/w`，没有放宽产品校验或改为易失 ledger 生产证明。保留三轮结果和驱动。原 CI 之后的文档验证器与 QEMU 辅助输入变更是验证修正，见[差异]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc76/validation-adjustments.json`）；已发布候选载荷保持上述摘要。

服务器通过已授权 SSH 实际接收 88 MB 压缩增量，依照校验过的 rc75 字节重建完全相同的 x64 包，再逐文件安装到隔离 systemd 夹具。使用真实 root launcher、非 root API/出口、无外网 namespace 与私有本地 TLS 模型。首轮 cold 观察器误读可选 warm lease 字段，修正为 root 持久 inference binding、PID/启动时间及实际 VMM 检查。观察修正保留原失败结果，不修改候选。

第二轮实际 Python guest 已通过普通推理和 420011 字节 UTF-8 大响应，第三次模型超时后持久记为 uncertain，完整保留预算；随后的 guest GET bill 在旧代理槽位释放前被 `egress_busy` 拒绝。SDK 严格帧检查将普通代理错误识别为协议异常，不能完成脚本。[真实审计]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc76/actual-kvm-failure-egress-audit.jsonl`）记录了成功、取消、拒绝及任务关闭；[KVM 收据]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc76/kvm-inference-r2-receipt.json`）为失败。后续 Node/MCP、Linux warm、OSv cold/warm 及完整相关回归尚未执行，不计为通过。

根因是 guest bill/policy 在解析保留路由之前占用模型/网络工作并发。新增真实 UDS 满载回归在原代码稳定复现，修复见[观察通道验证](2026-11-07-inference-observation.md)。宿主产品代码已经变化，须新候选完整 CI、ARM 真包及同包 KVM；不能把组件修复套在 rc76 上宣称验收通过。

本轮已清理被完整包替代的两个 v7 stage，保留 12 份不同的元数据并核对 41 份重复字节，净回收约 1.09 GiB；三套结束的 QEMU 副本保留六个去重程序对象及全部日志，净回收约 3.56 GiB。两批合计约 **4.64 GiB**，见[stage 回收]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc76/prior-stages-cleanup/receipt.json`）和[QEMU 回收]（历史附件已缺失，原路径：`../../results/2026-11-07-inference-rc76/qemu-cleanup/receipt.json`）。当前镜像、真实库、rc76 包与 rc75/rc74/rc70 保留。服务器第一轮已诊断的失败安装副本同样核对包与进程后回收，结果日志保留。

API-04、同候选实际功能及原性能、64 MiB、allocator A/B、长稳和正式发布门禁继续开放。K8s 与过期公共域名证书按用户决定暂缓，测试 CA 不能作为域名验收。

历史包已无损归档，表中原tar摘要保持不变；安装前用 `python3 scripts/restore-release-archive.py <原tar文件名>` 恢复。见[归档说明]（历史附件已缺失，原路径：`../../dist/archive/README.md`）。
