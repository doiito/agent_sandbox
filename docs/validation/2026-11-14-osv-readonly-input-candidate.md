# OSv只读输入与rc90候选验收进度

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

用户已要求此次发布补齐OSv只读输入。实际实现使用签名`input-files-v1`、OSP2一次性prepare和VM私有MNT_RDONLY输入树，覆盖warm、启池profile miss cold和完全关闭池的cold；旧OSP1模板保留原能力边界。最多64文件、512KiB数据、32KiB总路径及1024字节单路径，文件0444、目录0555。实际依赖、源码和发布件都在项目目录，`/tmp`仅用于验证副本。

实际OSv组件KVM验收已通过43项，包含源传输buffer释放后的完整读取，以及路径/fd截断、所有权、链接和跨挂载改动拒绝。首轮发现并修复了原VFS的truncate、chown及失败link清理问题，随后补齐ftruncate；原失败日志均保留。[组件独立证据]（历史附件已缺失，原路径：`../../results/2026-11-14-osv-input-mount-kvm/verified-analysis.json`）绑定当前kernel SHA `9f67aab148fc73962d0df36c9ef37450b7b17642bb951f77bef86d727d80b981`。

## rc89输入验收与后续产品修复

rc89实际生产API链的只读输入已独立核对：cold 24项、warm 25项、21个唯一任务和VM，包括二进制/中文/空文件、同时最大预算、16项改动拒绝、双租户、SDK、prepare后断连取消、超时及后续空树。完全关闭池的cold没有创建pool事件；warm领取的是已有ready VM，640MiB profile miss走cold。[输入证据]（历史附件已缺失，原路径：`../../results/2026-11-14-osv-input-candidate/input-verified/verified-analysis.json`）保留原失败任务和17项已通过cold检查，剩余cold定向补齐，没有重放那6个已通过任务。

夹具迁移曾出现审计路径、共享模块导入、空stdin presence和403拒绝预期错误，分别保留失败后修正。OSv省略stdin与显式空stdin不同；需要读至EOF的工作负载必须显式发送空输入，符合ADR0026。

随后原模板目录回归的500ms超时发现产品竞态：实际socket截止时间到达时，context定时回调可能尚未执行，结果被误分类为protocol_error。rc89原失败InvocationID为`7d2423d4f56c4317b6feb02b5b643d63`，没有重放或覆盖。[定向证据]（历史附件已缺失，原路径：`../../results/2026-11-14-prepared-deadline/r1/receipt.json`）用真实pipe截止时间稳定复现，再验证准备/执行截止、提前传输错误、截断及调用方取消，相关race回归通过。

修复仅在共享prepared job结果分类中补查绝对context截止时间，保留已观察到的取消；不重试执行、不延长期限。修复形成独立rc90候选，不把rc89结果改记为rc90。

## rc90已完成部分

[构建和本地验收收据]（历史附件已缺失，原路径：`../../results/2026-11-14-prepared-deadline/build-local-acceptance.json`）记录3808项冻结输入，一次完整canonical CI通过，构建前后无变化。双架构测试签名离线包及其独立bootstrap均已构建并验签，SDK、接口契约、6项Go模块清单及5个签名profile的SBOM检查通过。

| 架构 | 项目内离线包 | SHA-256 | 载荷文件 |
| --- | --- | --- | --- |
| x64 | `dist/osv-sandbox-2026.11.14-rc90-linux-amd64.test-signed.tar` | `779822912e5b78c79ae45c19539241c411f33d440dadf5b75aa57007a67766ff` | 91 |
| aarch64 | `dist/osv-sandbox-2026.11.14-rc90-linux-arm64.test-signed.tar` | `ed68987e2ebeff8ef4e3802c071d476b1dc623bae3d5790dea00c4d0e90125f7` | 75 |

x64在0077安装umask后通过非root读取和实际mTLS进程验收：REST 1.1/2、独立grpcio客户端、45个描述符方法、客户端证书要求、类型化鉴权、退出排空及清理。该本地过程不声称执行了VM。

aarch64已在无网卡QEMU/TCG中一次通过全部62组，含安装运行、实际Linux guest、mimalloc、SDK、gRPC、文件/命令/代理及新OSv host协议和截止时间回归。它不声称执行了ARM OSv guest或ARM KVM；后者按用户要求暂不验收。

106上已完成同一rc90包的模板目录cold/warm两套，原500ms检查通过；新只读输入cold/warm两套和推理四套也已通过。通用回归和OCI原套继续执行，整批仍待独立收据、原始回包/审计及零残留复核。

## 尚未发布

本文件是阶段记录。rc90池生命周期、签名到期/轮换和最终四路线各1000次启动性能仍需完成，warm限值仍为p50/p95/p99 **5/9/13ms**。不借用rc87性能或rc88池检查宣布rc90通过，也不以旧unsupported输入拒绝代替新只读证明。原40项需求及其余未完成验收继续跟踪，K8s暂缓；没有宣布正式发布。

已核对SHA及无进程引用后清理旧镜像、失败staging和重复安装件，唯一日志/元数据/失败证据先归档。本地三批移除文件分配量约4.77GiB，106的5个失败安装副本约6.10GiB；这是清理量，当前构建和验证会另占空间。签名包及实际项目依赖保留，清理记录位于`results/2026-11-14-osv-input-cleanup/`。
