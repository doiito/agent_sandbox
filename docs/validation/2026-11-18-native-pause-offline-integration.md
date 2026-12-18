# 原生暂停的双架构离线候选集成

日期：2026-11-18；关联[ADR-0134](../adr/0134-native-pause-offline-candidate-integration.md)与[实施前自查](../reviews/2026-11-18-native-pause-offline-integration.md)。本批推进LIFE-03、REL-04、QA-01，原40项分母及5/9/15ms性能门槛保持。已公开的v2026.11.17不变，新版本仍是测试签名候选。

## 构建与整包身份

现有发布流水线已构建两架构完整包，使用项目内官方Firecracker/jailer 1.16.2。Linux基础、代码及x64 OSv科学模板共五套签名、SBOM和引擎摘要均独立验证。50条HTTP/native gRPC契约、原45条及已发布48条ABI基线、正确架构的静态ELF、有效期覆盖、91/75项实际载荷逐字绑定通过。配置显式保留`vm_execution_control=false`。

| 架构 | 载荷数 | 实际候选SHA-256 |
| --- | --- | --- |
| x64 | 91 | `1ab4db2538ca9130549fc589613ddc521dafcff4a153b93e8cbbe25d0d7c2108` |
| aarch64 | 75 | `0cc41a986467ba5cfbbaf6fb9ac058489ca465e0c8bb650b8f2a8d30b922301e` |

首次构建因代码镜像来源绑定仍引用旧SDK而被原校验拒绝，失败保持。随后用当前SDK真实重建两架构代码镜像，独立提取ext4内容并检查ELF闭包；实际文件清单、代码与推理profile与原镜像内容一致，新镜像字节摘要和来源记录按实际生成，未伪造旧身份。实际库、解释器、镜像与引擎继续存放项目资产目录。见[整包核对]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/package-verification-r1/receipt.json`）、[x64构建]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/build-amd64-r2/build-result.json`）和[ARM构建]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/build-arm64-r2/build-result.json`）。

## 本地断网安装

实际x64包在独立网络命名空间中通过16项检查，接口只有回环且无外部路由。91项文件、权限和安装后的载荷摘要全部匹配；测试候选默认不能激活，显式隔离切换及重复切换通过。chroot仅包含包内文件，四个服务入口、Firecracker/jailer、附带loader与库启动成功，包内mkfs真实创建ext4；安装的Python/Node SDK无需pip/npm即可导入。这里只证明离线包闭包及安装，不将帮助入口当作KVM业务验收。

前两次夹具失败分别为网络接口视图判断错误和60秒安装期限到达，原记录保持。修正网络命名空间检查、隔离切换目录与参数后，用可观察的同一安装进程完成验收；不修改应用延迟规格。临时安装副本经全宿主零引用检查后删除。见[16项收据]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/offline-install-amd64-r3/receipt.json`）。

## ARM整包功能

实际ARM包已通过无网卡全系统QEMU的54个命名组，使用候选本身的安装器、完整75项包以及项目内固定内核/模块。覆盖真实验签/安装、包内MCP、HTTP/HTTPS代理与不信任证书拒绝、v8推理模板实际验签、OCI导出导入、SDK字节核对、附带mkfs创建ext4、musl+mimalloc、guest协议/文件/监听、容量/模板目录、warm pool与宿主控制。输入与候选源码指纹前后保持，见[54组原记录]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/arm-package-qemu-r3/receipt.json`）。

这是当前仓库驱动的54组，并未逐项对齐已发布版本的65组扩展覆盖；可选的已安装OTLP专用探针本轮不存在，未登记其通过。推理夹具已补齐v8实际验签，避免当前模板被旧v7条件跳过。SDK导入执行只在前述x64检查，不以ARM文件摘要核对冒充ARM解释器执行；ARM KVM未执行。

原首次运行在交叉编译器镜像权限检查处结束，尚未启动QEMU；随后4GiB验证机因initramfs空间不足，实际安装失败，原33个通过组不替代完整验收。后续只将验证内存改为6GiB，包摘要、600秒QEMU时限及业务断言保持；不将QEMU功能运行时间用作KVM性能结果。

## CI与未完成范围

本轮[canonical CI]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/canonical-ci-r1/receipt.json`）实际运行一次，在文档检查遇到1307处历史证据链接缺失后失败，后续步骤未执行。历史E2B要求、分母和原SHA校验未改；源内容保持候选指纹。此前两个阶段的178项/14会话真实暂停资格保持其原输入边界，不能替代此次新整包的KVM与性能验收。

新整包尚需对齐原ARM扩展覆盖、指定机原功能矩阵、全目录混合模板与暂停场景、自己的四路线正式性能和补池观察、完整CI及正式重构/隐私门禁。ARM KVM、K8s与过期自定义域名TLS按用户决定继续暂缓；快照/E2B pause、资源/长稳与整体mimalloc收益仍按原范围跟踪。

## 回收与保留

本批已核对并回收约608MB失败stage的重复逻辑内容，另回收167MB与新包逐字相同的旧编译副本和121MB未启动QEMU的失败夹具文件。数据均为逻辑字节，不能直接当作实际释放块数，也不重复计入更早磁盘基线。独有失败输出、原始诊断、当前两架构包与真实依赖保留。见[失败stage回收]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/failed-stages-retired-r1.json`）与[重复输出回收]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/duplicate-failed-outputs-retired-r1.json`）。

两套已结束QEMU目录另回收约3.87GB的tmpfs逻辑文件，不计作项目盘释放。37个不同的非秘密输入对象已按内容去重归档并逐项核验，原通过/失败日志保留；临时凭据与包含凭据的initrd不归档。见[QEMU回收]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/qemu-staging-retired-r1/receipt.json`）。

上传前隐私检查以[实际扫描收据]（未随公开源码上传，原路径：`../../results/2026-11-18-release-integration/privacy-r2/receipt.json`）为准：检查公开范围源码、两架构全部实际载荷与完整候选tar，真实运维口令只经隐藏输入传入扫描进程。私有资格记录、连接信息、测试密钥和原始历史不在GitHub上传范围内，本批未执行上传。
