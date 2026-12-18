# 会话目录订阅实施前自评审

日期：2026-11-04；对应ADR-0062；状态：实施前核对及rc70本批功能验收完成，原目标继续跟踪。

实现定向复核（实机前）：guest独立5002通道、prepare及legacy ACK前发布权限、host独立短RPC和全局owner会话索引均已实现。同步run期间查询会话身份也走独立短RPC，以便MCP查询真实模板。宿主的游标释放、深拷贝、溢出、配额、历史淘汰、停止与跨租户隐藏测试通过；Go race定向检查通过。Python47、Node28命名用例及TypeScript通过，覆盖增量事件、回调背压/失败与onExit一次。guest13个监听用例与clippy通过。上述仍是本地实现证据，双架构最终包、ARM真实inotify及x64 cold/warm实机验收待完成，固定兼容率仍为22/34。

rc69实机发现满4个监听时，停止一个后立即重建连接被丢弃；原测试只覆盖单个serve，未覆盖完整listener的线程列表与accept时序。新增完整listener回归在旧逻辑稳定失败；修复为线程满时不accept，先join释放再接收backlog，16次立即替换及14个监听用例通过。保持物理线程4个上限，并将就绪前传输丢失归为unavailable。rc69失败证据保留，新候选必须重跑完整CI、双架构包、ARM及真实x64 cold/warm，不能复用失败为通过。

- 主guest连接和owner RPC都可能在同步run中阻塞；两个层次都要独立，不能仅增加guest线程就宣称事件可并发获取。
- 不能用文件列表差分冒充实际短暂事件；inotify合并与溢出必须真实报告。序号只定义事件交付顺序。
- 所有路径由workspace held fd约束；递归目录移动/移出及descriptor重用需防止错误名称和watch泄漏，不跟随symlink。metadata为best effort，删除事件允许无entry。
- pristine先无权限，prepare后绑定正确session/nonce；冷路径和池路径都验证。root owner/全局ledger仍只有一份，watch不借另一个VM或延长TTL。
- 数量/递归目录/队列/帧固定上限，慢消费者终止有错误，取消和session close释放fd/线程；不能在锁内等待网络或guest事件。
- API/MCP/SDK必须用会话实际Linux模板能力，默认OSv时不得误判；旧签名模板不提供新能力。
- Node await回调，失败停止并只调用一次onExit；Python新事件游标不可重复或静默跳过，stop与租期结束状态明确。
- 最终功能证据须来自双架构包、ARM QEMU真实内核事件和x64 cold/warm实际VM；不以设计、fake事件或旧rc68证据标本功能完成。

rc70最终六份同包夹具全部通过：监听Python各24/Node各19、MCP各33，核心/代理/生命周期/混合模板通过；ARM实际inotify等48组通过。CI后两处验收脚本调整为异步销毁的5秒有界实际归零，以及严格v3/v4代理特性列表；产品/包字节未变，416个其余输入在修订时不变，失败与原脚本保留。最终cold/warm清理等待100.121/99.445ms。46份双语言报告使固定E2B为23/34，28项仍未达标。九份新旧夹具核对无残留，真实资产与回滚保留。详见[验收](../validation/2026-11-04-directory-watch-rc70.md)。
