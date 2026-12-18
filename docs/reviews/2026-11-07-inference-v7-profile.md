# 推理 v7 签名与镜像接入实施前自评审

接续 [guest 组件结果](2026-11-07-guest-inference-result.md)和 [ADR-0081](../adr/0081-controlled-remote-inference-and-task-billing.md)。保留完整 Linux 双架构、现有 x64 OSv、离线安装、cold/warm 和同候选 KVM 范围。

v7 增加显式 `guest_inference`：版本、架构、固定 transport 与完整固定 SDK 路径摘要。Linux 要求六个实际 Python/Node 文件及有效 CodeRuntime，OSv 要求四个 Python 文件、x64 ABI 与 `/python3.12.so`。只给 feature 字符串、缺文件或借旧版本附加 SDK 描述都拒绝。

SDK 由项目源码复制到实际镜像，生成器先核对共享合约。构建后的 ext4/ROFS 独立提取与清单核对继续作为门禁；SDK profile、实际文件摘要、镜像 hash 和 SBOM 文件组件必须一致。目标机依据受信签名、镜像及 BOM 摘要核验，不新增 debugfs/Python 等运行依赖，也不运行镜像内代码来判断可信度。

Linux v7 保留 code/watch/port/preview 现有选择性能力，OSv v7 保留 upstream/module/ROFS/environment/stdin/pristine 规则。OSv proxy 只由 root 在具体任务 cold boot 或独占 warm claim 后挂接；pristine 不持有租户 grant。现有 C ABI 直连不需要新 guest relay，none 模式没有宿主 listener。新 schema 不代表已完成实际镜像或发布验收。

先定向验证 profile、签名/BOM 矛盾、旧版本拒绝、能力及 pool 规则，再验证实际 Linux/OSv 镜像。共享格式与客户端版本变化扩大到相关 SDK/MCP 回归；完整候选再集中全 CI/同包 E2E。保留依赖和必要证据，及时清理失败镜像与展开副本。
