# 签名模板 OCI 分发实施前自评审

对应 [ADR-0083](../adr/0083-signed-template-oci-distribution.md)。本记录先于产品实现；OPS-02 继续开放。

| 发现 | 严重性 | 实施约束与复核 |
| --- | --- | --- |
| registry 返回的 config/tag/公钥可能替代既有 root 信任 | 高 | import/pull 外部 digest、架构/backend、公钥和二进制必填；先验原签名，再处理大镜像；最后走原生产验证器；错误 key/过期/伪造元数据必须拒绝 |
| 单独传输只保留摘要而漏掉实际 SBOM/profile 核验 | 高 | 五角色精确集合；大小/摘要与已认证 manifest 交叉约束；最终验证 SBOM v7 SDK/OSv 约束与 FC/jailer 摘要 |
| v1/v6 unsigned 架构标签错配 | 高 | 架构必须外部传入，config 不授信；签名二进制摘要核对后再检查两份实际 ELF machine；v5/v7 自带 runtime/guest SDK 架构同步核验 |
| 下载未认证大 blob 或元数据无限读耗尽磁盘/内存 | 高 | 有界元数据先验签；role-specific size 上限与签名大小精确一致；流式校验长度/digest，取消停止；清理私有未发布目录 |
| OCI title/路径、symlink、重复 role 写出目标或覆盖旧模板 | 高 | canonical 相对路径、无链接、唯一角色与文件路径；可信父目录、专用锁和已有目标拒绝；只写私有 staging，全部校验后 rename；并发/恶意输入后旧目标字节保持不变 |
| 输入在初次验证与复制之间变化 | 高 | 从实际复制字节计算 digest，绑定最初签名 manifest 摘要；校验 staging 的完整生产签名后才发布，不依赖之前的文件属性 |
| 上传凭据在跨域 Location/redirect 泄漏 | 高 | 只接受显式受信同 origin，HTTPS 默认及 CA/mTLS；不打印远端 body/敏感 URL；独立 HTTP/TLS 负例验证 |
| 新工具误算作当前 rc77 的同包验收 | 中 | 当前 rc77 bytes/证据保留；新工具在后续候选打包，独立绑定组件输入；不复用 rc77 的绿色结论证明新代码 |
| 只做 layout 就关闭分发需求 | 中 | registry、独立互操作、双架构发行及实际模板验收完成前保持 OPS-02 进行中；各阶段分别给证据 |
| 工具生成大量重复镜像 | 中 | 测试逐模板顺序执行并回收，保留小型清单/签名/digest/原始日志；真实资产和完整候选继续在项目内保留 |

暂未发现需要用户额外授权的实现步骤。验证发现按实际失败补记；一般安全基线保留，不扩张为额外安全认证前置。

实施后复核：上述本地布局的信任、完整生产验签、架构、路径、篡改/大小、并发单次发布和复制中取消已由[110 项 native、30 项 ARM QEMU 及五套真实模板](../validation/2026-11-09-template-oci-layout.md)覆盖。首轮官方 schema 驱动对没有 `$schema`/`id` 的定义片段缺少 Draft 4 默认值，属验证缺陷；已保留失败并仅修订驱动，原导出字节直接通过，之后五套完整流程通过。原生产 verifier 提取前文件、242 输入源码快照和实际测试 ELF 归档保留。跨域凭据、registry 互操作及完整发行门禁仍未执行，不据本地布局结果关闭对应发现。

Registry 代码实施前补充：先核对完整本地内容再联网，避免把未核对的本地 blob 发送给远端；上传中再次检查字节。下载必须先认证小元数据，再读大镜像。错误不能包含响应 body、Authorization 或 upload Location query。只跟随同 origin 的只读跳转；写请求遇跳转拒绝。保留 Location query 的原始编码，不能用重新编码替代上传状态。manifest PUT 的未知结果必须携带原 digest，后续读回不通过不能报告发布成功。Basic/Bearer 静态凭据、私有 CA/mTLS 属本轮支持合同，不把未实现的第三方 token broker 宣称可用。采用独立 registry 程序验证实际互操作，不能仅靠自写 HTTP 夹具宣布分发通过。

Registry 实施后复核：65 项 native 与 ARM 用例集合一致，独立上游 Distribution 3.1.2 实际五模板、TLS/mTLS/Basic、六 blob 首传和再次 push 零新增传输、按 digest 读回及导入字节核对全部通过，见[本轮证据](../validation/2026-11-09-template-oci-registry.md)。测试身份与目录已退役，当前程序与固定上游测试依赖保留。

完整发行集成前补充：新工具不能加入旧包的 required 列表破坏回滚；只允许明确 CLI/手册两个新路径，并扩展既有 pack/verify/install/tamper 流程验证。新包的 root Linux BOM 必须逐字绑定实际 CLI；不修改 OSv 严格 guest BOM 的组件合同。阶段 2 验收过的两个静态 CLI 摘要应与新包内字节一致，registry 测试服务及私钥/认证夹具不得进入包。手册的运行内容离线自包含，开发链接/状态不进入目标机手册。最终完整 CI、ARM 安装包运行与指定服务器同包 KVM 保留，不用组件结论代替。

导入模板夹具实施前补充：五份导入字节相同不证明服务用了新目录。将可信配置中的artifact_root重定向到导入结果，服务挂载视图屏蔽原模板路径，并核对运行进程所见文件和实际VM的kernel/rootfs；包外的原载荷核对不受屏蔽影响。原允许入口、签名摘要、租户过滤及容量不改，OSv入口不可从传输metadata盲选。导入目录及父路径必须让实际非root API可读，不能因CLI私有staging的权限导致服务发现失败。逐模板释放重复layout，先保留描述符/原签名/日志并检查引用；只在服务确认停止后回收已用导入目录。新增本地namespace验证只能证明屏蔽/可读性，不能计作真实API或KVM通过。实际指定机批次继续按原cold/warm矩阵和ADR0084任务ID运行。

本地复核完成：七项反例、实际rc78的Linux/OSv导入和UID65534真实挂载视图通过，原83份载荷前后未变；临时layout、安装和导入副本均回收，见[阶段记录](../validation/2026-11-09-oci-imported-fixture.md)。四scope共15套的输入包已验证精确重建/验签，原13套不减少。Python/Node等实际验收工具显式绑定，不能把调用者PATH中的不同解释器静默代入受控任务。实际API/launcher视图和VM字节的新增断言仍待指定机执行，不用本地非root探针关闭该项。
