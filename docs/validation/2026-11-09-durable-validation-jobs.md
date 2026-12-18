# 验收任务的单次启动和断线续查

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按[ADR-0084](../adr/0084-durable-validation-jobs.md)及[实施前自评审](../reviews/2026-11-09-durable-validation-jobs.md)增加 `scripts/validation_job.py`。这是宿主验收工具，不进入应用离线包；rc78两个签名包和产品运行代码不变。

计划是私有JSON，字段为 `protocol: "osv-validation-job/v1"`、绝对路径 `argv`、`cwd`、`inputs` 路径到SHA256的映射、`timeout_seconds` 和 `log_limit_bytes`。执行程序/解释器和命令中的实际输入文件必须绑定；无shell、无调用者凭据环境继承。原E2E程序仍自己读取私有配置，不能把密码写进argv或计划。

在指定机以非root SSH连接、经已有sudo权限管理任务，例如：

```sh
sudo -n python3 /path/to/osv-rc78-upload/validation_job.py submit \
  --store /var/lib/osv-validation-jobs --id rc78-inference \
  --plan /path/to/osv-rc78-upload/job-inference.json

sudo -n python3 /path/to/osv-rc78-upload/validation_job.py status \
  --store /var/lib/osv-validation-jobs --id rc78-inference
```

此处是后续真实批次的操作格式，尚未声称这些远端路径已上传或命令已成功执行。输出JSON的 `terminal` 和 `passed` 判断任务结果；工具退出0表示查询/提交操作完成，不能当作KVM通过。相同ID只观察原任务；修改计划不能复用ID。首次提交响应丢失、unit失败和观察错误都不会重放命令。忙时明确失败，人工确认旧批次已结束后才能使用新的ID。原有每个夹具的清理和报告仍单独核对。

首轮16项在普通用户UID65534、系统Python3.9下通过，见[native-r3]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/native-r3.json`）。真实子进程覆盖启动观察者退出后任务继续、O_EXCL拒绝二次执行、退出7、前后输入变更、超时和终止、日志洪泛精确限额、遗留持有stdout的子进程回收、批次锁与子夹具锁互不自锁。已知孤儿由测试进程subreaper明确wait，未留下运行任务。管理器边界验证并发相同ID仅提交一次、响应超时不重放、DBus/查询失败不推断停止、缺失/失败unit不推断通过、旧成功与新InvocationID冲突拒绝。初次普通用户验证准备用了不存在的解释器路径，启动前失败；[setup记录]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/native-r2-setup-failure.json`）保留，随后改用实际系统Python，没有改产品。

宿主真实systemd可访问，首个真实用例发现“成功收据已写但worker仍存活”时status过早报告终态。保留[首轮失败]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/systemd-r1/receipt.json`）、原worker/驱动及[同ID后续观察]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/systemd-r1/continued-observation.json`）。原任务只续查，在MainPID=0、SubState=exited后退休，没有重启原ID。修复后活动/停止中的unit优先返回finishing且terminal=false。

修复版组件的17项覆盖见[合并证据]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/native-reconciled.json`）：同产品源码的[r4]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/native-r4.json`）原16项通过，新反例重复启动worker时遇到12秒观察超时，保留失败且不宣称已确认底层原因。该反例改为固定有效收据与活动unit组合，避免重复普通worker测试；只有该方法体改变，其余测试逐字相同，0.416秒[定向补验通过]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/native-r5.json`）。产品命令期限未扩大，没有再跑原16项。r5只执行管理器边界反例；其继承的“真实worker”元数据标志已明确更正，并保留原元数据，不把它说成真实进程测试。

相同最终调度器的四个[真实systemd用例]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/systemd-r2/receipt.json`）在4.913秒全部通过：成功任务在提交进程退出后继续、同ID运行中/结束后都不重放、失败退出7、超时及主进程SIGTERM。实际InvocationID与收据绑定，每个单元在MainPID=0后退休；完整任务文件和命令记录保留。这是本地宿主管理器证据，不是指定验证机或KVM证据。

指定机rc78推理/回归/OCI导入模板cold/warm继续待验收。新SSH观察仍在提交已有密码后认证未成功，见[无凭据观察记录]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/ssh-observation.json`）。没有因连接故障重启任何KVM批次。

测试加入普通CI入口；本轮只执行工具定向覆盖、真实systemd短任务及文档/脚本检查，复用rc78已通过的完整CI/双架构构建/ARM51组和相同产品载荷证据。这次新增工具不冒充应用新候选已完成全CI或真实KVM。完整目标、原性能/内存/长稳及其他功能项继续开放。

本轮收尾清理三个结束目录、63份重复文件及空准备目录；现存文件全部逐字匹配保留的实际任务归档，270个宿主进程无引用、无权限遗漏，扣除新增清理元数据后净释放266,240字节，见[回收记录]（历史附件已缺失，原路径：`../../results/2026-11-09-durable-validation-jobs/cleanup/receipt.json`）。实施前六份设计/评审/上下文已按原始摘要恢复并归档，原始失败、实际worker和当前产品包继续保留。
