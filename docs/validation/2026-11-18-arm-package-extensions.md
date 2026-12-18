# 原生暂停候选的ARM扩展覆盖

日期：2026-11-18；依据[ADR-0135](../adr/0135-reproducible-arm-package-extension-validation.md)与[实施前自查](../reviews/2026-11-18-arm-package-extension.md)。同一ARM候选SHA-256为`0cc41a986467ba5cfbbaf6fb9ac058489ca465e0c8bb650b8f2a8d30b922301e`，产品源码指纹保持`e1ea4a327b8ce15411c532b992c35d5be3cc1d094f784a3e68038289551aafc0`，未构建或发布另一个包。

## 当前结果

此前已通过的[实际整包54组](2026-11-18-native-pause-offline-integration.md)保持，未重跑。新增11个功能组通过，当前候选合计65组；[合并收据]（未随公开源码上传，原路径：`../../results/2026-11-18-arm-package-extensions/reconciled-ARM-coverage-r1.json`）逐项绑定原通过、原失败和补验记录。按现存历史文档核对了旧扩展的功能范围，未恢复旧65组的精确名称或原报告字节，也未改写其历史证据。

| 新增范围 | 实际证明 |
| --- | --- |
| 非root读取REST契约 | UID65534读取安装后OpenAPI，50个实际操作与摘要匹配 |
| 非root读取原生RPC契约 | 同UID读取安装后的proto/descriptor，50方法、PauseSession/ResumeSession及编译客户端方法集合匹配 |
| 已安装API传输 | 实际ARM包API以四个UID字段均为65534运行；同一mTLS监听器H1/H2、原生RPC、受保护方法认证拒绝、未知方法及正常退出通过 |
| 实际API的OTLP | 独立mTLS collector解析三信号，收到11条日志、11条span及60个metric记录；敏感路径/令牌不进入导出，最后请求在SIGTERM后排空 |
| 原生gRPC传输 | 12个顶层用例通过，含类型/大数、流、取消、停机、端口、归档和新增执行暂停 |
| 补池退出归类 | 2个顶层用例通过，覆盖helper退出、取消、deadline及ready后资源回收 |
| OSv只读输入宿主协议 | 9个顶层用例通过，覆盖OSP2向量、边界、原协议隔离与签名能力；不表示ARM运行OSv guest |
| 宿主归档 | 21个顶层用例通过，覆盖预算、RPC、缓存、HTTP、授权和关闭 |
| 原生暂停宿主控制 | 41个顶层用例通过；仅SignedKVM用例按用户ARM KVM豁免跳过，未计通过 |
| guest归档 | 真实ext4上8个普通用例和1个私有挂载用例通过，含prepare授权、一次性job拒绝、跨文件系统拒绝与shutdown撤权 |
| supervisor就绪 | QEMU PID1调用原生产initialize，验证实际包中helper的成功初始化、9类非法文件状态和4个私有入口拒绝，原字节前后相同 |

新增源码包括[已安装API探针](../../tests/installed-api-probe/main.go)、[扩展PID1](../../tests/qemu-arm64-extensions/main.go)、[失败用例补验PID1](../../tests/qemu-test-repair-init/main.go)和[监督就绪检查](../../linux-guest/tests/supervisor_readiness.rs)。实际两个架构API探针均编译；新增Go探针的vet/gofmt通过。验证工具不进入应用离线包。

## 失败与增量补验

本轮先以实际x64候选程序预检公开探针。初版错误使用了不存在的RPC方法名，第二版误把无需Bearer的Health作为认证拒绝目标；原失败保留。核对实际描述符与Bridge后，使用真实方法名和受保护的metrics接口，实际非rootAPI预检通过。这里只修夹具，不改变服务认证规则，见[x64实际进程收据]（未随公开源码上传，原路径：`../../results/2026-11-18-arm-package-extensions/native-process-r3/receipt.json`）。

首次小型QEMU因复制后的BusyBox没有执行权限，尚未执行监督用例；原启动失败保留。随后监督检查通过。整包扩展VM中的实际安装/API/OTLP、补池与guest归档均通过，但四个Go组因未复制原测试数据、缺少/tmp及/bin/true失败，原整轮结果继续为失败。

保留这轮56个已通过的Go顶层用例及其他已通过组，只把失败的29个顶层用例送入新无网卡QEMU。补验使用完全相同的Go测试ELF，提供原始fixture文件和常规临时目录/命令入口，29项全部通过，零跳过；未重复实际API、OTLP、guest归档、补池或监督VM。当前合并结果为85个Go顶层用例通过、1个明确的ARM硬件跳过，详见[原扩展结果]（未随公开源码上传，原路径：`../../results/2026-11-18-arm-package-extensions/arm-extensions-r2/package-extensions-receipt.json`）与[精确补验]（未随公开源码上传，原路径：`../../results/2026-11-18-arm-package-extensions/arm-unit-fixture-repair-r1/receipt.json`）。

## 证据边界与回收

API进程检查的launcher是受控协议夹具，拒绝执行任务并保持doctor not-ready。它证明实际包内API的传输、认证和遥测，不证明真实VM任务、root持久审计、官方collector互操作或生产宿主就绪。其他Go组是冻结源码的控制逻辑测试；真实x64 KVM原矩阵、混合模板暂停及新包四路线性能仍待验收。ARM无网卡且未执行ARM KVM，5/9/15ms门槛不变。

原canonical CI仍因历史证据链接缺失而失败，E2B历史门禁未改，原40项保持。当前65组功能覆盖不替代完整CI、正式重构、性能或发布，已公开版本未改变。

结束后按[本轮回收收据]（未随公开源码上传，原路径：`../../results/2026-11-18-arm-package-extensions/retirement-r1/receipt.json`）核对宿主引用、按内容保留独有测试输入，再回收验证目录和临时凭据；真实库、镜像与候选继续留在项目。新增公开源码及验证工具的隐私结果见[本轮扫描]（未随公开源码上传，原路径：`../../results/2026-11-18-arm-package-extensions/privacy-r1/receipt.json`），原始连接信息和失败诊断不在上传范围内。
