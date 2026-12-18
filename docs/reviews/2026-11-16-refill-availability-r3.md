# rc90 补给观察的隔离网络命名空间修正

保留[原观察设计](2026-11-16-refill-availability.md)的四路线同配置、32 个全部样本、保守补给上界、唯一消费者/替代 VM 和独立清理。产品与原正式 4000 样本不变。

r1/r2 都未发送消费者。r1 连接错误先被误判为 Type=exec 启动时序；r2 的初始 25 秒等待耗尽，但独立 wait-pool 已从 API 的隔离网络读取正常 ready。源码复核发现新 exercise 缺少正式 benchmark 和原 Linux fixture 都执行的 setns，因此它仍从宿主 netns 请求隔离 API。保留两次失败及最初错误诊断，不将它们改记成功。

r3 在建立 SDK/TLS 客户端前进入本夹具 API 单元 MainPID 的网络命名空间。限定私有根目录、PID>1，绑定 PID start ticks，检查 setns 返回以及本进程命名空间 inode。初始化只读等待保留，但运行期传输/认证/协议错误不隐藏，POST 永不自动重试。四个 namespace 反例连同原 11 项共 15 项通过。

提交前确认 r2 原任务已终止、输入未变、清理通过且 samples 为空。新的任务 ID 仅执行尚未开始的 128 次消费者；四条已合格正式路线不重跑。
