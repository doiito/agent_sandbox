# CFS 身份观察器：实际组核对通过，启动归因仍待返回值守卫

按 [ADR-0109](../adr/0109-cfs-events-bound-to-vm-cgroups.md)与[实施前自评审](../reviews/2026-11-12-cfs-cgroup-identity.md)，在指定 106 宿主完成两个有界 CPU 控制。没有启动 VM、发送 API 任务、改变产品代码或 VM 配额；当前正式 warm 结果仍为 [rc87 的 3.299/7.894/13.639ms](2026-11-12-rc87-linuxwarm-formal.md)，p99 未达标。

## 身份与实际控制

当前内核包为 `linux-image-6.1.0-42-amd64 6.1.159-1`。读取其 4,345,685 字节 BTF 元数据，解析 100,521 个类型，严格核对 cfs_rq→task_group→css→cgroup→kernfs_node 的指针/内嵌字段链；字段偏移来自该份元数据。11 项定向检查通过，覆盖非零内嵌偏移、匿名成员、越界、缺失/歧义、位域、错误指针、别名环及实际宿主布局绑定。没有安装宿主依赖。

r2 子进程迁组后重新设置并核对 CPU2，再放行两秒有界 CPU 工作。控制只使用私有 cgroup，跟踪实例覆盖全部宿主 CPU，以免漏掉其他 CPU 上的恢复回调；事件按两个实际 cgroup inode 过滤。

| 控制 | 实际 cpu.max | cgroup inode | nr_throttled 增量 | 原始事件 |
| --- | --- | --- | ---: | ---: |
| 受限 | 10000 100000 | 4535556 | 21 | 42，21 对有序入口/恢复 |
| 不限流 | max 100000 | 4535600 | 0 | 0 |

受限控制的每个事件均带 inode 4535556，且同一 rq 的入口/恢复次序完整，与独立 cpu.stat 的 21 次相符。入口到恢复入口的累计时间为1890.720ms，cpu.stat 的 throttled_usec 增量为1890.816ms；两者边界不同，不要求逐微秒相等。所有 trace buffer 的丢失/overrun 为0，两个探针 miss 为0。

独立 `results/2026-11-12-rc87-cfs-identity/r2/verified-analysis.json` 重新解析原始 trace，核对规范计划、原 worker/InvocationID、原输入、源代码、BTF、两组实际放置、计数及清理。原1242项程序输入和单列 ARM QEMU runner 未变，不重复完整 CI/E2E。

## 必须保留的解释边界

该控制证明了当前 BTF 字段链读出的 cgroup ID 可以对应实际组，且本次受限控制的事件对与计数一致；它没有证明 rc87 的准备长尾由配额造成。

当前宿主 BTF 显示 `throttle_cfs_rq` 返回 bool、`unthrottle_cfs_rq` 返回 void。[同版本上游源码](https://github.com/gregkh/linux/blob/v6.1.159/kernel/sched/fair.c)在运行预算重新可用时存在不执行节流的返回分支。源码原件和摘要保留在项目验证目录；未声称与 Debian 的完整补丁源码逐字相同。因此在通用真实 API 路径中，函数入口不能直接代表成功节流，接入前须补充返回值关联/拒绝不确定结果，再与具体 VM 的准备区间裁剪对齐。本次没有用入口事件追认历史性能通过。

## 原失败、终态与清理

r1 在迁组前绑定 CPU2，实际迁组后亲和性变为 CPU0–47，最终检查正确失败，不限流控制尚未执行。原 worker/业务归档和错误保留；该轮在失败断言前未导出原始 trace，因此不追认跟踪成功。新 r2 用新目录、任务 ID 和探针组修正迁组后的放置检查，并增加失败收尾的有界 trace 导出处理；r2 本身成功，不声称实际触发验证了新的失败导出分支。离线分析器原一次函数边界查找错误也单列保留，只修正分析，不重放业务。

r1 InvocationID 为 `9e2f8cfba9514058b2ccb79061907283`；r2 为 `eb2d6787d8cd424b8d12f6796b624951`。两原任务均已终态/MainPID0、输入未变、未重放；r1 保持 failed，r2 为 succeeded。

r2 业务归档 SHA-256：`012a60451f8b961fc60cbeb007ff30d193a191b4cb4a3cdc029795e6f899d5c4`。原始 trace SHA-256：`be64a05f5dfc1d5be8c50af7a42b81d73b12d16cf895e4f155b01c863b01242c`。BTF SHA-256：`bdae845508c8cc922da4a2a2d59573fb80d7e5f2f057555573fec2602ab491ff`。

两个任务均经独立宿主检查：私有 cgroup、跟踪实例、探针定义和原工作进程已退出，验证目录无引用，原全局 trace/其他探针/调度配置保持，swap 仍禁用。实际工具、类型元数据和来源证据保存在项目内。

下一步先补成功返回守卫，再在原 rc87 API 路径中关联确切准备窗口；warm 5/8/10ms、四条必要路线千次、18项隔离/恢复、资源/长稳和原40项需求保持，完整性能与发布尚未通过。
