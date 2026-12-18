# 原生 VMM 暂停控制实现前自评审

日期：2026-11-18；[ADR-0131](../adr/0131-native-vmm-execution-pause.md)与[详细设计](../design/NATIVE-SESSION-PAUSE.zh-CN.md)；产品能力仍关闭。

| 发现 | 处理与必须验证的边界 |
| --- | --- |
| cgroup freezer 在当前受支持的 KVM 宿主上不能完成组确认 | 原失败和原观察器失败均保留，复用原始线程数据作结论；拒绝此机制，不削弱完成条件 |
| 固定旧 VMM 裸恢复会影响新的 vsock 请求 | 候选固定 v1.16.2，官方摘要核对；必须实际 KVM 验证新连接与原内存状态 |
| 升级 VMM 破坏原签名 engine 绑定及快照格式 | 新清单和独立候选；不覆盖正式包，不复用旧性能结论，不声明快照迁移 |
| 通用 HTTP transport 可能隐藏重试，写超时可能已生效 | 单连接单请求、一次 PATCH，显式 attempted；未知结果不反向写入，owner 回收 |
| Unix 路径链接/替换或错误 peer 导致控制别的实例 | 保护 workdir、socket inode、SO_PEERCRED、活代次和完整租约前后检查 |
| warm session ID 与实例 ID 不同 | GET 返回 jailer instance ID，并核对版本/app_name/state；用真实 cold/warm 反例验证 |
| 读响应无界或取消没有关闭 FD | 有界完整 HTTP/JSON，取消关闭 socket；以故障 Unix server 检查取消及连接退出 |
| 控制锁阻塞 TTL/Close 或暂停唤醒执行来收尾 | 独立转换锁、短生命周期锁、host 销毁；后台 port/watch 和原有命令期限仍需专项接入 |
| 在组件成功后提前宣布接口可用 | capability=false；必须完成同包接口、双 SDK/MCP 与资源回归后才能开启 |
| 仅检查 GET 的版本字符串，或把新旧架构引擎混配 | opt-in 在 Manager 取得资源前同时检查已验签的两个可执行文件摘要；配置默认关闭，OSv 不改变启动方式 |
| 重新签名时把旧 guest 或新 VMM 误记为当前发布整体通过 | 新元数据保留原 guest 摘要、更新实际引擎与 SBOM，组件夹具独立命名；当前正式包不变 |
| standalone 控制测试绕过真实 VM owner 或配额 | 使用真实 Manager/Session、注册租户、物理/活动预留与实际 warm pool；同时拒绝错误租户，验证暂停时预留仍占用和销毁后的重新准入 |

结论：允许先实现并验证控制组件；以上处理是设计门禁，尚不构成产品或发布通过证据。
