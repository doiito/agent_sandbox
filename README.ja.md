# Agent Sandbox

<div align="center">

**本番運用向け AI エージェント Firecracker / KVM microVM サンドボックス**

*1 タスクに 1 台の microVM —— ハードウェアレベルの分離、デフォルト完全無ネットワーク、warm 起動約 3 ms*

[![Go](https://img.shields.io/badge/Go-1.24-00ADD8.svg)](go.mod)
[![Rust](https://img.shields.io/badge/Rust-2024-orange.svg)](https://www.rust-lang.org/)
[![Firecracker](https://img.shields.io/badge/Firecracker-1.16.x-red.svg)](https://firecracker-microvm.github.io/)
[![KVM](https://img.shields.io/badge/KVM-hardware%20isolated-blueviolet.svg)](docs/FIRECRACKER-LINUX.zh-CN.md)
[![License](https://img.shields.io/badge/license-BSD--3--Clause-blue.svg)](LICENSE)
[![Release](https://img.shields.io/badge/release-v2026.11.17-success.svg)](https://github.com/doiito/agent_sandbox/releases/tag/v2026.11.17)

---
[**English**](README.md) · [**中文**](README.zh.md) · [**日本語**](README.ja.md) · [**本番ガイド**](docs/PRODUCTION.zh-CN.md) · [**検証記録**](docs/VALIDATION.zh-CN.md) · [**Releases**](https://github.com/doiito/agent_sandbox/releases)

</div>

---

> **リリース状態（v2026.11.17）**：現在の正式リリースは **v2026.11.17** です。x64 KVM と aarch64 非ネットワーク QEMU、両アーキテクチャの署名付きオフラインインストール、4 起動ルート各 1,000 件の本番サンプル、独立したプール補給検証に合格しました。ソースと 9 件のリリース添付は資格情報プライバシー検査と公開後の読み戻し検証に合格しています。warm ゲートは **p50 ≤ 5 ms / p95 ≤ 9 ms / p99 ≤ 15 ms**、cold ゲートは **400 / 600 / 1000 ms** です。署名済み成果物の有効期限は **2026-12-07 00:00 UTC** であり、再利用前に署名し直す必要があります。  
> 最新ソースは Linux セッションのネイティブ pause/resume を HTTP、gRPC、両 SDK、MCP に統合しています（デフォルト無効、永続スナップショットではありません）。完全な新リリースパッケージと性能ゲートは引き続き検証中です。元の 40 要件の分母は維持され、aarch64 KVM、K8s、カスタムドメイン TLS は合意により保留中です。詳細は[リリース範囲と残要件](docs/validation/2026-11-18-release-and-open-requirements.md)および[要件追跡マトリックス](docs/REQUIREMENTS.zh-CN.md)を参照してください。

## Agent Sandbox とは？

**Agent Sandbox** は、**Go 制御プレーン + Rust ゲスト実行器**で構成された AI エージェント向け microVM サンドボックスです。ワンショットジョブや永続セッションごとに独立した KVM microVM を起動するため、セキュリティ境界はコンテナでもプロセス epoch でもゲスト内 UID でもなく、ハードウェア仮想化そのものです。

本プロジェクトは責務の異なる 2 つのゲストパスを明確に分離しています。

- **`firecracker-linux`（本番メインパス）**：Firecracker + 最小 Linux。shell、`fork/exec`、ファイルシステム、バックグラウンドコマンド、マルチプロセスツールを必要とする汎用コーディングエージェント向け。
- **`firecracker-osv` / `qemu` + OSv（超低遅延パス）**：OSv unikernel + 単一プロセス事前コンパイル実行器。1 プロセスにリンクするツール型エージェント向けで、従来の Linux マルチプロセス意味論は提供しません。

> 「信頼できないエージェントは、プロセスではなく使い捨ての仮想マシンに閉じ込める。」

### コアアーキテクチャ

| レイヤー | 技術 | 役割 |
|---|---|---|
| **制御プレーン** | Go 1.24 · HTTP/1.1 + HTTP/2 · ネイティブ gRPC · mTLS 1.3 | 認証、RBAC、テナントクォータ、厳格スキーマ、ジョブ/セッション編成 |
| **特権ランチャー** | 静的 `osv-sandbox-launcher` · Unix `SO_PEERCRED` | 署名成果物検証、jailer、cgroup v2、lease、監査、孤立インスタンス照合 |
| **本番ゲスト** | Firecracker 1.16.x + 最小 Linux + Rust PID 1 | shell、`fork/exec`、ワークスペース、バックグラウンドコマンド、コードランタイム |
| **低遅延ゲスト** | Firecracker または QEMU + OSv unikernel | 単一プロセス事前コンパイルツール、ネイティブ virtio-vsock タスクプロトコル |
| **リソース境界** | KVM · Firecracker jailer · cgroup v2 · seccomp · rlimit | 一意の UID/GID、chroot、CPU/メモリ/swap/pids/I/O の強制上限 |
| **サプライチェーン** | Ed25519 manifest · CycloneDX SBOM · SHA-256 | 署名成果物、有効期限、オフライン導入、原子的切替とロールバック |
| **クライアント** | Python · Node.js / TypeScript · MCP stdio · gRPC | サードパーティ実行依存ゼロ、明示的テンプレート選択、冪等性境界 |
| **可観測性** | Prometheus · OTLP metrics/logs/traces · fsync 監査 | 有界キュー、損失集計、構造化監査、監査失敗時のフェイルクローズ |
| **ネットワーク** | デフォルト `network=none` · 認証付き egress · guest proxy | 正確な origin/IP/CIDR ルール、DNS 固定ダイヤル、ホップ単位リダイレクト制御 |
| **配布** | x86_64 / aarch64 独立オフラインパッケージ · プライバシーゲート | パッケージマネージャなしのオフライン導入・実行、公開内容の匿名化検証 |

## アーキテクチャ概要

```text
Agent / Orchestrator / SDK / MCP Client
        │ HTTPS 1.3 mTLS + tenant bearer · gRPC · MCP stdio
        ▼
osv-sandboxd（静的・非 root プロセス）
  ├─ 厳格 JSON / OpenAPI 契約 / SSE / ストリーミングコマンド / ファイル・コードコンテキスト
  ├─ テナント RBAC、レート、同時実行、VM 容量台帳
  ├─ Prometheus / OTLP / 構造化ログ
  └─ 私有 Unix RPC + SO_PEERCRED
        ▼
osv-sandbox-launcher（root、TCP リスナーなし）
  ├─ Ed25519 manifest / SBOM / パス信頼検証
  ├─ 永続 lease、起動時照合、root fsync 監査
  ├─ Firecracker jailer、一意 UID/GID、cgroup v2
  └─ ジョブ / セッションごとに 1 台の microVM
       ├─ firecracker-linux：最小 Linux + Rust PID 1 + vsock
       └─ firecracker-osv：OSv unikernel + 署名テンプレート + vsock
```

制御プレーンとランチャーは別の信頼ドメインです。公開プロトコル解析、bearer 平文、テナントポリシーは非 root API プロセスのみに存在し、TCP を待ち受けない root ランチャーだけが jailer、`/dev/kvm`、cgroup、成果物ディレクトリにアクセスできます。両者は `0600` の Unix ソケットと `SO_PEERCRED` で実 UID にバインドされます。

## 主な特徴

### 1. タスクごとに独立した microVM、デフォルトでフェイルクローズ

- ジョブとセッションはそれぞれ独立した microVM のライフサイクルとメモリ空間を持ち、終了時に破棄されます。
- デフォルトは **`network=none`**：仮想 NIC なし、ホストディレクトリ共有なし、metadata アドレス到達不可、ルートファイルシステム読み取り専用。
- 固定エントリポイント allowlist、厳格な argv JSON、引数長と出力予算を強制し、制御プレーンで shell 展開を行いません。
- Linux ゲストの PID 1 は UID/GID 10000 に降権し、`no_new_privs` と rlimit、プロセスグループの期限、stdin/stdout の上限を適用します。

### 2. 本番向け warm プール

共有 pristine warm VM プールは署名済み仕様に従って事前起動し、1 回だけ払い出して終了後に破棄します。物理/アクティブ会計、フォアグラウンド優先、有界補給、クロステンプレート容量回収、排他オーナー、クラッシュ照合に対応します。現在の候補 warm 指標（v2026.11.17 リリース口径）：

| ルート | p50 | p95 | p99 | ゲート |
|---|---:|---:|---:|---:|
| Linux warm | 3.057 ms | 6.377 ms | 12.531 ms | 5 / 9 / 15 ms |
| OSv warm | 2.396 ms | 3.419 ms | 3.928 ms | 5 / 9 / 15 ms |
| Linux cold | 270.853 ms | 340.421 ms | 372.063 ms | 400 / 600 / 1000 ms |
| OSv cold | 61.153 ms | 78.905 ms | 89.152 ms | 400 / 600 / 1000 ms |

### 3. 責務を分けた 2 つのゲストパス

- **汎用コーディングエージェント / shell / マルチプロセスツール**：`firecracker-linux` を使用し、標準 Linux 意味論、ワークスペースファイル、バックグラウンドコマンド、ディレクトリ監視、コードコンテキストを提供します。
- **超低遅延の単一プロセスツール**：`firecracker-osv` を使用し、独立した vsock タスクプロトコル、署名済み OSv テンプレート、読み取り専用入力を提供します。本番ゲートは個別範囲で追跡されます。
- `qemu` + OSv は互換性と差分診断用として残し、汎用エージェントの本番デフォルトにはしません。

### 4. 完全な制御プレーンとエージェント実行 API

- `/v1/jobs` とバックエンド/署名テンプレートを明示的にバインドする `/v2/jobs`、および `/v1/capabilities`、`/v2/templates`。
- `/v2/sessions`：同一 VM での継続実行、ワークスペースファイルの読み書き/一覧/メタデータ/削除、リネーム、再帰削除。
- バックグラウンドコマンド、SSE ストリーミング出力、有界な対話 stdin、ディレクトリイベント監視、増分観測。
- コードコンテキストと実行 API。オフラインで Python 3.12 / NumPy / pandas、Node.js 22 / TypeScript ランタイムを実行可能。
- ポートトンネル、ブラウザ preview 許可、セッション単位のネイティブ pause/resume（デフォルト無効、永続スナップショットではありません）。
- 制御されたリモート推論と正確な十進請求、ワークスペース成果物アーカイブ。
- OpenAPI 3.1 契約、ネイティブ gRPC（50 RPC）、静的 MCP stdio ゲートウェイ。

### 5. 本番サプライチェーンとオフライン配布

- Ed25519 署名付き artifact/release manifest、有効期限、SBOM、VMM/kernel/rootfs/Firecracker/jailer の hash と size をバインド。
- x86_64 と aarch64 の独立した署名付きオフラインパッケージ。対象ホストはネットワークやパッケージマネージャなしで検証、導入、切替、ロールバックできます。
- 静的 `osv-offline-release` インストーラ：署名・アーキテクチャ・有効期限検証、パストラバーサル拒否、原子的コミット、旧版へのロールバック。
- 公開配布ごとにプライバシーゲートを実行：ソース、文書、パッケージメタデータ、バイナリ、添付から運用者の識別情報、資格情報、ローカルパス、業務データを排除します。

### 6. 両 SDK、MCP、gRPC、可観測性

- **Python** と **Node.js / TypeScript** クライアントはサードパーティ実行依存ゼロで、両アーキテクチャの署名パッケージに同梱されます。
- **MCP stdio ゲートウェイ**は 2026-07-28 と 2025-11-25 に対応し、実行、ファイル、テンプレート、セッション、バックグラウンドコマンド、コード、ポート、preview、ネットワーク fetch、推論ツールを提供します。
- **ネイティブ gRPC** は制御プレーンと識別情報、クォータ、テンプレート能力、VM ライフサイクルを共有します。
- Prometheus 指標、OTLP/HTTP JSON metrics/logs/traces、有界キューと損失集計。root JSONL 監査はリクエストごとに fsync し、失敗時は黙って続行せず新規受付を停止します。
- オプションの認証付き HTTP egress サービス：ホップ単位の origin/DNS/CIDR 検証、固定ダイヤル IP、リダイレクト制御、独立監査。Linux guest proxy 使用時も VM は NIC を持ちません。

### 7. 障害復旧とリソース回収

- 永続 lease、起動時の孤立インスタンス照合、ランチャー排他オーナー、systemd cgroup、プロセスグループ強制終了。
- API 切断で VM をキャンセル、ランチャー再起動で旧インスタンスを回収、失敗したクリーンアップは予約を保持して新規受付を拒否します。
- 統一容量台帳がジョブ、セッション、warm プール、アクティブ/物理リソースを管理し、超過時は VMM 起動前に 429 を返します。
- すべての操作に有界タイムアウト、出力切り捨て、状態照会があり、応答喪失時に副作用操作を自動再送しません。

## 推奨パス

| ワークロード | バックエンド | 説明 |
|---|---|---|
| 汎用コーディングエージェント、shell、マルチプロセスツール | `firecracker-linux` | **本番デフォルト**；Firecracker + jailer + 最小 Linux + vsock |
| 単一プロセス事前コンパイルツール、超低遅延 | `firecracker-osv` | 独立署名 OSv テンプレートと vsock タスクプロトコル；個別の本番ゲートで追跡 |
| 互換性と差分診断 | `qemu` + OSv | 完全な QEMU デバイス面；汎用エージェントの本番デフォルトではない |

Firecracker と KVM は二者択一ではありません。Firecracker は `/dev/kvm` を使う最小 VMM であり、KVM がなければ本設計のハードウェア仮想化境界は得られません。

## クイックスタート

### ソース検証（KVM 不要）

```bash
python3 -m venv build/tools/python-validation
build/tools/python-validation/bin/python3 -m pip install --no-index --require-hashes \
  --find-links assets/build/python-validation -r deploy/requirements-validation.txt
source build/tools/python-validation/bin/activate

./scripts/verify.sh quick   # フォーマット、契約、SDK、Go/Rust テスト
./scripts/verify.sh ci      # 完全 CI：vet、race、clippy、musl ビルドと検査
```

固定された Python 依存はビルド/CI 専用で、対象ホストのオフライン実行依存にはなりません。完全な CI と E2E の階層は[テスト戦略](docs/TEST-STRATEGY.zh-CN.md)を参照してください。

### 制御プレーンのビルドと実行

```bash
# 制御プレーンとランチャーをビルド
go build -trimpath -o build/osv-sandboxd ./cmd/osv-sandboxd
go build -trimpath -o build/osv-sandbox-launcher ./cmd/osv-sandbox-launcher

# 汎用 Linux ゲストをビルド（Rust musl target、Docker、プロジェクト内資産が必要）
./scripts/build-firecracker-linux-rootfs.sh
./scripts/fetch-firecracker-ci-kernel.sh

# 開発設定を検証して起動（本番は本番設定と 2 つの systemd プロセスを使用）
cp examples/config.firecracker.json config.json   # 実際の成果物パスと SHA-256 ダイジェストに置き換え
go run ./cmd/osv-sandboxd -config config.json -doctor
go run ./cmd/osv-sandboxd -config config.json
```

ジョブを投入し、能力を照会します。

```bash
export OSV_SANDBOX_TOKEN='replace-with-a-long-random-token'

curl -sS http://127.0.0.1:8080/v1/capabilities \
  -H "Authorization: Bearer $OSV_SANDBOX_TOKEN"

curl -sS http://127.0.0.1:8080/v1/jobs \
  -H "Authorization: Bearer $OSV_SANDBOX_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"entrypoint":"/agent","args":["echo","hello"],"memory_mib":128,"vcpus":1,"timeout_ms":30000}'
```

本番導入は[本番ガイド](docs/PRODUCTION.zh-CN.md)に従い、署名成果物、mTLS、テナントポリシー、2 つの systemd unit を使用してください。API プロセスは静的・非 root ユーザーで動作し、TCP を待ち受けないランチャーだけが jailer と KVM に必要な権限を持ちます。

### オフラインリリース

x64 と aarch64 のパッケージ、静的 `osv-offline-release` インストーラ、公開鍵、チェックサム、検証サマリは **[Releases](https://github.com/doiito/agent_sandbox/releases)** で公開されています。ダウンロード後に `SHA256SUMS` で検証してから導入します。

```bash
chmod +x osv-offline-release-2026.11.17-linux-<arch>   # amd64 または arm64
./osv-offline-release-2026.11.17-linux-<arch> install \
  -archive osv-sandbox-2026.11.17-linux-<arch>.tar \
  -public-key release.public.pem \
  -root ./releases
```

ビルド、切替、ロールバック、ホスト検査は[オフラインリリース文書](docs/OFFLINE-RELEASE.zh-CN.md)を参照してください。

### ベンチマーク

```bash
go build -trimpath -o build/osv-bench ./cmd/osv-bench
./build/osv-bench -backend both -iterations 100 -warmup 10 -concurrency 1 \
  -operation probe -output results.json
```

生のベンチマーク、ホスト環境項目、検証ログにはマシンフィンガープリントが含まれる場合があるため、管理されたパイプライン成果物としてのみ保持し、Git にはコミットしません。

## セキュリティ境界と現在の非目標

- **強制済み**：タスクごとの KVM microVM、Firecracker jailer、一意 UID/GID、デフォルト NIC なし、読み取り専用 rootfs/入力ディスク、タスクごとの scratch、全 cgroup v2 + rlimit、mTLS/RBAC/クォータ、署名、監査。
- **OSv の境界**：OSv は従来のマルチプロセス意味論を提供せず、`fork()`/`vfork()` はスタブで、ゲスト内に複数ユーザーの権限境界はありません。単一プロセス事前コンパイル実行器向けであり、shell、パッケージマネージャ、任意の子プロセスに依存する汎用エージェントには適しません。
- **非目標 / 保留**：侵害されたホスト管理者、ハイパーバイザ、CPU ファームウェアへの防御。永続スナップショット、K8s スケジューリング、aarch64 KVM 検証、カスタムドメイン TLS 検証は現行合意により保留中です。インターネット公開の高価値環境では、固定ハードウェアでの長時間ソーク、CVE/鍵ローテーション SLA、脱出対応演習が引き続き必要です。

## ドキュメント

| ドキュメント | 内容 |
|---|---|
| [本番導入と運用](docs/PRODUCTION.zh-CN.md) | 2 プロセス構成、ホスト基準、署名、mTLS、容量、監視、公開ゲート |
| [Firecracker + 最小 Linux](docs/FIRECRACKER-LINUX.zh-CN.md) | 本番パスのアーキテクチャ、ライフサイクル、プロトコル、リスク、実測 |
| [OSv 設計](docs/DESIGN.zh-CN.md) | OSv 単一プロセスパス、ネットワーク/ファイルモデル、プロトコル |
| [機能と性能実測](docs/METRICS.zh-CN.md) | 分離、性能、攻撃面、リソースの実測まとめ |
| [検証と本番受入](docs/VALIDATION.zh-CN.md) | 階層検証、リリース範囲、既知の制限、残要件 |
| [テストと CI 戦略](docs/TEST-STRATEGY.zh-CN.md) | クイック検査、CI、KVM E2E、リリース回帰ルール |
| [オフラインリリース](docs/OFFLINE-RELEASE.zh-CN.md) | 両アーキテクチャのビルド、検証、導入、切替、ロールバック |
| [HTTP API 契約](docs/API-CONTRACTS.zh-CN.md) | OpenAPI 3.1、エラーモデル、SSE、ポート、pause/resume 意味論 |
| [ネイティブ gRPC](docs/GRPC.zh-CN.md) | 50 RPC、ストリーミングコマンド、ポートトンネル、状態モデル |
| [MCP stdio](docs/MCP.zh-CN.md) | プロトコル版、ツール一覧、確認と再送境界 |
| [認証付き egress と guest proxy](docs/EGRESS.zh-CN.md) | 制御 fetch、DNS 固定ダイヤル、guest proxy、リモート推論、請求 |
| [ブラウザ preview](docs/PREVIEW.zh-CN.md) | オフライン preview 設定、許可、制限 |
| [OCI テンプレート](docs/OCI-TEMPLATES.zh-CN.md) | 署名テンプレートの OCI 配布、オフライン導入、検証 |
| [OTLP テレメトリ](docs/OTLP.zh-CN.md) | metrics/logs/traces 設定、損失集計、終了意味論 |
| [セキュリティエビデンス](docs/SECURITY-EVIDENCE.zh-CN.md) | SBOM、脆弱性照会、オフライン再生、出所証明 |
| [アーキテクチャ決定記録](docs/adr/README.md) | 全設計判断、トレードオフ、受入制約 |
| [要件追跡マトリックス](docs/REQUIREMENTS.zh-CN.md) | 現行要件、状態、エビデンス、未完了項目 |

## ライセンス

[BSD 3-Clause](LICENSE)
