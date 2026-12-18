# 会话生命周期实施前自评审

对应 [ADR-0054](../adr/0054-session-info-pagination-and-renewable-ttl.md)。

| 风险 | 实施与验证 |
|---|---|
| 只更新API日期，VM仍按旧context退出 | cold owner固定600秒与可重置soft timer分离；warm guest硬窗口从原始已验证剩余寿命扣余量，实际任务跨旧期限验收。 |
| 旧timer通知和续期竞争/复活 | 两层锁内检查已过期/closing与当前单调期限；旧通知若早于新期限则忽略，明确缩短到期回收。 |
| 续期清空容量/身份/出生信息 | 仅更新soft期限，硬上限和原reservations不变，不能重置warm VM年龄。 |
| 列表泄漏或分页重复/漂移 | 有界租户绑定ID快照、确定性全局排序，后续页复核存活/授权，丢弃过期项，不混入新会话。 |
| 元数据伪造和busy误报消失 | launcher owner检查，资源/模板/协议来自实际VM；有界等待连接，错误显式传播。 |
| 兼容信息假装envd | 明确自有guest协议，保存模型源码，未实现暂停/筛选等选项拒绝。 |
| 回归拖慢功能开发 | 定向测试到冻结CI一次，受影响QEMU/KVM/双SDK及warm补验；不重跑无改动OSv全矩阵。 |

## 实施与冻结前发现

软timer与固定VM寿命分离；warm硬窗口由已验证的host/guest余量减10秒（含guest必需5秒及传输空间），job准备上限保持300秒。初轮定向回归发现通用prepare验证层仍限制session为300秒，已同步session专用600秒schema，job不放宽。API用lease_revision防止晚到查询覆盖较新的延期，并仅更新可变信息字段，避免整体结构写入与身份读取竞争。

root真实辅助进程验证旧期限后owner/PID与配额不变、并发延期/读取、拒绝超硬窗口及到期实际回收；API分页覆盖新建/删除、全局排序、外租户游标、缓存数量和expiry不复活。Python32项、Node18个具名用例及类型检查通过，guest准备规则测试/clippy通过。运维可降低session_max_lifetime_ms；独立真机夹具用60秒窗口验证超上限拒绝，不改变基础回归夹具。

## 真机首轮发现与修复

rc57 x64 KVM在warm会话prepare回执验证处返回503；只完成3项，不算验收通过。host的prepared-result校验遗漏了session硬窗口扩展，仍用300秒上限。rc58将准备后回执的硬上限同步为600秒，prepare请求仍分别限制job为300秒、session为600秒，并继续校验回执不得超过实际请求TTL。新增真实Unix/vsock协议交换回归覆盖590秒session成功、超硬上限拒绝和job上限不放宽。rc57失败日志、包哈希与源码冻结记录保留，后继包复用源码未改动且已验证的guest/rootfs资产。

rc58同包warm29/API28/session26及双SDK基础回归通过；生命周期专用夹具误将四并发与两份jail身份组合，launcher按已有校验拒启。只修验收脚本分配四身份，在新life2目录重验；不改应用、guest、SDK或离线包。旧失败主回执保留，harness-revision.json绑定唯一脚本差异；不重复已通过的完整CI/QEMU/基础KVM。

后续实际读取按离线配置的默认256MiB核对，不再硬编码128MiB；双语言各26项及真实warm13项最终通过。源码冻结后只有三份验收脚本变化，应用/guest/SDK/包摘要不变。两次夹具失败分开保留；E2B计数由同候选44份双语言正反例报告支撑为22/34，未修改性能或生产门禁。
