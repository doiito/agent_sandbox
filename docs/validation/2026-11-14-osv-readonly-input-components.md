# OSv只读输入组件与宿主路由验证

依据[ADR0121](../adr/0121-osv-readonly-input-files.md)及[实施前自评审](../reviews/2026-11-14-osv-readonly-input-files.md)，用户要求本次发布补齐OSv input_files。本记录是产品实施期间的组件验证，不关闭完整FILE-01或发布门禁。

Go宿主已按签名`input-files-v1`选择OSP2，旧模板保持拒绝和原OSP1。定向回归验证warm、启池cold miss和完全关闭池的cold传递输入；无池路径无队列、补充worker或空闲VM，使用同一资源账、进程租约、一次性绑定、审计及启动分段。准备ACK丢失、租约变化、签名到期及取消均不得执行用户模块并回收资源。Go/C共用固定OSP2请求与响应向量；C的ASan/UBSan事务测试验证挂载成功后才提交绑定，并按实际耗时扣除期限。相关池与旧协议定向回归已通过，完整CI另验。

## 真实内核挂载

指定机三个任务各只执行一次，身份和原始记录分开保存。首轮失败不覆盖，不把失败计为通过。

| 任务 | InvocationID | 结果 |
| --- | --- | --- |
| osv-input-mount-kvm-r1 | c34e4277d024494085d96efad8bdfa43 | 失败：路径truncate绕过只读、chown桩成功、硬链接错误清理触发崩溃 |
| osv-input-mount-kvm-r2 | d1ba451242a9404fa12b8da0683e6dd4 | 42项通过；此轮未覆盖ftruncate |
| osv-input-mount-kvm-r3 | cc97e30668f745828c1d459b8ba4e6f7 | 43项通过，含新增只读fd ftruncate反例 |

最终内核SHA-256为`9f67aab148fc73962d0df36c9ef37450b7b17642bb951f77bef86d727d80b981`。最大输入组31项、空输入组12项：64文件/512KiB数据、嵌套中文与1024字节路径、空文件及源buffer释放后的逐字节读取通过；写入、创建、截断、rename/unlink、chmod、chown/lchown/fchown、硬链接、symlink及替换挂载被拒绝。路径truncate和fd ftruncate现在均在VOP前检查实际只读挂载；普通可写文件系统的既有所有权语义保留。

两个成功任务使用相同Firecracker/jailer、无NIC、独立网络命名空间、私有cgroup及jail身份。原始serial完整且无panic；正常OSv无ACPI关机后的特定Shutdown(GenericError)单独核对，不当作功能错误，也不忽略其他失败。进程引用和cgroup均归零；验证安装副本经哈希核对后移除，原报告、配置、PID元数据和worker计划/结果保留。

独立脚本`build/validation/osv-input-mount-analysis/analyze.py`核对冻结packet的每个输入、规范计划摘要、原worker、InvocationID、归档摘要、实际serial的全部检查及清理记录。结果位于`results/2026-11-14-osv-input-mount-kvm/verified-analysis.json`，明确`component_only=true`、实际API/RPC及发布验收尚未完成。最终原生产品源码相对末轮组件冻结未变。

本地同内核QEMU/TCG在进入模块前缺少可用时钟源，保留`build/validation/osv-readonly-inputs-qemu-r1/`失败记录；它不计入挂载通过。此次只读内核组件的真实执行证据来自指定机KVM，不增加ARM KVM要求。

## 新模板与后续门禁

新项目内science资产为`assets/osv-native/python-3.12-science/candidates/readonly-inputs-r2`，内核与上述43项成功任务一致；rootfs SHA-256为`a37940aefa9c960068682902c78ba546d171ce3b103b79d7c9cd1ab92a96e8dc`，agent为`fa0523eaa28bfae6740ba38c4dc4549b40e6bc5664fa63ee192d955e9e70cdf2`。复用并逐文件校验原science运行库，保留v7推理SDK；构建容器禁网，不把实际依赖放/tmp。

新构建/签名路径检查真实kernel导出ABI、agent导入和启动模式、只读输入profile的文件哈希以及ROFS空/input目录；6项定向反例拒绝旧kernel、旧agent、缺失挂载点、变更字节和篡改限制。新profile经验证后才为模板签名添加input-files-v1；缺少新profile的旧模板继续兼容。

尚需集中完整CI、双架构离线包、ARM编译/QEMU、指定机真实签名API/RPC输入与生命周期回归及新候选四必要路线正式性能。原OSv到期/轮换、资源长稳和原40项未完成范围继续跟踪；warm门限为p50≤5、p95≤9、p99≤13ms。组件成功不表示已发布。
