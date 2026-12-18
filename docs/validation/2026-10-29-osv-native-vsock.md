# 2026-10-29 OSv 原生 vsock 真机验证

## 对象与可复现构建

上游 OSv 固定提交 `0e34e4dc2b278b7f64e4169abbf297b7de46fb6b`；仅初始化 musl 0.9.12/1.2.1、kbuild、ACPICA、apps 子模块。测试对象是本仓库 `osv-native/` overlay 构建的真正 virtio-vsock 驱动和原生 C 测试应用；不是 Linux guest 或旧 OSv 串口实现。构建器 `osv-sandbox-native-builder:ubuntu22.04` 在 Ubuntu 22.04 基础镜像上补齐 pinned source 所需依赖，Docker 构建命令使用 `--network none`。生成命令：

构建器本地 image ID：`sha256:3ad44cf7407759821f42dbc30e6dd769a2ad53238f07fbe48f3e52609907ea3f`。本次并未发布内容寻址镜像到远端 registry，故该 ID 是本机证据而非跨机器供应链证明。

```bash
bash scripts/test-osv-vsock-protocol.sh
bash scripts/build-osv-native-vsock-test.sh
```

内核配置为 `agent-sandbox`：x64 modern MMIO、virtio block/vsock、ROFS、无 PCI/ACPI/NIC/网络栈。`build-osv-native-kernel.sh` 检查实际配置与 stripped ELF 的 8 个导出 C ABI 符号。测试应用独立于产品 agent，镜像以 64 MiB raw 格式供 Firecracker 使用。

| 制品 | SHA-256 |
|---|---|
| `loader-stripped.elf` | `41b8a640de034e44a3a749ce4923cd5b0ba4d981b9f19cfc080d2288440cd5b3` |
| `usr.img` | `020f73815742a23951ce29e684577910a46388843c0cec8f4a0a459315f28f80` |
| `osv-native-vsock.raw` | `feb14d96c03c099e47a448a9184281d88fe68be664ee723058a67f0c87e0c5a3` |
| `vsock-test.so` | `641c68faa30c8fb708e95c071d990358d36243e03c0d91fc147ed03289a1111b` |

## 指定真机

服务器 `validation-host`：Firecracker/jailer 1.16.1，KVM 可用。`scripts/e2e-osv-native-vsock.py` 在独立 `/var/lib/osv-native-vsock-validation-20261029` fixture 中启动 jailer；VM 1 vCPU/128 MiB，Guest CID=3、无 NIC、只读根盘。jailer 使用 UID/GID 220200、seccomp 模式 2、有效 capabilities=0；实读 cgroup 限制 memory.max=256 MiB、swap.max=0、cpu.max=`100000 100000`、pids.max=64。

真机 Firecracker SHA-256 `2fd0171309af7e24cf8dafc8a6f921c1434c49b5f9349bb996b7ed0a4deb8aa7`；jailer SHA-256 `1f3a0c1fe86212d0001819bfe0819071c01208b3ccc9398c3b3bc1b84cf21edd`。

最后一次真机测试 `ok=true`，13 项检查通过：关闭端口拒绝；0/17/262144/1048576 字节完整回显；8 个并发连接；guest→host 半关闭；host→guest EOF；guest 主动连接 host:6000；不存在的 host:6010 返回 `ECONNREFUSED`；接收超时；最终确认。测试完成后，独立 jail 目录及 cgroup 已删除，未留 Firecracker 进程。原始 JSON 保存在忽略目录 `results/2026-10-29-osv-native-vsock/e2e-result.json`（SHA-256 `bdb0a36010083033814460042746a0c75c8cbcb754b3942ba3f315badc8ace0d`），其中含宿主进程信息，不提交仓库。

主机 UDS 写方向关闭后的 guest 反向回写在本次 Firecracker 测试中失败；验收只声明 guest 收到 EOF，不把它作为双向半关闭成功。transport reset、畸形帧、长期/高并发压力、产品 agent 与 API→launcher→VM 端到端还未验证；生产 readiness 仍为 false。域名 `nas.ubiz.cc` 的原证书已过期，用户要求先推进其他工作，故未执行域名 TLS 验收。
