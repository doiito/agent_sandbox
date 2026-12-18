# rc51：科学运行时来源、许可证与镜像内部 SBOM

本轮把固定解释器字节码核验接入常规构建，并为最终 Python 镜像建立逐文件归属、系统库包来源和许可证记录。一次完整本地 CI、指定 x64 服务器无路由 KVM 的 128MiB 功能、缓存及读取完整性验证通过。64MiB 完整科学任务仍 OOM/超时，版本覆盖、漏洞扫描与生产门禁没有关闭。

## 构建与来源

按 [ADR-0046](../adr/0046-runtime-component-provenance.md) 和[实施前自评审](../reviews/2026-11-02-runtime-component-provenance.md)，使用固定 builder image `sha256:02cb1ccd1dc3dc13dfe9fe5ba7dfc95428c2c43b2c4f7f47cfe761c3beef78e9`，为项目内独立候选重新执行常规构建。CPython 3.12.16、NumPy 2.5.4、pandas 3.1.0 的锁定源包及 wheel、系统库和最终文件都验摘要。编译器为 GCC 11.4.0，SOURCE_DATE_EPOCH=0；这不等于已证明任意路径下可重现构建。

15 个系统共享库与构建容器安装字节完全匹配，并归属到 13 个实际 dpkg 包。包版本同时对照原构建 provenance，不能用当前宿主版本替代来源。镜像加入各包 copyright 以及引用的 12 份 common-licenses，CPython/wheel 许可证继续保留。expat 2.9.0、mpdecimal 2.5.1、OpenBLAS 完整自报版本 `0.3.34.106.0`、LAPACK 3.12.0 和 HACL 来源均另有实际导出或锁定源码证据。

libgfortran、libquadmath 的确切源码版本仍未解析；SONAME 和编译器字符串不作为源码版本推断。额外静态 code-copy 审计标为 partial，vulnerability_scan_complete=false。没有将未知版本、未扫描或文件覆盖完整写成“无漏洞”。

常规构建以安装后的固定解释器生成 1,111 项 checked-hash、optimize=0 缓存，并在封存前用该解释器逐项核对重新编译的代码对象。源码、断言与文档保留；Linux 参考执行的 10 项 CLI 行为和缓存命中/失效、禁止 456 项源码重新编译的检查通过。v2 清单区分初始裁剪与最终允许的缓存，旧 v1 清单的验字节契约继续兼容。

实际编译输入的 12 份源码快照保留在候选 `build-inputs/`；后续导出器/验证器加固的摘要单独记录在冻结收据中，不把后改的工具冒充此前编译器输入。原 canonical 1,623 文件闭包未改；新源树清单列出 2,769 项文件/链接、227 项 ELF 依赖，另有清单自身。

## 最终镜像与 SBOM

独立只读解析最终 raw/ROFS，验证分区、表大小、inode、目录循环、路径与数据范围，直接流式计算文件摘要。最终实际镜像共 2,775 项文件/链接：源树及其清单 2,770 项，另有 `/etc/fstab`、`/etc/hosts`、`/etc/mnttab`、`/libenviron.so` 和 `/osv-job-agent.so` 五项基础文件。源树和镜像内字节、链接完全匹配。

Python 业务镜像通过显式 `OSV_JOB_AGENT_DIAGNOSTIC_IMAGE=0` 排除 `/task-probe.so`；native 诊断镜像的默认行为保留。ROFS 内 agent 是实际 strip 后的 `02cfb93e…41441a1`，外层 agent 制品仍为未 strip 的 `b004586e…c7c9e53c`，两者分别绑定实际构建文件与整镜像摘要，没有将合法 strip 差异误判为相同文件。

SBOM 在既有 rootfs 顶层组件内部加入 30 个运行时描述及全部 2,775 个文件/链接，OSv 基础支持文件与本项目 agent 分开归属。顶层白名单和签名校验保持不变。CycloneDX 官方 1.5 schema 及 SPDX/JSF 引用固定在项目，离线验证器禁止远端取 schema；本次结果为 2,815 个组件（含 metadata 应用与外层组件）、2,806 个依赖节点。文件覆盖完整，组件版本覆盖 incomplete，扫描状态 not performed。

测试签名候选：`dist/osv-python-science-rc51-linux-amd64-test`。

| 对象 | SHA256 |
|---|---|
| manifest | `f8ed7f2e20f91375d391ba4cd57fceb72b667df3f87bd179892e6cd7e7e9c96f` |
| SBOM | `6d00628bfb859632fa14dc5021a219f565b5d11543729e17efeb6fda4de72672` |
| raw 镜像 | `751113572c633fbc78d74e9d99da895adaf637b0c23c8e529514cd6c80cbd3eb` |
| v2 清单 | `7bd1f69c4b9e97961b4f03c7e53d710736a41a27a04631be2668711ac2541eaa` |

内核 `bec0d4e8…a9878`、agent、Python wrapper 和宿主 API/launcher/VMM 与 [rc50](2026-11-02-bounded-rofs-rc50.md) 摘要一致。未因这个 OSv x64 镜像变化重复无改动的 native 全矩阵或 Linux ARM64/QEMU 套件；ARM64 离线包仍引用原双架构验收，不宣称新增 ARM64 OSv 科学模板。

## 冻结后验证

冻结后仅执行一轮 `./scripts/verify.sh ci`，退出 0，收据 `rc51-ci-receipt.json` 绑定完整日志与冻结源码摘要。新增 Python 定向用例覆盖清单/字节码 9 项、库与包来源 4 项、畸形 ROFS 3 项、离线 schema 2 项；Go 覆盖合法内部 SBOM，以及错镜像/清单/文件/归属/引用、伪造扫描和覆盖声明、宿主依赖重写等拒绝场景。既有签名 SBOM/顶层白名单负测试和完整 CI 继续通过。

服务器以非 root 安装差量包，逐文件匹配本地候选；验证在无外部路由的隔离网络中运行，使用临时测试 CA。实际结果：

| 检查 | 结果 |
|---|---|
| 128MiB 原有完整 Python API 功能 | 20/20 通过，任务实际领取 warm VM，用后销毁 |
| 64MiB 冷解释器 | 通过 |
| 64MiB 原始完整科学任务 | 失败：guest OOM，原 30 秒期限超时，protocol_ok=false |
| 128MiB 缓存及镜像契约 | 1,111 项源/pyc 摘要及 checked-hash 头、嵌入元数据摘要、诊断模块缺失通过；禁止业务源码重新编译后完整科学负载及断言/文档通过 |
| 128MiB cached/uncached 大读取 | 两条路径通过，实际读取 2,096,640 字节，SHA256 均为 `66b5c0f659e69483aaee4ecc592d8f2e7743d617884b57b11dee83da3920da9e` |

64MiB 记录为 `Out of memory: could not reclaim any further. Current memory: 0 Kb`，没有有效完成结果；science 总体 passed=false。Python API 命令因此退出 1，未被改写成全通过；独立功能及缓存回归收据如实分项记录。

另有 rc50 镜像上的 r12 驻留诊断：128/512MiB 六个采样点均报告 23 个 guest 线程，完整科学任务后分配器使用约 82.33/82.34MiB。采样间临时线程、栈实际归属及非 VMA 分配不能据此推断。该诊断不支持立即采用页淘汰或缩栈；它不作为性能或 64MiB 产品证据。

## 证据与清理

项目 `results/2026-11-02-osv-runtime-sbom/` 保留构建日志、实际 ROFS 检查、冻结/schema/CI 收据及原始 KVM 报告。最终归档 `rc51-final-evidence.tar.gz`，SHA256 `37c7ea28b7af0571f8efd321ff004e8cf3f6a1197b90c58b0676c6fa816803d3`，共 43 个成员，含实际脚本、payload、配置、输入摘要和四份 fixture 的结果摘要。本地逐项核对服务器候选、实际 kernel/image/VMM 输入、脚本和归档内容，验收收据为 `rc51-acceptance.json`。

四份测试 fixture 已在归档后退役：没有验证 VM/身份进程、cgroup 或临时 TLS/auth 遗留；服务器至少释放 3,718,840,320 字节，退役收据为 `rc51-retirement.json`。实际依赖、源包、许可证、schema、已签名候选和回滚基线继续保存在项目内。

本地另删除未采用的 r1 初版资产（相同运行时完整保存在 r2）、本轮 CPython 解压源码/对象缓存和已验收的差量传输 tar。删除前核对 r1/r2 的完整运行时树、原源包摘要、已安装解释器/libpython 与对象文件一致、服务器和本地候选一致；必要编译输入与配置另以 `evidence/retired-build-metadata.tar.gz` 保留，SHA256 `b1674ab625b6e7be4aa67da3f8071170dbc4add22b65210aed5a87c90668295b`。按实际块占用并扣除新归档，保守净释放 644,034,602 字节（约 614MiB），详见 `generated-cleanup.json`；这不等于共享磁盘整体可用空间的增量。

下一阶段仍需解析剩余原生库版本及静态来源，实施有数据库时间和覆盖边界的 CVE/模糊测试门禁，继续 64MiB、其他语言、真实性能与生产基线工作。完整文件级 SBOM 不替代这些验收。
