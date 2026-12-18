# Agent Sandbox

<div align="center">

**Production-grade Firecracker / KVM microVM sandbox for AI agents**

*One task, one microVM — hardware isolation, zero-network by default, ~3 ms warm starts*

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8.svg)](go.mod)
[![Rust](https://img.shields.io/badge/Rust-2024-orange.svg)](https://www.rust-lang.org/)
[![Firecracker](https://img.shields.io/badge/Firecracker-1.16.x-red.svg)](https://firecracker-microvm.github.io/)
[![KVM](https://img.shields.io/badge/KVM-hardware%20isolated-blueviolet.svg)](docs/FIRECRACKER-LINUX.zh-CN.md)
[![License](https://img.shields.io/badge/license-BSD--3--Clause-blue.svg)](LICENSE)
[![Release](https://img.shields.io/badge/release-v2026.11.17-success.svg)](https://github.com/doiito/agent_sandbox/releases/tag/v2026.11.17)

---
[**English**](README.md) · [**中文**](README.zh.md) · [**日本語**](README.ja.md) · [**Production Guide**](docs/PRODUCTION.zh-CN.md) · [**Validation**](docs/VALIDATION.zh-CN.md) · [**Releases**](https://github.com/doiito/agent_sandbox/releases)

</div>

---

> **Release status (v2026.11.17)**: The current signed release is **v2026.11.17**, validated with x64 KVM and aarch64 no-network QEMU, dual-architecture signed offline installation, 1,000 formal samples per route across four startup routes, and independent pool-refill checks. Source and nine release attachments passed credential privacy checks and public read-back verification. The warm gate is **p50 ≤ 5 ms / p95 ≤ 9 ms / p99 ≤ 15 ms**; the cold gate is **400 / 600 / 1000 ms**. Signed artifacts are valid until **2026-12-07 00:00 UTC** and must be re-signed before reuse.  
> Latest source adds native Linux session pause/resume across HTTP, gRPC, both SDKs, and MCP (disabled by default; not a persistent snapshot); the full new release package and performance gate remain in qualification. The original 40-requirement denominator is preserved; aarch64 KVM, K8s, and custom-domain TLS remain deferred by agreement. See [release scope and open requirements](docs/validation/2026-11-18-release-and-open-requirements.md) and the [requirements matrix](docs/REQUIREMENTS.zh-CN.md).

## What Is Agent Sandbox?

**Agent Sandbox** is an AI-agent microVM sandbox built from a **Go control plane + Rust guest executor**. Every one-shot job or persistent session runs in its own KVM microVM, so the security boundary is hardware virtualization — not a container, a process epoch, or an in-guest UID.

The project keeps two clearly separated guest paths:

- **`firecracker-linux` (production primary path)**: Firecracker + minimal Linux for general coding agents that need a shell, `fork/exec`, filesystems, background commands, and multi-process tools.
- **`firecracker-osv` / `qemu` + OSv (ultra-low-latency path)**: OSv unikernel + a single-process precompiled executor for tool agents linked into one process; it does not provide traditional Linux multi-process semantics.

> "Put an untrusted agent in a disposable virtual machine — not in a process."

### Core Architecture

| Layer | Technology | Role |
|---|---|---|
| **Control plane** | Go 1.24 · HTTP/1.1 + HTTP/2 · native gRPC · mTLS 1.3 | Auth, RBAC, tenant quotas, strict schemas, job/session orchestration |
| **Privileged launcher** | Static `osv-sandbox-launcher` · Unix `SO_PEERCRED` | Signed-artifact verification, jailer, cgroup v2, leases, audit, orphan reconciliation |
| **Production guest** | Firecracker 1.16.x + minimal Linux + Rust PID 1 | Shell, `fork/exec`, workspace, background commands, code runtimes |
| **Low-latency guest** | Firecracker or QEMU + OSv unikernel | Single-process precompiled tools, native virtio-vsock task protocol |
| **Resource boundary** | KVM · Firecracker jailer · cgroup v2 · seccomp · rlimit | Unique UID/GID, chroot, hard CPU/memory/swap/pids/I/O limits |
| **Supply chain** | Ed25519 manifests · CycloneDX SBOM · SHA-256 | Signed artifacts, expiry, offline install, atomic switch and rollback |
| **Clients** | Python · Node.js / TypeScript · MCP stdio · gRPC | Zero third-party runtime dependencies, explicit template selection, idempotency boundaries |
| **Observability** | Prometheus · OTLP metrics/logs/traces · fsync audit | Bounded queues, drop accounting, structured audit, fail-closed on audit failure |
| **Network** | `network=none` by default · authenticated egress · guest proxy | Exact origin/IP/CIDR rules, pinned DNS dialing, per-hop redirect control |
| **Delivery** | Independent x86_64 / aarch64 offline packages · privacy gate | Air-gapped install/run without package managers; sanitized public content |

## Architecture at a Glance

```text
Agent / Orchestrator / SDK / MCP Client
        │ HTTPS 1.3 mTLS + tenant bearer · gRPC · MCP stdio
        ▼
osv-sandboxd (static non-root process)
  ├─ strict JSON / OpenAPI contract / SSE / streaming commands / file & code contexts
  ├─ tenant RBAC, rate, concurrency, and VM-capacity accounting
  ├─ Prometheus / OTLP / structured logs
  └─ private Unix RPC + SO_PEERCRED
        ▼
osv-sandbox-launcher (root, no TCP listener)
  ├─ Ed25519 manifest / SBOM / path-trust verification
  ├─ durable leases, startup reconciliation, root fsync audit
  ├─ Firecracker jailer, unique UID/GID, cgroup v2
  └─ one microVM per job / session
       ├─ firecracker-linux: minimal Linux + Rust PID 1 + vsock
       └─ firecracker-osv: OSv unikernel + signed template + vsock
```

The control plane and launcher are separate trust domains: public protocol parsing, bearer secrets, and tenant policy live only in the non-root API process; only the root launcher — which never listens on TCP — can access the jailer, `/dev/kvm`, cgroups, and artifact directories. They communicate over a `0600` Unix socket bound to the real UID with `SO_PEERCRED`.

## Key Highlights

### 1. One microVM per task, fail-closed by default

- Every job and session has an independent microVM lifecycle and memory space; it is destroyed when the job or session ends.
- **`network=none`** by default: no virtual NIC, no host directory share, unreachable metadata address, read-only root filesystem.
- Fixed entrypoint allowlist, strict argv JSON, argument length and output budgets; no shell interpolation in the control plane.
- Linux guest PID 1 drops to UID/GID 10000, applies `no_new_privs` and rlimits, and enforces process-group deadlines plus bounded stdin/stdout.

### 2. Production-grade warm pool

A shared pristine warm VM pool pre-boots VMs by signed specification, hands each out once, and destroys it after use. It supports physical/active accounting, foreground priority, bounded refill, cross-template capacity reclamation, exclusive owners, and crash reconciliation. Current candidate warm metrics (same release basis as v2026.11.17):

| Route | p50 | p95 | p99 | Gate |
|---|---:|---:|---:|---:|
| Linux warm | 3.057 ms | 6.377 ms | 12.531 ms | 5 / 9 / 15 ms |
| OSv warm | 2.396 ms | 3.419 ms | 3.928 ms | 5 / 9 / 15 ms |
| Linux cold | 270.853 ms | 340.421 ms | 372.063 ms | 400 / 600 / 1000 ms |
| OSv cold | 61.153 ms | 78.905 ms | 89.152 ms | 400 / 600 / 1000 ms |

### 3. Two guest paths with distinct jobs

- **General coding agents / shell / multi-process tools**: use `firecracker-linux` with standard Linux semantics, workspace files, background commands, directory watch, and code contexts.
- **Ultra-low-latency single-process tools**: use `firecracker-osv` with the independent vsock task protocol, signed OSv templates, and read-only inputs; its production gate is tracked separately.
- `qemu` + OSv remains a compatibility and differential-diagnosis path, not the production default for general agents.

### 4. Complete control plane and agent execution APIs

- `/v1/jobs` and `/v2/jobs` (explicit backend/signed-template binding), plus `/v1/capabilities` and `/v2/templates`.
- `/v2/sessions`: repeated execution in one VM; workspace file read/write/list/metadata/delete, rename, and recursive remove.
- Background commands, SSE streaming output, bounded interactive stdin, directory event watch, and incremental observation.
- Code context and execution APIs with offline Python 3.12 / NumPy / pandas and Node.js 22 / TypeScript runtimes.
- Port tunnels, browser preview grants, and native session pause/resume (disabled by default; not a persistent snapshot).
- Controlled remote inference with exact decimal billing, and workspace artifact archives.
- OpenAPI 3.1 contracts, native gRPC (50 RPCs), and a static MCP stdio gateway.

### 5. Production supply chain and offline delivery

- Ed25519-signed artifact/release manifests, expiry, SBOM, and hash/size binding for VMM, kernel, rootfs, Firecracker, and jailer.
- Independent signed offline packages for x86_64 and aarch64; target hosts can verify, install, switch, and roll back without network or package managers.
- Static `osv-offline-release` installer: signature/architecture/expiry checks, path-traversal rejection, atomic commit, and rollback to a retained old version.
- A privacy gate on every public delivery: source, docs, package metadata, binaries, and attachments exclude operator identities, credentials, local paths, and business data.

### 6. Dual SDKs, MCP, gRPC, and observability

- **Python** and **Node.js / TypeScript** clients have zero third-party runtime dependencies and ship inside both signed-architecture packages.
- **MCP stdio gateway** supports 2026-07-28 and 2025-11-25, exposing execution, files, templates, sessions, background commands, code, ports, preview, network fetch, and inference tools.
- **Native gRPC** shares identity, quotas, template capabilities, and VM lifecycle with the control plane.
- Prometheus metrics, OTLP/HTTP JSON metrics/logs/traces, bounded queues, and drop accounting; root JSONL audit fsyncs per request and stops new admissions on failure instead of silently continuing.
- Optional authenticated HTTP egress service: per-hop origin/DNS/CIDR validation, pinned dial IPs, redirect control, independent audit; the Linux guest proxy still keeps the VM NIC-less.

### 7. Fault recovery and resource cleanup

- Durable leases, startup orphan reconciliation, exclusive launcher ownership, systemd cgroups, and forced process-group termination.
- API disconnect cancels the VM; launcher restart reclaims old instances; failed cleanup retains reservations and refuses new admissions.
- A unified capacity ledger covers jobs, sessions, the warm pool, and active/physical resources; over-limit requests return 429 before a VMM starts.
- Every action has bounded timeouts, output truncation, and status queries; lost responses never authorize automatic replay of side-effecting operations.

## Recommended Paths

| Workload | Backend | Notes |
|---|---|---|
| General coding agents, shell, multi-process tools | `firecracker-linux` | **Production default**; Firecracker + jailer + minimal Linux + vsock |
| Single-process precompiled tools, ultra-low latency | `firecracker-osv` | Independent signed OSv templates and vsock task protocol; tracked under separate production gates |
| Compatibility and differential diagnosis | `qemu` + OSv | Full QEMU device surface; not the production default for general agents |

Firecracker and KVM are not alternatives: Firecracker is a minimal VMM using `/dev/kvm`; without KVM the hardware-virtualization boundary designed here is unavailable.

## Quick Start

### Verify the source (no KVM required)

```bash
python3 -m venv build/tools/python-validation
build/tools/python-validation/bin/python3 -m pip install --no-index --require-hashes \
  --find-links assets/build/python-validation -r deploy/requirements-validation.txt
source build/tools/python-validation/bin/activate

./scripts/verify.sh quick   # formatting, contracts, SDKs, Go/Rust tests
./scripts/verify.sh ci      # full CI: vet, race, clippy, musl builds and checks
```

The pinned Python dependencies are build/CI tools only and add no offline runtime dependency to target hosts. See the [test strategy](docs/TEST-STRATEGY.zh-CN.md) for the full CI and E2E tiers.

### Build and run the control plane

```bash
# Build the control plane and launcher
go build -trimpath -o build/osv-sandboxd ./cmd/osv-sandboxd
go build -trimpath -o build/osv-sandbox-launcher ./cmd/osv-sandbox-launcher

# Build the general Linux guest (needs Rust musl target, Docker, and project assets)
./scripts/build-firecracker-linux-rootfs.sh
./scripts/fetch-firecracker-ci-kernel.sh

# Validate the development config and start (production requires production config + two systemd processes)
cp examples/config.firecracker.json config.json   # replace placeholder artifact paths and SHA-256 digests
go run ./cmd/osv-sandboxd -config config.json -doctor
go run ./cmd/osv-sandboxd -config config.json
```

Submit a job and query capabilities:

```bash
export OSV_SANDBOX_TOKEN='replace-with-a-long-random-token'

curl -sS http://127.0.0.1:8080/v1/capabilities \
  -H "Authorization: Bearer $OSV_SANDBOX_TOKEN"

curl -sS http://127.0.0.1:8080/v1/jobs \
  -H "Authorization: Bearer $OSV_SANDBOX_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"entrypoint":"/agent","args":["echo","hello"],"memory_mib":128,"vcpus":1,"timeout_ms":30000}'
```

Production deployments must follow the [production guide](docs/PRODUCTION.zh-CN.md) with signed artifacts, mTLS, tenant policy, and two systemd units. The API process runs as a static non-root user; only the launcher — which never listens on TCP — holds the privileges required for the jailer and KVM.

### Offline releases

x64 and aarch64 packages, the static `osv-offline-release` installer, public keys, checksums, and qualification summaries are published under **[Releases](https://github.com/doiito/agent_sandbox/releases)**. Download, verify against `SHA256SUMS`, then install:

```bash
chmod +x osv-offline-release-2026.11.17-linux-<arch>   # amd64 or arm64
./osv-offline-release-2026.11.17-linux-<arch> install \
  -archive osv-sandbox-2026.11.17-linux-<arch>.tar \
  -public-key release.public.pem \
  -root ./releases
```

See the [offline release guide](docs/OFFLINE-RELEASE.zh-CN.md) for building, switching, rollback, and host checks.

### Benchmarks

```bash
go build -trimpath -o build/osv-bench ./cmd/osv-bench
./build/osv-bench -backend both -iterations 100 -warmup 10 -concurrency 1 \
  -operation probe -output results.json
```

Raw benchmarks, host environment fields, and validation logs may contain machine fingerprints; they are kept only as controlled pipeline artifacts and are not committed to Git.

## Security Boundary and Current Non-Goals

- **Enforced**: per-task KVM microVM, Firecracker jailer, unique UID/GID, no NIC by default, read-only rootfs/input disks, per-task scratch, full cgroup v2 + rlimits, mTLS/RBAC/quotas, signing, and audit.
- **OSv boundary**: OSv does not provide traditional multi-process semantics; `fork()`/`vfork()` are stubs and there is no multi-user privilege boundary inside the guest. It suits single-process precompiled executors, not general agents that depend on a shell, package managers, and arbitrary child processes.
- **Non-goals / deferred**: defending against a compromised host administrator, hypervisor, or CPU firmware; persistent snapshots, K8s scheduling, aarch64 KVM validation, and custom-domain TLS validation are deferred by current agreement. High-value internet-facing deployments still need fixed-hardware soak tests, CVE/key-rotation SLAs, and escape-response drills.

## Documentation

| Document | Contents |
|---|---|
| [Production deployment and operations](docs/PRODUCTION.zh-CN.md) | Two-process deployment, host baseline, signing, mTLS, capacity, monitoring, and go-live gates |
| [Firecracker + minimal Linux](docs/FIRECRACKER-LINUX.zh-CN.md) | Production path architecture, lifecycle, protocol, risks, and measurements |
| [OSv design](docs/DESIGN.zh-CN.md) | OSv single-process path, network/filesystem model, and protocol |
| [Features and performance](docs/METRICS.zh-CN.md) | Isolation, performance, attack-surface, and resource measurements |
| [Validation and production acceptance](docs/VALIDATION.zh-CN.md) | Layered validation, release scope, known limits, and open requirements |
| [Test and CI strategy](docs/TEST-STRATEGY.zh-CN.md) | Quick checks, CI, KVM E2E, and release regression rules |
| [Offline releases](docs/OFFLINE-RELEASE.zh-CN.md) | Dual-architecture build, verification, install, switch, and rollback |
| [HTTP API contracts](docs/API-CONTRACTS.zh-CN.md) | OpenAPI 3.1, error model, SSE, ports, and pause/resume semantics |
| [Native gRPC](docs/GRPC.zh-CN.md) | 50 RPCs, streaming commands, port tunnels, and state model |
| [MCP stdio](docs/MCP.zh-CN.md) | Protocol versions, tool matrix, acknowledgement, and replay boundaries |
| [Authenticated egress and guest proxy](docs/EGRESS.zh-CN.md) | Controlled fetch, pinned DNS dialing, guest proxy, remote inference, and billing |
| [Browser preview](docs/PREVIEW.zh-CN.md) | Offline preview configuration, grants, and limits |
| [OCI templates](docs/OCI-TEMPLATES.zh-CN.md) | Signed template OCI distribution, offline import, and verification |
| [OTLP telemetry](docs/OTLP.zh-CN.md) | Metrics/logs/traces configuration, drop accounting, and shutdown semantics |
| [Security evidence](docs/SECURITY-EVIDENCE.zh-CN.md) | SBOM, vulnerability queries, offline replay, and provenance |
| [Architecture Decision Records](docs/adr/README.md) | All design decisions, trade-offs, and acceptance constraints |
| [Requirements traceability matrix](docs/REQUIREMENTS.zh-CN.md) | Current requirements, status, evidence, and open items |

## License

[BSD 3-Clause](LICENSE)
