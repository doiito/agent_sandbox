# SDK 夹具就绪预期自评审

2026-11-11，修改前审查 [ADR-0097](../adr/0097-sdk-fixture-explicit-doctor-expectation.md)。

| 风险 | 处理 |
| --- | --- |
| 将严格 false 改成不检查 | 保留默认 false；显式标志严格 true；实际值必须是对应布尔值。 |
| 标志在进入 namespace 时丢失 | 两种语言的子进程 argv 显式转发，实际 KVM 验证 namespace 内 SDK 返回 ready=true。 |
| 隐藏原失败或减少分母 | 原 r1、26 项 API 等成功记录和失败日志保留；修复用新 ID/根目录，完整保留原 516+44 用例。 |
| 为验证变化重跑全部构建 | 发行包、SDK 产品、API/launcher/guest 字节保持，仅做脚本语法及受影响组的真实 KVM 检查。 |

结论：允许修正验证工具并补验受影响组；原失败不能改记成功。
