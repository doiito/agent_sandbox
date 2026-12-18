# 原生暂停完整安装包的真实KVM回归

依据[ADR-0136](../adr/0136-native-pause-full-package-kvm-validation.md)及[实施前自查](../reviews/2026-11-18-native-pause-full-package-kvm.md)，功能核对于2026-11-19完成。本轮使用ADR-0134的同一x64测试签名包`2026.11.18-native1`，SHA-256为`1ab4db2538ca9130549fc589613ddc521dafcff4a153b93e8cbbe25d0d7c2108`。实际安装和服务直接使用包内载荷，未替换API、launcher、SDK、MCP或签名引擎。

原21组已经通过，[原始范围独立核对]（未随公开源码上传，原路径：`../../results/2026-11-18-native-package-kvm/original-21-qualification-r1/receipt.json`）记录：基础15组516项、原生gRPC44项、OSv只读输入49项、Linux基础/代码cold/warm归档180项，共789个原命名检查。每组核对全部91项载荷、实际服务可执行文件与权限、正常doctor ready，以及服务/VM/job/cgroup/凭据和进程引用回收。候选源码身份仍为`e1ea4a327b8ce15411c532b992c35d5be3cc1d094f784a3e68038289551aafc0`、1385个文件。

最初独立汇总因原生归档探针的三个Go map租户隔离检查顺序不同而拒绝，实际业务任务成功。复核仅允许原连续三项排列，全部九个名称、唯一性及其前后顺序保持；最初拒绝、原任务InvocationID及原归档均保留，业务未重放。其余报告按原名称和原顺序核对。

补充九组已通过[独立资格核对]（未随公开源码上传，原路径：`../../results/2026-11-18-native-package-kvm/extensions-qualification-r1/receipt.json`）：双SDK生命周期52项、cold/warm文件监听86项、原生HTTP/gRPC/SDK/MCP暂停88项、代码/监听/TCP状态保持90项，以及完整三模板目录44项，共360项。本轮整包合计30组1149个命名检查。实际VMM状态和停止运行的vCPU分别独立观测，原进程、内存、代码上下文、监听和TCP连接继续；混合目录全局开启控制时，Linux基础和代码模板可暂停，OSv正常执行且不报告暂停能力。此前178项组件测试保留为历史依据，不替代此次整包结果。

watch夹具仍要求旧v4清单、目录探针误将stdin数据与关闭同时提交，两次原失败和清理记录保留。watch只修正当前签名v8版本及对应标签；目录只修正stdin调用，其余断言及产品保持。已成功范围复用，修复后仅补失败/未执行的范围。所有32个原任务（30成功、2失败）的终态和回收另外[统一复查]（未随公开源码上传，原路径：`../../results/2026-11-18-native-package-kvm/all-functional-cleanup-r2/receipt.json`）。

已从本轮实际成功归档提取56份新的E2B正/负行为报告，当前[机器门禁绑定]（未随公开源码上传，原路径：`../../results/2026-11-18-native-package-kvm/e2b-current-candidate-r1/receipt.json`）通过。原34项分母、同一28项支持范围及E2B pause的unsupported语义保持；使用本项目适配器，未宣称官方SDK未修改。旧契约及缺失报告情况另存历史，没有重建旧SHA或伪造旧报告。

新增KVM功能不代表正式性能或完整CI通过。新引擎的四路线各1000+5启动、独立补池观察和现行5/9/15ms门槛仍待完成；canonical CI仍受1307处历史证据链接缺失影响。此前[ARM同包65组功能覆盖](2026-11-18-arm-package-extensions.md)保持，ARM KVM、K8s及过期自定义域名TLS按用户既定范围暂缓。原40项需求不缩减，当前公开版本未改。

本轮只在确认无编译任务、打开文件或映射引用后删除派生Rust增量缓存，逻辑大小约477.6MiB；两架构候选摘要前后不变。库、源文件、实际运行依赖、签名包及唯一失败和成功记录保留在项目目录。

公开候选源文件和56份新行为报告按[实际凭据隐私核对]（未随公开源码上传，原路径：`../../results/2026-11-18-native-package-kvm/privacy-r1/receipt.json`）独立扫描；私有夹具、连接数据和原始审计归档不属于公开输入。本轮没有GitHub上传。
