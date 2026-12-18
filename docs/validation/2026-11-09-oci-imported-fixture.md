# OCI 导入模板夹具与 rc78 实机批次准备

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按[ADR-0083](../adr/0083-signed-template-oci-distribution.md)及[实施前自评审](../reviews/2026-11-09-signed-template-oci.md)扩展验收工具。设计、评审和原夹具在[实施前绑定]（历史附件已缺失，原路径：`../../results/2026-11-09-oci-imported-fixture/design-before-implementation.json`）及归档保留。两个 rc78 签名包和产品运行代码未改，本轮没有执行指定机 KVM。

新增 `--oci-import-probe` 使用**已安装**的静态 CLI 顺序导出、导入 Linux/OSv 两套原签名模板，核对五角色文件，生产配置只改 artifact_root。保留原模板 ID、外部公钥、OSv 允许模块、策略和容量。API/launcher 的实际挂载视图屏蔽原包模板目录，E2E 检查进程能读导入文件且不能读原目录，并增加实际 VM kernel/rootfs 与只读 drive 的核对。原混合目录、双租户、SDK/MCP、配额/超时和回收断言继续执行。

| 本地验证 | 证据 |
| --- | --- |
| 冻结 | [9项输入和源码归档]（历史附件已缺失，原路径：`../../results/2026-11-09-oci-imported-fixture/r1/inputs.json`），验证期间未变 |
| 定向用例 | [7项通过]（历史附件已缺失，原路径：`../../results/2026-11-09-oci-imported-fixture/r1/native.log`）：目录/签名配置绑定、路径与链接拒绝、OSv default、未屏蔽/错误/可写 namespace、活跃FD阻止清理及参数提前拒绝 |
| 实际包和 CLI | [本轮收据]（历史附件已缺失，原路径：`../../results/2026-11-09-oci-imported-fixture/r1/receipt.json`），43.634秒；完整包验签安装、83份载荷前后核对，Linux v6/OSv science v7 两套实际export/import与原包逐文件匹配 |
| 实际 namespace | 同收据中的UID65534真实systemd进程，两个原目录不可读、两套导入文件可读；单元MainPID归零后退休。不是API/launcher或KVM执行证据 |
| 临时副本 | 每套layout先保存小元数据、宿主引用检查后立即回收；结束后实际安装/导入副本也回收，原签名包及证据保留 |

新的 rc78 批次保留此前 **13 个夹具**：推理四套、原回归七套、原目录两套；另增加 OCI cold/warm 两套，共15套、四份独立任务计划。使用[ADR-0084](../adr/0084-durable-validation-jobs.md)的固定任务ID与续查方式；SSH观察中断不能重启整批。

新压缩传输包40,742,086字节（约38.9MiB），SHA256为 `9c1f3b236994d4917a40dfc7fae40952b31662066f3e51492f9eef8a82470abe`，见[包收据]（历史附件已缺失，原路径：`../../results/2026-11-09-oci-rc78/upload-receipt.json`）。[本地完整复核]（历史附件已缺失，原路径：`../../results/2026-11-09-oci-rc78/remote-preparation/receipt.json`）6.567秒通过：从保留的rc76精确重建rc78原tar、SHA256匹配、验签，原13项路由与版本比对，生成四份计划且未启动任何任务。rc78完整包身份沿用[发行记录](2026-11-09-oci-rc78.md)。压缩包保存在项目 `build/validation/rc78/upload.tar.gz`，尚未上传。

计划生成时绑定实际宿主Python/Node及systemctl/nsenter/openssl/journalctl摘要，用私有工具目录让旧夹具子进程使用相同解释器和Node；只声明工具路径，继承环境中的密钥或代理设置不进入任务。既有KVM测试程序要求Python≥3.11，这属于验收工具条件，不是应用安装运行新增依赖。指定机工具及主机基线要在认证恢复后重新观察、生成计划；本地计划不能当作远端条件已满足。

在服务器确认正确的rc76基包后，先用 `apply-transfer.py` 重建包，再用 `prepare-jobs.py --expected-inputs-sha256 99d8fbf3cccb6d081a56b4e0709d161cf9a1f0d72b1c64d6c718f65e03e51fd2` 生成计划。随后按各scope调用 `validation_job.py submit/status`，同时核对实际KVM收据和清理报告；相同任务ID不重放，失败诊断前不覆盖夹具。此处为已准备程序的操作顺序，没有声称远端已执行。

新包及计划核对完成后，回收已被替代的rc77压缩包/未压缩literal和已完整包含于当前包的rc78 literal：三个文件，282个宿主进程无引用、无权限遗漏；旧29份非literal输入归档，旧literal逐字证明可从保留的原签名tar和recipe恢复。扣除证据净释放150,888,448字节，见[回收收据]（历史附件已缺失，原路径：`../../results/2026-11-09-oci-imported-fixture/transport-cleanup/receipt.json`）。其中旧rc77副本约81MiB，余下为本轮新建的重复literal；新建后回收的安装/重建副本不冒充对旧磁盘基线的额外净收益。

OPS-02和API-04真实cold/warm仍开放；原性能、64MiB、真实任务allocator A/B、其他功能、运维和长稳门禁继续保留。K8s与过期公共TLS按用户要求暂缓，未正式发布。
