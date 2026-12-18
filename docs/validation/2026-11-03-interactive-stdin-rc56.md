# rc56：交互 stdin、guest 写入确认与背压下取消

> 附件可用性（2026-11-19）：本页部分历史验收附件已缺失，已逐处标注并保留原路径。历史结论原文保留，不代表附件现仍可取得，也不为当前候选放行。

按 [ADR-0053](../adr/0053-bounded-interactive-command-stdin.md)完成 Linux 后台命令的交互 stdin、显式 EOF、分离提交/确认与双 SDK/E2B 委托。保持[功能优先和基本安全](../adr/0049-functional-delivery-and-baseline-security.md)，没有恢复全面漏洞深审；OSv 未改，没有重复其完整昂贵矩阵。

## 行为与限制

后台启动 `interactive_stdin=true`（E2B `stdin=True/true`）创建非阻塞管道；默认仍关闭，旧同步 run 明确拒绝启用。文本 UTF-8、二进制原样传输。每块最多16KiB、每命令1MiB/256次事务，一次一份未确认输入；双方均限制。guest 在 protocol/job/nonce/sequence 绑定的可信执行连接上传回实际 written_bytes，只有写入管道后才确认，不声称应用已消费。

POST `/v2/sessions/{id}/commands/{command}/stdin` 返回202票据，GET `.../stdin/{sequence}` 返回 pending/delivered/closed/failed。launcher 不在串行会话 RPC 中等待慢管道；guest 继续排输出、接收取消和回收子进程。EOF 关闭写端后确认，写已关闭/未启用输入分别返回409 stdin_closed/stdin_unavailable；并发等待返回429 busy，超限413 stdin_limit，缺失/已结束/外租户404。提前关闭读端会返回明确写入失败；未确认事务随进程结束或取消记失败。

输出观察断连不关闭输入。双 SDK 的 send/close 等待确认，但不自动重发；观察超时可用已知票据续查。POST 传输失败未获得票据时结果不确定，应使用应用幂等协议或取消命令，不能盲目重试。原执行上限、会话租期和输出/历史限额保留。使用见 [Python](../../sdk/python/README.md) 与 [Node/TS](../../sdk/node/README.md)。Linux 一次性 jobs、OSv 原生流式/交互输入、自定义用户及 PTY 不在本批新增能力中。

## 验证证据

- [完整 CI]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/ci.log`）一次通过：Go test/vet/race、Rust test/clippy、静态编译、协议回归，Python30项、Node17个具名用例及固定TypeScript声明检查；guest33项通过、1项挂载特权检查由QEMU执行。新增真实子进程测试验证分段二进制/EOF、4KiB管道写满时输出与快速取消、无效输入控制拒绝。Go定向race覆盖票据/单信用/额度/绑定、HTTP大小/租户与观察并发。
- [ARM64无网卡QEMU]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/arm64-qemu-receipt.json`） **32组通过**，含实际签名包安装、包内SDK/mkfs、guest/allocator/池/会话与新增stdin测试。新增测试放入已有streaming与transport组，没有靠拆组增加数字。ARM64 KVM按用户范围免验。
- [x64同包KVM主回执]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/kvm/kvm-receipt.json`）：warm pool29、API28、session26、安装包内双SDK **v8** 全部通过。Python28项、Node25项stdin断言覆盖PID/句柄文本和二进制写入、断连重连后继续输入、空/有数据EOF、重复关闭运行输入、EOF后写/默认禁用/提前关闭读端、缺失PID和跨租户、背压观察超时后票据仍可查询、busy、背压下取消确认与会话复用，以及真实 **64×16KiB=1MiB** 写入/计数、超限拒绝后仍能EOF。原Bash命令24/25项及原生后台22/55项继续通过。
- [实际warm路径]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/warm-stream/results/warm-stream.json`） **9项通过**，增加预启动VM领取后的文本/二进制输入、输出断连重连、EOF与原会话继续运行；原nonce绑定、取消与文件流程保留。

三套服务器夹具每套 **41个安装文件**均与候选摘要一致。[冻结来源]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/source-binding.json`）记录223份源码/测试/脚本，验收期间未改运行代码。主归档SHA-256 `1cf6973397faa93b39f8159a97f5dec7fd4394a88698fd6fd2b08f61e10c87f0`，warm补充为 `4690a654be6f9ef664c09b69c68e0555f89b5e2bed0d8beae2d0252a04a87c9f`。

## 交付与剩余工作

- x64：`dist/osv-sandbox-2026.11.03-rc56-linux-amd64.test-signed.tar`，SHA-256 `17086fcb5570a5dd7953b937828e02ea97925aaab8877e5009e72a788cde654b`。
- aarch64：`dist/osv-sandbox-2026.11.03-rc56-linux-arm64.test-signed.tar`，SHA-256 `617b4ccd054d730061cbb936528c4a604a63f8659de5fb9932e393015ce58675`。

对应独立安装器 `dist/osv-offline-release-rc56-linux-{amd64,arm64}` 配测试公钥使用。新guest模块加入musl来源校验；mimalloc、Bash、第三方库、源码和最终制品均在项目，不新增目标机依赖或下载。

[固定E2B审计]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/e2b-matrix.json`）为 **19/34**，新增 send_stdin/close_stdin 两项，七个命令操作均具同候选双语言真实正反例。旧rc55索引/证据保留；距离28项仍差9项。完整生态、OSv流式与其余原始运行时/MCP/网络/观测需求继续跟踪。[启动性能门禁]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/startup-gates.json`）仍为target_met=false，功能/QEMU不充作性能达标；正式签名、生产流量和用户延后的域名证书尚未验收。

[服务器退役回执]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/server-final-cleanup.json`）确认三套unit、VM UID进程、任务/cgroup与临时凭据无残留，释放602771456字节可重装副本。[本地清理]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/local-cleanup.json`）删除重复staging、上传归档和QEMU镜像，释放543268864字节；最终包、安装器、实际依赖和证据保留。[汇总回执]（历史附件已缺失，原路径：`../../results/2026-11-03-interactive-stdin/acceptance.json`）记录精确摘要。
