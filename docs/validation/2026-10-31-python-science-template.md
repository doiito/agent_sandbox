# OSv Python 科学栈模板的构建与兼容性验证

范围：OSV-02 的第一个真实语言模板。[ADR-0038](../adr/0038-pinned-osv-python-science-template.md)和[自评审](../reviews/2026-10-31-python-science-template.md)先于实现；本记录不关闭其他语言、64MiB、生产发布或性能门禁。

后续 [rc48 验证](2026-11-02-osv-pipe-and-exit.md)已修复本文定位的 pipe fstat/isatty 初始化和显式 exit 回传问题：512MiB 的全部 20 项真实 Python 科学/清理/CLI/隔离用例通过，64MiB 完整科学任务仍超时。下文保留首轮失败和诊断过程，不能作为当前候选仍初始化失败的结论。

## 固定输入与离线构建

- CPython 3.12.16、NumPy 2.5.4、pandas 3.1.0、python-dateutil 2.9.0.post0、six 1.17.0，源码与 wheel 固定 URL/版本/SHA-256，实际文件位于项目 `assets/osv-native/python-3.12-science/sources/`。
- Python 官方源码 SHA-256：`b5796915dc45ff745cfb4e990a7e7c93d6f546328a102ce31448d69ebc37575c`。
- 派生编译镜像 ID 前缀 `02cb1ccd1dc3`，完整值由内置 build-provenance 记录。第一次容器网络的 apt 签名失败，宿主网络重试经原始 Ubuntu 签名校验通过；没有关闭签名校验。实际编译容器均 `--network none`。
- 根文件系统闭包 1,623 文件、227 条 ELF 依赖，逐文件摘要、DT_NEEDED 关系、OSv 提供的 soname、实际构建包版本和来源摘要保存于 runtime-inventory/build-provenance。最终运行依赖不放在 /tmp。
- 共享入口用 isolated config，显式解析 CLI、启用 UTF-8，固定 home=/opt/python、不读用户 site/PYTHONPATH、不写字节码，BLAS/OMP 单线程。只读 ROFS；现有 agent/池管理和每任务销毁语义不改。

## 首轮失败与修订

rc43 测试签名 manifest `bc01202c3e3597e3d6f2859ad8408fb4abd50b9be16c3c67b83b9592c4c34551`，rootfs `87beb53e4f770449a5c22f36f47ebbac807dbcb919fca49327836415465622b8`，独立验签通过。完整输入归档摘要 `d561904a9ad820a3c9d9965fe3e81922828ee3527b736e8635ff6b6f3c0845ed`。106 的无路由 namespace 中，签名模板、mTLS、非 root API 与 warm 池就绪；第一条真实 Python 科学栈任务以 protocol_error/控制通道 EOF 失败，不能算兼容通过。

四个独立串口探针限时运行，发现共享入口进入交互模式并调用 OSv 未提供的 `__fgets_chk`。根因是 isolated config 默认不解析 argv；修订明确 parse_argv=1。随后对实际 `.so` 入口的参考测试又发现中文 argv 的 UTF-8 预初始化缺失，已显式修复。

修订后的实际共享入口在 Linux 参考环境通过 10 项：科学栈版本、stdlib 压缩/哈希/SQL/SSL/ctypes、NumPy 矩阵求解、pandas CSV/groupby/merge/时间运算、线程、-V、-m、中文 argv/二进制 stdin/隔离环境、stderr/退出码、异常。这比只运行安装后的 Python 可执行文件多覆盖了入口，但仍不是 OSv 兼容验收。

首轮 API 夹具的 run 目录、cgroup、原 VM 均为零残留，临时 TLS/auth 删除。四个串口探针均由限时路径结束，没有剩余 PID，父 cgroup 已删除。失败镜像、第二轮参考失败资产和原始结果均保留，未覆盖 rc42。

## 修订候选

修订 rootfs：`e52096a9fd1fb4f08c8060a841efeb3171758512f883455b1711028fb425491c`；Python 入口：`07058411d60ca8ebeb14d9c6bb655f818f357c209ce75eb5ddc51bc713de2eff`；清单：`8c327ff5f79b47f34a7f1ef108eb44098434aad98eac3ca77907c0ccf2270b88`。内核和 agent 与 rc42 同摘要，API/launcher 与 rc42 二进制逐字节相同。目标磁盘 384MiB 是磁盘容量；实际 RAM 512MiB 的功能验收及 64MiB 的独立完整科学任务分别验证。

rc44 测试签名 manifest：`a5bb5f13450306ec8456292de34e80f4400870c4296ea466b6c9f88a92095570`。本地独立验签通过；验证传输只发送六个变化的 1MiB 块及新文件，服务器重建后完整 rootfs 摘要再次与上述值匹配。该传输优化只用于本轮验证，完整本地模板本身不依赖 rc43。传输输入摘要 `1a4c2a33bf5d2c6bf70bfba0f5da7a6634ef7a7895974d9c0c7d59df6976af79`。

真实 OSv 复验仍失败：512MiB warm VM 的第一条简单解释器任务在结果回传前终止，API 返回 protocol_error/EOF，无可信任务结果。启动控制面可领取不等于语言执行验收通过。后续科学运算/IO/异常/64MiB 矩阵未执行，不能标记通过。

四个独立限时串口探针验证修订参数生效：`-V` 输出 Python 3.12.16 并结束；`-c` 能打印真实解释器版本；导入 NumPy、pandas 分别打印 2.5.4、3.1.0。两个 import 会报告未实现 syscall 237，原因与是否相关尚需定位。Firecracker 退出码为 0/1 不足以证明 OSJ1 任务完成。下一步须定位解释器执行结束、模块退出和 agent 结果回传之间的 VM 终止原因，保留正常 Python 清理语义及既有一次任务后销毁约束，不通过跳过解释器清理或伪造结果让测试变绿。

静态符号诊断发现 156 个未找到提供者的强引用，包括当前禁用的网络/进程 API 与部分数学函数；该列表用于定位，不代表全部已触发，也不能用闭包解析成功推断这些 ABI 兼容。

## 初始化异常的独立诊断

后续固定阶段标记推翻了“解释器退出时失败”的初始假设：模块入口已进入，Py_PreInitialize 成功，但 Py_InitializeFromConfig 在 init_sys_streams 返回异常，尚未执行租户 Python 代码或 Py_RunMain。独立 verbose 内核仅打开固定诊断，固定上游源码随后恢复；正式 rc44 内核和 agent 未替换。

诊断 r4 在初始化已经失败之后才将错误输出切换到 console，保留原来的 Py_ExitStatusException 与正常解释器清理逻辑，取得 `OSError: [Errno 9] Bad file descriptor`。该实验 manifest `db7488b3b668533b05aa8dcb7cce96d10bf8b106b049ccb42995363c6c46c8ae`，rootfs `6761ffc8739ebeab81eb6fbb00bd53b1a7828c9c02fb7de2d2dc3574fc5cdf9b`，harness 与 rc42 同摘要。断网 API 夹具 python455 的首条解释器任务仍失败，run/cgroup/原 VM 均为空，不能计为语言通过。第一次 r4 夹具 python454 在加载 harness 时路径错误，未启动 VM；原始失败和后续清理记录保留。

代码定位显示：OSv libc/pipe.cc 的 pipe_file 没有覆盖 stat，继承 fs/unsupported.cc 的 special_file::stat，直接返回 EBADF；CPython Modules/_io/fileio.c 会把有效标准流上的 fstat/EBADF 当作初始化致命错误。这是当前最直接的失败原因，仍须用 guest 原生 pipe/dup/fstat 探针和窄范围修复复验确认。后续修复应补齐管道元数据，保持无效 fd 的 EBADF，不能屏蔽 Python 异常、删除管道捕获或跳过 finalization。64MiB 与完整科学任务门禁继续开放。

诊断输入和生成器位于项目 build/validation/python-finalization/，真实诊断库、镜像及内核位于 assets/osv-native/python-3.12-science/diagnostics/；原始服务器证据归档于 results/2026-10-31-python-finalization/。这些带诊断标记的镜像不进入正式模板。

## 已完成检查与开放门禁

修订候选已完成一次完整本地 `verify.sh ci`，退出 0：Go test/vet/race、Rust test/clippy/musl、SDK、签名发布/OSv SBOM/原生 pristine 协议、启动证据测试及新增 7 组闭包测试通过。新增测试覆盖锁文件 URL/摘要、wheel 路径穿越/软链/重复/重叠/data、传递 ELF 依赖、未解析依赖、RPATH 逃逸、文件篡改/额外文件。实际共享入口另外通过断网容器的 10 项参考测试。没有将 rc42 旧 KVM/ARM64 结果标成本语言模板通过；本轮未生成新的 ARM64 OSv 语言模板。

最终四份自有夹具核对为 clean：两轮 API 的 VM/run/cgroup/临时 TLS/auth 均无残留，八个串口探针已结束且 cgroup 删除，验证 UID 无存活进程。最终串口及清理归档 SHA-256：`d0a30149ec0faa49e44d549f61801a918e6e0742cb6dce3c54d586abaa2efc5b`。rc44 的 194 个源码及制品摘要单独绑定，首轮和修订失败原始输出保留。

完整库级 SBOM、系统库许可证归集、CVE 扫描、正式签名与离线发布、其他语言/ARM64 OSv、解释器预初始化、64MiB、启动性能/长稳及生产域名 TLS 验收仍开放。当前池预启动 guest agent，Python 初始化仍在领取之后；没有声称解释器启动已经摊销。

原始证据位于项目 `results/2026-10-31-python-science/`，构建日志与输入归档位于 `build/validation/python-science/`。正式候选包保持独立 `*-test` 名称。
