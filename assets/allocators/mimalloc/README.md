# 静态 musl allocator 构建资产

Rust mimalloc 0.1.52 / libmimalloc-sys 0.1.49，实际 C 实现 3.3.2。发布配置为 secure=4、no_thp、C -O3，不覆盖 C malloc/free；两个 Rust musl guest 的全局堆使用 mimalloc。Go 堆和 OSv 内核堆分别保留原实现。

源包、完整 Cargo vendor、头文件/sysroot、许可证、实际静态链接库与最终 guest 都位于项目目录。目标 Linux 安装与运行不需要 Cargo、编译器、动态 mimalloc、网络或 /tmp 中的库。源码构建仍需要 Rust musl targets、LLVM ar、Clang，以及 ARM 后端或项目 Dockerfile 构建的本地镜像。

首次准备头文件：`python3 scripts/prepare-musl-headers.py`。构建入口 `bash scripts/build-musl-guests.sh amd64` 与 `arm64` 使用项目 .cargo/config.toml；输出目录必须不存在，可用 MUSL_GUEST_OUTPUT 指定新候选目录。ARM 容器实际编译使用 --network none。固定 SOURCE_DATE_EPOCH 与日期宏，并核对实际预处理输出，兼容 Clang 14/20；这不代表 ext4 镜像的 UUID、时间等全部已经可重复。

构建后运行：

```sh
python3 scripts/check-musl-allocator.py --architecture amd64 --artifacts "$MUSL_GUEST_ASSETS"
MUSL_GUEST_ASSETS="$MUSL_GUEST_ASSETS" LINUX_GUEST_ARCH=amd64 \
  LINUX_ROOTFS_OUTPUT="$ROOTFS_IMAGE" bash scripts/build-firecracker-linux-rootfs.sh
```

两个目标分别设置架构。发布脚本同时传入 MUSL_GUEST_ASSETS、ROOTFS_IMAGE 和对应的 GUEST_AGENT_BIN；继续设置现有签名、版本和输出参数。脚本严格比较 rootfs 内 agent 与验证过的产物，拒绝旧 System agent；正式发布继续要求干净源码和既有启动门禁。libmimalloc.a 保留在项目构建资产中，目标离线包通过 ELF 静态携带代码，并附相应许可证、来源和 SBOM。

`scripts/test-musl-allocator-artifacts.py` 用真实产物执行来源/架构/安全级别/改动检测的负向检查。`scripts/test-offline-arm64-qemu.sh` 在无网卡 Cortex-A72 上运行实际安装器和 agent/allocator 测试。普通 mimalloc 与 System 仅为共享基准的显式对照，两个正式 guest 的 mimalloc 特性强制启用 secure。

性能证据见项目 results/2026-10-31-mimalloc/。混合分配和跨线程释放有收益，小块循环回退；尚不能宣布所有工作负载加速或关闭 API warm 性能门禁。
