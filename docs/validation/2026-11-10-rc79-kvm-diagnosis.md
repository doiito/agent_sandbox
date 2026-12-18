# rc79指定机推理部分验收与冷启动缺陷定位

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

SSH已恢复为指定普通用户连接，实际任务通过既有`sudo -n`执行。验证包仍为同一份`2026.11.09-rc79`测试签名候选，amd64摘要为`f33c4fbc4c40ab14a94b205835951c33c94d8f89ad5d95cdb60641eb14b6008b`。不把SSH成功、计划生成或root任务提交成功视为业务验收通过。

## 已通过范围

[Linux推理核对收据]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/inference-linux-reconciled.json`）绑定r5原始归档与同一签名包：cold 21项、warm 22项全部通过，各核验84份安装payload。实际链路包括生产非root API、root launcher、真实KVM/vsock、guest Python/Node、宿主双SDK和MCP。warm路径验证物理VM身份与逻辑task独立；隔离网络无外部路由，只有合成模型夹具，无真实供应商调用。

验证覆盖精确大整数计费、租户隔离、出口重启后的真实root拒绝、已知调用ID续查且不重复模型POST、关账和保守未决保留、下一VM无旧授权，以及实际安装的账单导出/核验/回收。两套业务和清理均成功。原推理分母仍为Linux/OSv各cold/warm四路径；另外两条OSv路径和原7套回归、2套catalog、2套OCI仍待完成，rc75继续保留为完整功能基线。

[独立registry互操作]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/registry-interop/receipt.json`）另以rc79实际amd64静态CLI对官方Distribution 3.1.2完成五模板mTLS/Basic、导出/push/pull/import、复推不重传blob、错误认证拒绝和原签名字节核验。ARM模板由该amd64程序处理，不宣称实际ARM ELF的独立网络互操作。

## 失败、修订与产品缺陷

各次任务使用新ID和独立目录，保留原始输入、日志、终态及失败；没有把观测超时当作终止，也没有重放已领取任务。详见[执行前及各轮复核](../reviews/2026-11-09-rc79-same-candidate-kvm.md)。

- r1：私有worker的umask 0077使旧验证脚本的公共根目录不可遍历，出口服务203/EXEC。仅在验证准备脚本中明确公共创建模式；私有目录和凭据仍显式收紧。实际指定机普通服务UID探针验证修复。
- r2：旧脚本重启Type=simple出口后立即使用，关账遇到503。补充有界就绪观察，核对同一systemd代次、双Unix端口内核peer、当前策略及已有账单；观察本身不调用模型、不绑定或关账。该轮未决关账意图保留，未经恢复确认不得直接删除残余任务目录。
- r3/r4：验证脚本先错误假定guest传输异常层、再误读root错误信封。改为分别验证guest保留已知调用ID、root真实503平坦信封及模型POST数不增长。实际Go服务与共享wire fixture通过race，Python双Unix peer等8项通过；旧错误夹具与失败原样保留。
- r5：Linux cold/warm完整通过，OSv cold原组合断言失败。
- r6：仅增加OSv诊断，保留原断言和原四路径要求。guest实际返回`data={"answer":"ok"}`、task等于API job ID、账单有一次成功调用，但API的`startup_mode`为空。

[r6原始业务归档]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/kvm-jobs/rc79-inference-r6/fixture-evidence.tar.gz`）摘要为`fb61dffcaf40d1f42715dd8f33da3aafccc590648bc778a1d294e1ee84bd55e9`。[服务管理器终态]（历史附件已缺失，原路径：`../../results/2026-11-09-otlp-rc79/r2/kvm-jobs/rc79-inference-r6/1794272247806940588-status.json`）为failed、MainPID=0，输入未变。未把成功guest结果改记为整套通过。

[冷启动修复前复核](../reviews/2026-11-10-legacy-cold-startup-mode.md)确认`Manager.Run`的非池路径漏填模式。先在原真实子进程回归中加入公开JSON断言，[旧代码按预期失败]（历史附件已缺失，原路径：`../../results/2026-11-10-legacy-cold-startup-mode/before.json`），日志明确是空模式。产品修复只从可信宿主执行路径填`cold`；该路径没有独立就绪测量，耗时字段继续缺省。新产品字节必须进入rc80重新验证，不能借用rc79的同包成功结论。

[修复后定向race收据]（历史附件已缺失，原路径：`../../results/2026-11-10-legacy-cold-startup-mode/after.json`）通过，冻结193项输入、前后无变化。真实子进程、控制通道、超时和暖池相关回归通过；原KVM环境用例跳过，不作为实际KVM证据。产品代码仅增加cold字段，原OSv业务断言保持不变。

本批没有新增启动分位数、mimalloc真实任务收益、64MiB完整科学任务、长期稳定或生产ready结论。host swap/CPU基线和原性能门禁继续开放。K8s和公网续证按用户要求暂缓。
