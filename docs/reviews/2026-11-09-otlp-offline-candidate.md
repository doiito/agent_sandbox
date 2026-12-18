# OTLP完整离线候选实施前复核

依据ADR-0085与[应用接入验收](../validation/2026-11-09-otlp-api.md)。先冻结设计和本轮输入，再集中一次完整CI、双架构完整包及安装/QEMU；不因单个文档或工具变更高频重建guest。

1. 使用原rc75 mimalloc/musl资产、默认rootfs和v7-r2代码/OSv科学镜像；冻结真实字节、签名链、BOM和许可证输入。正式运行依赖仍在项目assets内，不将验证scratch当作发布依赖。
2. 新包包含实际API接入和独立OTLP手册；bootstrap只扩充可选文档路径，旧required集合保持。包内API须逐架构匹配此前33项native/ARM及实际非root/官方Collector验收绑定的程序摘要；不能只凭源码相同宣称同包通过。
3. OCI工具间接链接sandbox，新增OTLP配置可能改变其字节。记录与原独立registry验收程序是否一致；字节不同不能借用旧程序互操作结论。完整CI及新包实际安装后的CLI导出/拉取/导入、ARM实际CLI组分别验证新程序，指定机导入模板/KVM仍保持待验收。
4. ARM保留原完整组、无网卡、签名安装、SDK/MCP、glibc工具闭包、mimalloc、代理、inference、pool等断言；增加OTLP应用用例及新包实际API探针。验证专用Go探针使用已安装API、非root进程、mTLS和受控launcher/receiver，不能计作实际VM/KVM或生产内存/启动性能证据。
5. QEMU内存/墙钟沿用上一完整候选6144MiB/600秒，仅用于测试负载；不改原64MiB、启动2/5/10ms、千次采样或长稳门禁。失败保留原输入/输出，先定位再决定修复，不因观察超时重启任务。
6. 每个验证进程终止后核对引用，及时清理重复stage、安装副本、QEMU展开目录和临时凭据；保留当前签名候选、有效基线、实际执行ELF的压缩字节与完整原始证据。本轮仍为测试签名候选，未替换rc75有效KVM基线，未满足正式发布条件。
