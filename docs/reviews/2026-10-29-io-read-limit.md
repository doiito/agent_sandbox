# io.max 读取限额真机自评审

日期：2026-10-29。依据 [ADR-0002](../adr/0002-host-enforced-isolation.md) 与 SEC-03。已有 [IO 写入真机证据](../validation/2026-10-29-io-limit-rc11.md)；读取限额仍只有配置值检查。

| 风险 | 测试约束 |
|---|---|
| 低读取配额拖慢 VM 启动，导致误报或宿主压力。 | 新建单独 fixture，仅其中的 `io_read_bps=1048576`；原 VM 有 60 秒 TTL，探针最多读取 8 MiB，超时后停止。观察真实 VM 已进入叶子且正在运行，才释放探针。 |
| 缓存或稀疏文件绕过真实磁盘读取。 | 在任务开始前、叶子外向 fixture 自有文件实际写入 8 MiB 并 fsync；探针用页对齐缓冲和 O_DIRECT 读取。若文件系统拒绝 O_DIRECT，则不以缓存读冒充验收。 |
| 读取在错误设备或 cgroup。 | 核对 VM 和阻塞探针的 `/proc/<pid>/cgroup`，核对叶子 `io.max` 含父设备 `8:0 rbps=1048576`；比较 `io.stat 8:0 rbytes` 增量与读取耗时。 |
| 后续任务被限额或测试残留影响。 | 验证原 VM 和新 VM 均成功，工作目录/cgroup 叶子为空；fixture 停止后清除临时凭据、配置及测试文件。 |

实施：[`scripts/e2e-io-read-limit.py`](../../scripts/e2e-io-read-limit.py) 和 fixture 构造器的 `--io-read-bps` 参数。指定服务器的 `v20` 隔离 fixture 中，`io.max` 为 `8:0 rbps=1048576 wbps=52428800`；8 MiB O_DIRECT 读取耗时 8.002 秒，任务叶子 `io.stat 8:0 rbytes` 增加 8,388,608。原 VM 与后续新 VM 都成功，工作目录和 cgroup 叶子最终为空。原始结果与清理记录见[真机验收](../validation/2026-10-29-io-read-limit-rc11.md)。此项只验证指定宿主上的单任务读取节流，不替代并发跨租户噪声或长稳验收。
