# 单次持久归属提交的宿主优化诊断

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

[ADR-0091](../adr/0091-single-durable-pristine-checkout.md)已实现宿主领取路径的单次持久提交。领取期间在内存绑定完整原始 lease 和请求身份，guest 确认准备完毕后仍同步写入 active 归属并完成审计才交付。恢复一律销毁遗留 VM。此轮证实暖启动领取延迟下降；尚未完成新候选的正式发布验收。

新增用例先在原实现上运行，warm/cold 两个“prepare 期间保留原持久身份”用例按预期失败。改动后先通过 74 项定向检查，随后受影响的 sandbox、launcher、API 包普通及 race 各通过 930 项，vet 通过；每轮 8 项环境或辅助进程用例跳过，未称这些跳过项已在本地验证。新增检查覆盖最终提交失败后的销毁、恢复不复用已准备 VM、完整 lease 的 instance/created 等字段篡改。[旧行为]（历史附件已缺失，原路径：`../../results/2026-11-11-single-durable-checkout/old-behavior.json`）、[宿主检查]（历史附件已缺失，原路径：`../../results/2026-11-11-single-durable-checkout/host-checks.json`）

原/新宿主完整源码闭包、工具链和静态二进制保存在项目 `assets/host-comparisons/rc84-checkout`。原 x64 launcher 与 rc83 已验收 launcher 逐字相同；新 x64/aarch64 静态 ELF 均编译通过。诊断包只替换 launcher 和三个模板对应的 SBOM/签名清单，90 项载荷中的其余 80 项保持原字节，guest、kernel、限额与协议保持。实际签名包摘要为 `8093fea8b32164c34d68d7d03c801c75dadea6fdd59c6a7ef4e152ab46e5cb9b`；此包没有替代 rc83 完整功能基线，也没有宣称新宿主 ARM QEMU 已验收。[受控构建]（历史附件已缺失，原路径：`../../results/2026-11-11-single-durable-checkout/host-builds.json`）、[包校验]（历史附件已缺失，原路径：`../../results/2026-11-11-single-durable-checkout/comparison-package.json`）

## 指定机真实 KVM 对照

106 服务器执行原/新/新/原的 ABBA 顺序，Linux shell 与 OSv Python 分别固定自己的任务、内存及 1 vCPU，使用原有 1 秒健康检查和正常持久目录。每臂 5 次预热、128 次正式请求，共 1024 次正式请求与 40 次预热；均使用不同 VM，采样任务零失败。启动计时包含持久准入、guest 准备、最终持久归属和审计，与之前口径相同。

| 路线/宿主 | 正式样本 | p50 ms | p95 ms | p99 ms |
| --- | ---: | ---: | ---: | ---: |
| Linux 原实现 | 256 | 4.758 | 5.791 | 6.412 |
| Linux 单次提交 | 256 | 3.989 | 5.151 | 5.589 |
| OSv 原实现 | 256 | 3.762 | 4.980 | 5.856 |
| OSv 单次提交 | 256 | 3.097 | 4.107 | 4.575 |

Linux 启动 p50/p95/p99 分别降低 16.2%/11.1%/12.8%，OSv 分别降低 17.7%/17.5%/21.9%。完整 HTTP 响应中位数 Linux 从 175.849 增至 180.840 ms，OSv 从 376.817 降至 376.375 ms；因此本轮仅证实领取启动路径改善，不能称完整任务普遍加速，也不是 mimalloc 真实收益证据。逐臂原始数据、90 项安装载荷、launcher 摘要、worker 输入/InvocationID、阶段之和、VM/job 唯一性和分位数均已独立复核。[独立分析]（历史附件已缺失，原路径：`../../results/2026-11-11-single-durable-checkout/verified-analysis.json`）

[ADR-0092](../adr/0092-warm-start-five-eight-ten.md)把当前 warm 门槛更新为 p50≤5、p95≤8、p99≤10 ms，10 项门禁检查通过。上述两条新实现路线数值满足该阈值，但各只有 256 次正式样本，宿主 production doctor 仍未就绪，故未登记为正式性能通过。cold、资源/长稳及完整原需求继续开放；后续须补每必要路线至少千次正式样本、宿主就绪及冻结候选的完整功能/一般安全验收。

## 失败记录与清理

原 Linux B1-r1 在准备阶段因包路径不属于隔离 upload 目录而失败，未产生性能样本或启动 VM。保留失败作业，复用已成功 A1-r1，采用同文件硬链接与新的 r2 作业 ID 完成其余七臂；没有重放失败任务。另保留准备器非 root 读取 root 日志被拒绝的观察记录，修正只读检查权限后继续使用同一冻结测量脚本。[八臂终态及原失败]（历史附件已缺失，原路径：`../../results/2026-11-11-single-durable-checkout/bench-terminal-r2.json`）

首份包因清单 JSON 不符合原 Go 校验器要求而拒绝，失败包可由保留的有效包加 90,671 字节差异精确重建，失败摘要和状态保留。后续 SBOM schema 校验缺少 iri-reference 校验器，改用项目已有验证环境，仅完成剩余验证，包字节未变。完整失败收据和日志均保留。

九套目录的最终独立复查确认服务 MainPID=0、无 VM/job、安装副本及临时凭据；仅在独占验证锁下移除无进程、无子目录且 populated=0 的空测试 cgroup，保留结果、签名包及上传硬链接。未更改宿主全局配置。[宿主终态]（历史附件已缺失，原路径：`../../results/2026-11-11-single-durable-checkout/host-post.json`）

本地删除经过核验的重复安装副本、可重建失败包及已归档的构建源码副本，估算回收 2,640,560,128 字节。实际库、源码闭包、静态二进制、原/新签名包和失败证据保留在项目目录。[清理收据]（历史附件已缺失，原路径：`../../results/2026-11-11-single-durable-checkout/retirement-local/receipt.json`）
