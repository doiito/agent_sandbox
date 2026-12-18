# Guest proxy 设计自评审

日期：2026-11-04；关联 ADR-0058。先按用户优先级实现功能和普通边界，再进行受影响功能验证。

- 采用 vsock 能保留无 NIC 缺省，复用现有 VMM 通道、egress 进程和离线构建链。guest 代理能力必须等实际接线后广告。
- 不能把 guest 自报 tenant 或 root 普通 HTTP header 当作认证：必须从已通过 SO_PEERCRED 的实际 Unix 连接取得 UID；专用入口仅显式开启且 UID 0。
- 透明 CONNECT 不能证明加密后的 Host/证书验证。检查真实 ClientHello 可见 SNI，固定目的 IP，记录这种边界，不引入 MITM CA 或假探测。
- 必须从报头解析阶段就占用有界连接槽，超限/EOF/取消等到两侧退出。net/http Shutdown 不自动回收 hijack，网络连接必须显式绑定服务 context 并单独跟踪关闭。
- 传输级报头限制不能只依赖 bufio.Reader 大小；先用硬限制读取到空行，再解析。HTTP 响应 completion 审计成功后才返回；CONNECT 流式数据不能撤回，结束审计如失败记录服务故障并阻止后续连接。
- warm VM 不能预装 tenant 权限；持久依赖与产物放项目目录。新增 guest 产物验收前不删除现有已验证回滚集。

当前实现/验收状态应在配套验证记录逐项更新；本设计评审不替代实机验收。
