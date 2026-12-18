# 多签名模板实施前自评审

日期：2026-11-04；对应ADR-0060；状态：设计核对及 rc68 基础功能验证完成。

- 现有manager各自持有ledger、run_root锁和instances，直接叠加会重复UID/资源并导致shutdown等待其他manager。采用同一root owner/ledger/登记，先验证全部模板后启动池；子manager不再单独claim/reconcile。
- 现有production配置仅允许Linux，scratch构造也无条件使用Linux配置。OSv正式路径必须显式分支，核对后端boot/manifest/host检查，不能仅删一条配置限制。
- API代理授权、session入口检查及SDK/MCP当前使用默认capability；新增选择器必须端到端携带，保持服务端最终校验，未知或过期模板不得隐式替换。
- 池当前有独立令牌/booting与本池前台优先。目录化后必须统一速率、启动上限、跨池最低水位和前台回收，避免“容量共享、调度相互饥饿”。全局协调只在选择/记账时持锁，耗时probe/销毁在锁外。
- 配置和权限做deep copy，数组/指针不能被调用者改写；每个已签名模板绑定同一受信宿主VMM/jailer，不能从API指定任意二进制或路径。
- 实际OSv与Linux混合cold/warm任务、运行中取消/停止、全局UID/资源观察和旧核心回归是验收条件。设计和本地fake测试不替代这些条件；普通功能交付不新增全面安全审计前置。
- 打包沿用已验收rc51的科学运行时字节，经摘要确认当前项目资产的kernel/rootfs/agent/Python模块逐项相同；重建新宿主版本的模板SBOM/签名，不在本批重编未改动的科学栈。外层包路径仍用有界白名单，Linux主BOM明确引用独立OSv BOM，不能把OSv库误报为Linux guest运行库。ARM无对应科学模板时构建拒绝该选项。
- rc67实机发现父科学模板的单调时钟绝对等待不支持，`time.sleep`正常报ENOTSUP，未将失败判为验收成功。按[ADR-0061](../adr/0061-osv-monotonic-clock-sleep.md)修复kernel后生成rc68；ROFS、Python/科学库及模块摘要继续与父资产相同，kernel来源和摘要单独更新。默认模板切换夹具的入口覆盖也在新候选冻结前修正。
- [rc68 实际结果](../validation/2026-11-04-multi-template-rc68.md)：三组混合26/26/24项、全局资源与实际双 VMM 身份、双 SDK/MCP、原科学20项及原核心矩阵通过。新增 C ABI 的换行编码及冷进程观察先后修正独立留档，三个混合夹具重新创建，未改产品、配额或身份要求。原40项、语言/64MiB/完整性能与生产条件继续开放。
