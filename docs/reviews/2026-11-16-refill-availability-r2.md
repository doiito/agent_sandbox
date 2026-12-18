# rc90 补给观察初始 API 就绪等待修正

沿用[原设计](2026-11-16-refill-availability.md)的四路线配置、32 个全部样本、消耗与新替代 VM 审计关联、完整单调区间和独立清理。产品、正式 4000 样本、门槛及工作负载不变。

原 r1 任务 `c0fbd31b4ecb408f94ab34abec82a520` 的首个初始 doctor GET 发生在 Type=exec 服务启动和 HTTPS listener 绑定之间，SDK 返回 TransportError；实际消费者为零。保留原失败终态、空 samples、源文件和清理证据，不重放原 ID。

新 r2 只在首次初始化阶段对只读 doctor 的临时 TransportError 等待，仍受 25 秒上限。认证/协议错误不变成就绪，初始化成功后的任何 TransportError 仍直接失败；POST 消耗请求始终只发送一次。新增三个反例连同原八个边界检查共 11 项。

提交前核验 r1 已终止、MainPID=0、输入未变、没有业务重放，独立清理通过且原 samples 为空。然后使用新根目录及不可变任务 ID 执行此前尚未开始的 128 次消费者，不能以重复成功采样替换失败数据。
