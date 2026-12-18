# 离线包契约路径补充复核

对应[ADR0087](../adr/0087-offline-rest-wire-contract.md)。在生成器、wire定向测试通过后，检查实际签名打包器发现：现有闭合allowlist尚未允许`docs/contracts/openapi.json`和`docs/API-CONTRACTS.zh-CN.md`。已启动的完整CI冻结的是此前源码，不在运行中修改输入。

设计处理：先通过公开Pack入口记录这两个路径的原拒绝；待原CI终态确认后，仅将两个固定公有文档路径加入allowlist，不泛化放开docs子树。扩充原Pack/Verify/Install/篡改测试，证明两文件由签名清单携带并安装，且相邻private.key/任意schema/hook仍被拒绝。原CI结果可作为未变部分基线，再按字节绑定仅补受影响offlinebundle/CLI的普通、race、vet和两架构编译；不重复未变的Python/Rust/HTTP全套。

这两项保持可选，不使历史签名包或回滚基线失效。新构建脚本始终检查并携带canonical契约，实际候选验收还须核对归档成员与源schema字节一致。该补充不改变运行时准入或原性能门禁。
