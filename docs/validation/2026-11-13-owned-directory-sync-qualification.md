# VM目录同步观察器的指定机资格验证

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

2026-11-13，按[ADR-0113](../adr/0113-owned-directory-sync-observation.md)及[执行前自评审](../reviews/2026-11-13-owned-directory-sync-observation.md)，完成本地反例与106指定机文件/目录/error控制。**观察器资格通过，尚未执行实际API同步观察；不改变产品持久性，不登记正式性能通过。**

## 布局与身份

使用指定机6.1.0-42-amd64的实际BTF，SHA-256 `bdae845508c8cc922da4a2a2d59573fb80d7e5f2f057555573fec2602ab491ff`，100521种类型；保留此前已验证BTF解析器的原字节，在新模块补充函数参数。校验vfs_fsync_range首参为struct file指针、返回为有符号32位int，再推导file/inode/super_block/dentry父链的9个字段及边界，未照抄其他内核偏移。

[同上游版本fs/sync.c](https://raw.githubusercontent.com/gregkh/linux/v6.1.159/fs/sync.c)核对调用和缺少fsync实现时的-EINVAL返回；[kdev_t.h](https://raw.githubusercontent.com/gregkh/linux/v6.1.159/include/linux/kdev_t.h)核对MINORBITS=20。内核dev_t解码后以major/minor/inode与fstat比较，不将内核编码数值直接等同用户空间st_dev。两份源文件、解析器和布局均绑定到实际任务输入；未声称上游源文件与Debian补丁全集等价，实际布局和控制另外验证适用性。

21项本地行为测试覆盖实际BTF，以及错误指针目标、整数宽度/符号、越界字段、返回ABI、首参、设备编码反例、跨CPU栈配对、嵌套、-EINVAL、缺失边界、线程ID复用、未知线程代次、元数据fault和错误父目录。同步可以睡眠或迁移，采用TID与已核验线程代次配对，未沿用CFS观察器的CPU/TID键。时间量化后的0下界仅是完整调用的保守下界，缺失边界另列未知。

## 一次不可重放的真机控制

任务 `rc87-sync-identity-r1`，InvocationID `34425ec77ed24485b168c52a43dfb775`；终态succeeded、MainPID=0、输入未变化、execution_replayed=false。业务归档SHA-256 `2806ea9996a5124dc908ec154698758fb081388d34ef3dee48df9ae6bcb74653`。原始跟踪5753字节，SHA-256 `442677e1f294f9277f28482f76960b0269319d4d3bf07aeaf64b3f6704fec319`。

两个独立私有目录的普通文件、目录及/dev/null错误对照，各重复3轮。15次操作全部复用FD64；12次Sync成功，3次正确返回-EINVAL。全部entry/return的设备、inode、父目录、mode及调用时间边界与实际fstat一致，目标文件、目标目录和非目标目录被正确区分；线程PID及start ticks在前后保持同代。私有目录FD保留到追踪结束，随后全部关闭并删除控制文件。

本批实际跨CPU返回数为0；跨CPU配对由本地反例验证，不冒充真机自然迁移已发生。普通文件身份仅证明归属于该目录，不能仅凭其类型把任意普通文件声称为具体lease路径；实际API仍需结合原源码操作、VM目录固定及完整阶段关联。

使用48个在线CPU的独立trace实例、单CPU256KiB、总约12MiB环形缓冲、32MiB原始导出上限、60秒观察上限、120秒任务上限。两个私有探针各15次命中，miss、overrun、commit overrun、dropped events全部为0；返回事件实际format也核对为s32、size4、signed1。不读取用户缓冲区、文件内容或进程参数。

控制内检查624个进程，无私有控制目录引用；任务终态后独立检查626个进程，整个工作目录无引用，探针及私有trace实例均消失、原全局trace设置和其他探针摘要保持、swap仍关闭。未启动VM，未修改产品或全局追踪策略。

本地独立分析器重新解析原始归档，与worker保存的全部配对逐项一致，并校验worker计划、源码/布局摘要、InvocationID、终态和独立回收记录。分析器在执行后新增，单独记录摘要，未冒充它属于冻结的worker源归档。见[独立核验]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-sync-identity/r1/verified-analysis.json`）、[布局]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-sync-identity/r1/layout.json`）、[原始业务归档]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-sync-identity/r1/business.tar.gz`）、[独立回收]（历史附件已缺失，原路径：`../../results/2026-11-13-rc87-sync-identity/r1/host-post.json`）。

## 下一步与回归边界

接下来固定VM目录FD并验证字段经过原benchmark的validate_job/JSON路径，再做ADR预先规定的同4槽未跟踪/跟踪各128正式+5预热观察。Go请求可迁移宿主线程，不能按相邻TID/时间推断请求；API线程代次绑定须另验证，控制主线程的成功不替代它。4槽仍是未采用的诊断配置，之前的负向结果保持。

产品与当前rc87离线包不变，复用原完整CI、双架构及指定机功能验收，新增观察器仅执行定向测试。原warm门槛5/8/10ms、四路线千次、18场景和原40项范围继续保持；rc87原正式warm的p99=13.639ms仍未通过。本阶段也在等待期间[清理3个冗余旧包副本](2026-11-13-idle-cleanup-r3.md)，净回收约2.48GiB，全部原签名字节可恢复。
