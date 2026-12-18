# 签名 OSv 模板实施前自评审

基线：[ADR-0009](../adr/0009-signed-osv-template.md)。以下发现按签名制品、配置和 guest 信任边界审查；测试结果须在实现后另行记录。

| 发现 | 严重性 | 实施与验证约束 |
|---|---|---|
| v1 只绑定文件，不绑定 OSv backend 和模块入口 | 高 | OSv 必须使用 v2；签名 backend 精确匹配，配置入口是签名清单子集；v1 即使签名正确也拒绝 OSv |
| v2 中模块列表含路径穿越、重复或非规范路径 | 高 | 签名前与验签后均用统一路径规则检查，要求排序、唯一、非空 |
| OSv 使用 Linux SBOM 会错误声明 guest 内容 | 高 | OSv profile 单独生成组件清单，记录真实内置 agent/模块及上游提交；检查没有 BusyBox/Linux guest/Cargo 条目 |
| 仅检查 manifest 签名而不检查实际运行文件 | 高 | 保留 kernel/rootfs/Firecracker/jailer/SBOM 的哈希、大小、有效期、路径约束；负向篡改测试 |
| 测试密钥或诊断模块被误认为正式模板 | 高 | 测试制品显式标注，私钥不入库；生产门禁不因本轮签名验证而放开 |
| 验证器从包内公钥或 manifest 自取期望值造成自证 | 高 | 公钥、kernel/rootfs 摘要与运行入口策略由带外参数传入；本地和指定服务器用独立取得的验证器测试 |
| SBOM 已签名但内部声明与 manifest 不一致 | 高 | v2 验签后交叉检查提交、入口模块集合及 kernel/rootfs/VMM 哈希；不同目录同名模块用 guest 全路径标识 |

复核：v2 profile、OSv 专用 SBOM、项目内模块构建产物和独立静态验证器已实现。本地定向负向测试及指定服务器无路由 6/6 验证通过，结果与保留门禁见[模板候选验收](../validation/2026-10-29-osv-template-r1.md)。这只关闭了签名模板候选和 SBOM 声明一致性风险；独立 launcher/mTLS/模板兼容和正式发布门禁仍开放。
