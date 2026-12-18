# Egress fetch 实施前自评审

对应 [ADR-0057](../adr/0057-bounded-authenticated-egress-fetch.md)。

| 核对项 | 设计与证据要求 |
|---|---|
| NET-01被缩成普通宿主fetch | 明确公共引擎是guest代理的基础，本批仅network_fetch；guest代理未接入不报告network_egress或NET-01完成。 |
| MCP绕过API授权 | net.fetch只访问既有mTLS API，API固定Unix后端；daemon peer UID和同一租户token双校验。 |
| API被迫获得直接出网/外部监听 | 独立非root egress进程，无新增TCP监听；停止/禁用时无fallback。 |
| DNS与拨号检查脱节 | 全答案检查后仅字面IP拨号，HTTP Host/TLS SNI保持原始允许主机；每跳重新检查。 |
| 重定向扩大授权或泄密 | 每跳精确origin/IP检查；跨origin清空调用方报头，拒绝TLS降级，跳数/总期限有界。 |
| 内网/IPv6旁路 | 缺省拒绝私有/loopback/link-local/metadata/保留网段；明确CIDR与origin双授权，IPv4-mapped统一处理。 |
| 改变VM quota或耗尽宿主IO | 独立全局/租户网络槽位，既有租户速率限制，帧/报头/body/期限均有界；和VM持有槽位分开。 |
| 取消不释放连接 | 实际慢上游、MCP EOF/API断连、超时后slot恢复验证，不仅检查返回码。 |
| 审计只记录成功或含秘密 | 拒绝/逐跳许可/完成均记录，出网前持久化；记录只含origin/IP/计数等，日志错误拒绝新出网。 |
| 离线或回退被新增服务破坏 | 静态双架构程序/文档/配置/unit进入签名包与SBOM；switch须核对第三个服务已停止，旧包仍可验证安装。 |

已通过[rc63/rc64验收](../validation/2026-11-04-egress-rc64.md)：完整运行CI与Go race、本地真实进程14项、最终双架构51文件与ARM QEMU38组、x64cold/warm网络各28及完整受影响控制面回归，另有最终包信任/模板7项。发布增量补齐公共CA数据/许可证/SBOM，所有服务/SDK/VMM逐项摘要相同后复用运行基线；未重复全量回归。四夹具退役与48/51载荷复核后清理约2.24GiB。guest代理/NET-01其余部分未完成，E2B仍22/34且只绑定真实rc63报告，完整性能/生产门禁保持未通过。
