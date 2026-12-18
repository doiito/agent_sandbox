# ARM扩展夹具实施前自查

日期：2026-11-18；依据[ADR-0135](../adr/0135-reproducible-arm-package-extension-validation.md)。

已检查当前54组命令、历史55/58/59/60/61/62/65组文档及公开测试源码。缺失的是扩展驱动和已安装API专用探针，不以已有计数替代功能覆盖，也不重建虚构的历史报告。公开新探针放tests，不进入产品包，不改变已冻结候选。

进程探针要验证实际API ELF与非root UID、同监听器H1/H2/gRPC、认证拒绝和真实collector三信号；descriptor与OpenAPI必须读取安装目录，不能仅检查编译进探针的常量。协议launcher明确拒绝执行任务、doctor为not-ready；collector与fixture都是受控依赖，不是KVM或官方collector互操作证明。信号检查必须解析非空实际记录和内容，不只看HTTP成功码。

预检保留了两项探针假设失败：当前RPC方法实际名为PauseSession/ResumeSession，且Health/Readiness沿用无需Bearer的健康契约。认证拒绝必须使用受保护的PrometheusMetrics检查；这只修正夹具目标，不改变服务认证规则。实际描述符与Bridge源码已逐项核对。

所有子进程只由自身句柄终止和wait；监听器、连接、测试密钥和安装副本应独立回收，失败日志保留。QEMU缺项使用原包、固定输入和明确分母；零匹配测试、跳过或不存在的可选探针不能算通过。归档大文件与同尺寸变化检查分别配置足够容量和真实ext4，不改变产品上限。此前54组与新组按具体命令合并，不能改写旧65组证据。
