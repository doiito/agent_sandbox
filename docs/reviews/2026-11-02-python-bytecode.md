# Python 预编译缓存实施前自评审

对应 [ADR-0044](../adr/0044-checked-source-python-bytecode.md)。结论：先做独立资产实验，不改变已验收模板。

| 风险 | 约束与验证 |
|---|---|
| 优化级别关闭用户断言或剥离文档 | 显式 optimize=0；验证 `__debug__`、失败断言、库文档与版本，原工作负载完整保留。 |
| 主机 Python 版本不一致 | 使用已固定、由现有构建生成的 CPython 3.12.16；记录 magic、执行文件和 libpython 哈希。 |
| pyc 与源码失配或不读取缓存 | checked-hash header 与源码逐项校验；导入参考中阻止源码编译来证明缓存命中，并独立验证修改源码会触发重编译。 |
| 硬链接实验污染原闭包 | 原文件不写入、不 chmod；清单先解除链接再重建，只新建 pyc；前后校验原 inventory。 |
| 路径含本地构建目录，泄露或破坏 traceback | 编译 filename 使用固定 guest 路径；清单同时记录 guest 源路径和 pyc 路径。 |
| 镜像变大、内存不降或导入更慢 | 完整任务、分阶段 sysinfo 和 64MiB 原期限对照；失败结果保留，未验证不发布。 |
| 重建镜像悄然换内核/agent | 构建清单来源显式记录，核查 kernel/agent/wrapper 与 rc49 的哈希；临时 manifest 必须 finally 恢复。 |
| 原始证据不匹配当前脚本 | 保存实际上传脚本、payload、配置、结果与哈希；区分诊断和签名 API 验收。 |
