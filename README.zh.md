# Agent Sandbox

<div align="center">

**面向生产环境的 AI Agent Firecracker / KVM microVM 安全沙箱**

*一个任务，一台 microVM —— 硬件级隔离，默认零网络，warm 启动约 3 ms*

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8.svg)](go.mod)
[![Rust](https://img.shields.io/badge/Rust-2024-orange.svg)](https://www.rust-lang.org/)
[![Firecracker](https://img.shields.io/badge/Firecracker-1.16.x-red.svg)](https://firecracker-microvm.github.io/)
[![KVM](https://img.shields.io/badge/KVM-hardware%20isolated-blueviolet.svg)](docs/FIRECRACKER-LINUX.zh-CN.md)
[![License](https://img.shields.io/badge/license-BSD--3--Clause-blue.svg)](LICENSE)
[![Release](https://img.shields.io/badge/release-v2026.11.17-success.svg)](https://github.com/doiito/agent_sandbox/releases/tag/v2026.11.17)

---
[**English**](README.md) · [**中文**](README.zh.md) · [**日本語**](README.ja.md) · [**生产手册**](docs/PRODUCTION.zh-CN.md) · [**验收记录**](docs/VALIDATION.zh-CN.md) · [**Releases**](https://github.com/doiito/agent_sandbox/releases)

</div>

---

> **发布状态（v2026.11.17）**：当前正式发布为 **v2026.11.17**，已通过 x64 KVM 与 aarch64 无网络 QEMU、双架构签名离线安装、四条启动路线各 1000 个正式样本与独立补池验证；源码和九个发布附件通过实际凭据隐私检查与公开回读。warm 门槛为 **p50 ≤ 5 ms / p95 ≤ 9 ms / p99 ≤ 15 ms**，cold 门槛为 **400 / 600 / 1000 ms**。签名制品有效期至 **2026-12-07 00:00 UTC**，再次使用前需更新签名制品。  
> 最新源码已接入 Linux 会话暂停/恢复（HTTP、gRPC、双 SDK 与 MCP，默认关闭，不等同于持久快照）；完整新发布包与性能门禁仍在验收。原 40 项需求分母保留；aarch64 KVM、K8s 与自定义域名 TLS 按约定暂缓。详见[发布范围与剩余要求](docs/validation/2026-11-18-release-and-open-requirements.md)和[需求跟踪矩阵](docs/REQUIREMENTS.zh-CN.md)。

## 什么是 Agent Sandbox？

**Agent Sandbox** 是一个由 **Go 控制面 + Rust 客体执行器** 组成的 AI Agent microVM 沙箱。它把每个一次性任务或持久会话放进独立 KVM microVM，以硬件虚拟化作为安全边界，而不是依赖容器、进程级 epoch 或客体 UID。

项目保留两条职责明确的客体路径：

- **`firecracker-linux`（生产主路径）**：Firecracker + 最小 Linux，面向需要 shell、`fork/exec`、文件系统、后台命令和多进程工具的通用 coding agent。
- **`firecracker-osv` / `qemu` + OSv（极低延迟路径）**：OSv unikernel + 单进程预编译执行器，面向链接进同一进程的工具型 Agent；不提供传统 Linux 多进程模型。

> "把不可信 Agent 关进一台用完即焚的虚拟机，而不是关进一个进程。"

### 核心技术栈

| 层级 | 技术 | 职责 |
|------|------|------|
| **控制面** | Go 1.24 · HTTP/1.1 + HTTP/2 · 原生 gRPC · mTLS 1.3 | 认证、RBAC、租户配额、严格 schema、任务/会话编排 |
| **特权启动器** | 静态 `osv-sandbox-launcher` · Unix `SO_PEERCRED` | 签名制品校验、jailer、cgroup v2、lease、审计、孤儿对账 |
| **生产客体** | Firecracker 1.16.x + 最小 Linux + Rust PID 1 | shell / `fork/exec` / workspace / 后台命令 / 代码运行时 |
| **低延迟客体** | Firecracker 或 QEMU + OSv unikernel | 单进程预编译工具、原生 virtio-vsock 任务协议 |
| **资源边界** | KVM · Firecracker jailer · cgroup v2 · seccomp · rlimit | 唯一 UID/GID、chroot、CPU/内存/swap/pids/I/O 硬限制 |
| **供应链** | Ed25519 manifest · CycloneDX SBOM · SHA-256 | 签名制品、有效期、离线安装、原子切换与回滚 |
| **客户端** | Python · Node.js / TypeScript · MCP stdio · gRPC | 零第三方运行依赖、显式模板选择、请求幂等边界 |
| **可观测性** | Prometheus · OTLP metrics/logs/traces · fsync audit | 有界队列、丢弃计数、结构化审计、失联故障闭锁 |
| **网络** | 默认 `network=none` · 认证 egress 服务 · guest proxy | 精确 origin/IP/CIDR、固定 DNS 拨号、逐跳重定向控制 |
| **交付** | x86_64 / aarch64 独立离线包 · 隐私门禁 | 断网安装运行、无需包管理器、公开内容脱敏校验 |

## 架构一览

```text
Agent / Orchestrator / SDK / MCP Client
        │ HTTPS 1.3 mTLS + tenant bearer · gRPC · MCP stdio
        ▼
osv-sandboxd（静态非 root 进程）
  ├─ 严格 JSON / OpenAPI 契约 / SSE / 流式命令 / 文件与代码上下文
  ├─ 租户 RBAC、速率、并发与 VM 容量账本
  ├─ Prometheus / OTLP / 结构化日志
  └─ 私有 Unix RPC + SO_PEERCRED
        ▼
osv-sandbox-launcher（root，不监听 TCP）
  ├─ Ed25519 manifest / SBOM / 路径信任校验
  ├─ 持久 lease、启动对账、root fsync 审计
  ├─ Firecracker jailer、唯一 UID/GID、cgroup v2
  └─ 每任务 / 每会话一台 microVM
       ├─ firecracker-linux：最小 Linux + Rust PID 1 + vsock
       └─ firecracker-osv：OSv unikernel + 签名模板 + vsock
```

控制面与启动器是两个信任域：公网协议解析、bearer 明文和租户策略只在非 root API 进程；只有不监听 TCP 的 root launcher 才能访问 jailer、`/dev/kvm`、cgroup 和制品目录。两者通过 `0600` Unix socket 与 `SO_PEERCRED` 绑定真实 UID。

## 核心亮点

### 1. 每任务独立 microVM，默认 fail-closed

- 每个任务与会话拥有独立 microVM 生命周期和内存空间；任务或会话结束即销毁。
- 默认 **`network=none`**：无虚拟网卡、无 host directory share；metadata 地址不可达，根文件系统只读。
- 固定入口 allowlist、严格 argv JSON、参数长度与输出预算；控制面不经 shell 拼接。
- Linux 客体内置 PID 1 降权到 UID/GID 10000、`no_new_privs`、rlimit、进程组超时与 stdin/stdout 边界。

### 2. 面向生产性能的 warm pool

共享 pristine warm VM pool 按签名规格预启动、一次领取后销毁，支持物理/active 分账、前台优先、有界补池、跨模板供给回收、独占 owner 与崩溃对账。当前候选 warm 指标（与 v2026.11.17 发布口径一致）：

| 路线 | p50 | p95 | p99 | 门槛 |
|---|---:|---:|---:|---:|
| Linux warm | 3.057 ms | 6.377 ms | 12.531 ms | 5 / 9 / 15 ms |
| OSv warm | 2.396 ms | 3.419 ms | 3.928 ms | 5 / 9 / 15 ms |
| Linux cold | 270.853 ms | 340.421 ms | 372.063 ms | 400 / 600 / 1000 ms |
| OSv cold | 61.153 ms | 78.905 ms | 89.152 ms | 400 / 600 / 1000 ms |

### 3. 两条客体路径，各司其职

- **通用 coding agent / shell / 多进程工具**：使用 `firecracker-linux`，支持标准 Linux 语义、workspace 文件、后台命令、目录监听与代码上下文。
- **极低延迟单进程工具**：使用 `firecracker-osv`，支持独立 vsock 任务协议、签名 OSv 模板与只读输入；生产门禁按独立范围跟踪。
- `qemu` + OSv 保留为兼容性和差异诊断路径，不作为通用 Agent 的生产默认。

### 4. 完整控制面与 Agent 执行接口

- `/v1/jobs` 与显式绑定后端/签名模板的 `/v2/jobs`，以及 `/v1/capabilities`、`/v2/templates`。
- `/v2/sessions`：同一 VM 连续执行、workspace 文件读写/列表/元数据/删除、重命名、递归删除。
- 后台命令、SSE 流式输出、有界交互 stdin、目录事件监听与增量观察。
- 代码上下文与执行接口：离线 Python 3.12 / NumPy / pandas、Node.js 22 / TypeScript 运行时。
- 端口隧道、浏览器 preview 授权、会话级原生 pause/resume（默认关闭、非持久快照）。
- 受控远程推理与精确十进制账单、workspace 产物归档。
- OpenAPI 3.1 契约、原生 gRPC（50 个 RPC）与静态 MCP stdio 网关。

### 5. 生产级供应链与离线交付

- Ed25519 签名 artifact/release manifest、有效期、SBOM、VMM/kernel/rootfs/Firecracker/jailer 的 hash 与 size。
- x86_64 与 aarch64 独立签名离线包；目标机断网、无包管理器即可验证、安装、切换与回滚。
- `osv-offline-release` 静态安装器：验签、架构检查、有效期、路径穿越、原子提交和旧版本回滚。
- 每次公开交付执行隐私门禁：源码、文档、包内元数据、二进制与附件排除运维身份、凭据、本机路径与业务数据。

### 6. 双 SDK、MCP、gRPC 与可观测性

- **Python 客户端**与 **Node.js / TypeScript 客户端**均为零第三方运行依赖，随双架构签名包分发。
- **MCP stdio 网关**支持 2026-07-28 与 2025-11-25，提供执行、文件、模板、会话、后台命令、代码、端口、preview、网络 fetch 与推理工具。
- **原生 gRPC** 与控制面共用身份、配额、模板能力和 VM 生命周期。
- Prometheus 指标、OTLP/HTTP JSON metrics/logs/traces、有界队列与丢弃计数；root JSONL 审计每请求 fsync，故障时停止新准入而不是静默续写。
- 可选认证 HTTP egress 服务：逐跳 origin/DNS/CIDR 校验、固定拨号 IP、重定向控制、独立审计；Linux guest 代理仍保持无 NIC。

### 7. 故障恢复与资源回收

- durable lease、启动时孤儿对账、launcher 独占 owner、systemd cgroup、进程组强制终止。
- API 断开即取消 VM；launcher 重启自动回收旧实例；失败清理保留资源并拒绝后续准入。
- 统一容量账本覆盖 job、session、warm pool 与 active/物理资源，超额在启动 VMM 前返回 429。
- 每个动作有明确的有界超时、输出截断和状态查询，响应丢失不授权自动重放有副作用操作。

## 推荐路径

| 工作负载 | 后端 | 说明 |
|---|---|---|
| 通用 coding agent、shell、多进程工具 | `firecracker-linux` | **生产默认**；Firecracker + jailer + 最小 Linux + vsock |
| 单进程预编译工具、极低延迟任务 | `firecracker-osv` | 独立签名 OSv 模板与 vsock 任务协议；按独立生产门禁推进 |
| 兼容性与差异诊断 | `qemu` + OSv | 完整 QEMU 设备面；不作为通用 Agent 生产默认 |

Firecracker 和 KVM 不是二选一：Firecracker 是使用 `/dev/kvm` 的精简 VMM；无 KVM 时无法获得本项目设计的硬件虚拟化安全边界。

## 快速开始

### 源码验证（无需 KVM）

```bash
python3 -m venv build/tools/python-validation
build/tools/python-validation/bin/python3 -m pip install --no-index --require-hashes \
  --find-links assets/build/python-validation -r deploy/requirements-validation.txt
source build/tools/python-validation/bin/activate

./scripts/verify.sh quick   # 快速检查：格式化、契约、SDK、Go/Rust 测试
./scripts/verify.sh ci      # 完整 CI：vet、race、clippy、musl 构建与检查
```

固定 Python 依赖仅用于构建/CI，不增加目标机离线运行依赖。完整 CI 和 E2E 分级见[测试策略](docs/TEST-STRATEGY.zh-CN.md)。

### 构建并运行控制面

```bash
# 编译控制面与启动器
go build -trimpath -o build/osv-sandboxd ./cmd/osv-sandboxd
go build -trimpath -o build/osv-sandbox-launcher ./cmd/osv-sandbox-launcher

# 构建通用 Linux 客体（需要 Rust musl target、Docker 与项目内依赖）
./scripts/build-firecracker-linux-rootfs.sh
./scripts/fetch-firecracker-ci-kernel.sh

# 校验开发配置并启动（生产必须使用生产配置与 systemd 双进程）
cp examples/config.firecracker.json config.json   # 按实际资产路径与 SHA-256 摘要修改
go run ./cmd/osv-sandboxd -config config.json -doctor
go run ./cmd/osv-sandboxd -config config.json
```

提交任务并查询能力：

```bash
export OSV_SANDBOX_TOKEN='replace-with-a-long-random-token'

curl -sS http://127.0.0.1:8080/v1/capabilities \
  -H "Authorization: Bearer $OSV_SANDBOX_TOKEN"

curl -sS http://127.0.0.1:8080/v1/jobs \
  -H "Authorization: Bearer $OSV_SANDBOX_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"entrypoint":"/agent","args":["echo","hello"],"memory_mib":128,"vcpus":1,"timeout_ms":30000}'
```

生产部署必须按[生产手册](docs/PRODUCTION.zh-CN.md)使用签名制品、mTLS、租户策略与两个 systemd unit；API 进程以静态非 root 用户运行，只有不监听 TCP 的 launcher 持有 jailer/KVM 所需权限。

### 离线发布

x64 与 aarch64 的安装包、静态 `osv-offline-release` 安装器、公钥、校验和与汇总验收结果发布在 **[Releases](https://github.com/doiito/agent_sandbox/releases)**。下载后先按 `SHA256SUMS` 核验，再执行：

```bash
chmod +x osv-offline-release-2026.11.17-linux-<arch>   # amd64 或 arm64
./osv-offline-release-2026.11.17-linux-<arch> install \
  -archive osv-sandbox-2026.11.17-linux-<arch>.tar \
  -public-key release.public.pem \
  -root ./releases
```

构建、切换、回滚与宿主检查见[离线发布文档](docs/OFFLINE-RELEASE.zh-CN.md)。

### 性能基准

```bash
go build -trimpath -o build/osv-bench ./cmd/osv-bench
./build/osv-bench -backend both -iterations 100 -warmup 10 -concurrency 1 \
  -operation probe -output results.json
```

原始 benchmark、宿主环境和验证日志可能包含机器指纹，仅作为受控流水线制品留存，不提交 Git。

## 安全边界与当前非目标

- **已强制**：每任务 KVM microVM、Firecracker jailer、唯一 UID/GID、默认无 NIC、只读 rootfs/输入盘、每任务 scratch、全量 cgroup v2 与 rlimit、mTLS/RBAC/配额、签名与审计。
- **OSv 边界**：OSv 不提供传统多进程模型，`fork()`/`vfork()` 为 stub，客体内部没有多用户权限边界；它适合单进程预编译执行器，不适合直接运行依赖 shell、包管理器与任意子进程的通用 Agent。
- **非目标/暂缓**：不防御已攻陷的宿主机管理员、hypervisor 或 CPU 固件；持久快照、K8s 调度、ARM64 KVM 验收和自定义域名 TLS 验收按当前约定暂缓。互联网高价值场景仍需完成固定硬件长稳压测、CVE/密钥轮换 SLA 和逃逸演练。

## 文档导航

| 文档 | 内容 |
|---|---|
| [生产部署与安全运维](docs/PRODUCTION.zh-CN.md) | 双进程部署、宿主基线、签名、mTLS、容量、监控与上线门槛 |
| [Firecracker + 最小 Linux](docs/FIRECRACKER-LINUX.zh-CN.md) | 生产主路径架构、生命周期、协议、风险与实测 |
| [OSv 设计](docs/DESIGN.zh-CN.md) | OSv 单进程路径、网络/文件模型与协议 |
| [特性与性能实测](docs/METRICS.zh-CN.md) | 隔离、性能、攻击面与资源实测汇总 |
| [验证方法与生产验收](docs/VALIDATION.zh-CN.md) | 分层验证、发布范围、已知限制与剩余需求 |
| [测试与 CI 策略](docs/TEST-STRATEGY.zh-CN.md) | 快速检查、CI、KVM E2E 与发布回归口径 |
| [离线发布](docs/OFFLINE-RELEASE.zh-CN.md) | 双架构构建、验签、安装、切换与回滚 |
| [HTTP 接口契约](docs/API-CONTRACTS.zh-CN.md) | OpenAPI 3.1、错误模型、SSE、端口与暂停/恢复语义 |
| [原生 gRPC](docs/GRPC.zh-CN.md) | 50 个 RPC、流式命令、端口隧道与状态模型 |
| [MCP stdio](docs/MCP.zh-CN.md) | 协议版本、工具矩阵、确认与重放边界 |
| [认证 egress 与 guest 代理](docs/EGRESS.zh-CN.md) | 受控 fetch、固定 DNS 拨号、guest proxy、远程推理与账单 |
| [浏览器预览](docs/PREVIEW.zh-CN.md) | 离线 preview 配置、授权与限制 |
| [OCI 模板](docs/OCI-TEMPLATES.zh-CN.md) | 签名模板 OCI 分发、离线导入与验证 |
| [OTLP 遥测](docs/OTLP.zh-CN.md) | 指标/日志/trace 配置、计损与退出语义 |
| [安全证据](docs/SECURITY-EVIDENCE.zh-CN.md) | SBOM、漏洞查询、离线重放与来源证明 |
| [架构决策 ADR](docs/adr/README.md) | 全部设计决策、权衡与验收约束 |
| [需求跟踪矩阵](docs/REQUIREMENTS.zh-CN.md) | 当前需求、状态、证据与未完成项 |

## 许可证

[BSD 3-Clause](LICENSE)
