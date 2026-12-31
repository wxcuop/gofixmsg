---
type: Concept
title: Architecture Overview & Package Map
description: Repository layout, Go module boundary, and package responsibilities in GoFixMsg.
resource: architecture/overview
tags: [architecture, packages, layout, gofixmsg]
timestamp: 2026-12-31T04:55:57Z
generated: antigravity-agent
verified: engineering-lead
status: active
---

# Architecture Overview & Package Map

## Repository Layout

- Root Go module (`github.com/wxcuop/gofixmsg`, `go.mod` at repository root, Go 1.24+).
- `docs/` — Root documentation (`coding-style.md`, `migration.md`, `API_PARITY.md`), OKF v0.2 knowledge graph (`docs/okf/`), and historical rewrite archive (`docs/archive/`).
- `tools/` — Python OKF CLI (`tools/okf/`) and claim/lease coordination (`tools/verify/`).

## Go Package Map (`gofixmsg/`)

| Package | Responsibility |
| :--- | :--- |
| `fixmsg` | `FixFragment`, `FixMessage`, `RepeatingGroup`, canonical `HeaderTags`/`TrailerTags`, `BodyLength`/`CheckSum` |
| `fixmsg/codec` | SOH-delimited wire parser & serializer (`Codec`), repeating group parsing |
| `fixmsg/spec` | QuickFIX XML data dictionary loader (`FixSpec`, `MessageSpec`, `GroupSpec`) |
| `engine` | `FixEngine`, `MultiSessionEngine`, `SeqManager`, `HeartbeatMonitor`, `ValidateMessage`, `Application` |
| `engine/session` | `Session` TCP framing (`findBodyLengthFrameEnd`), `readLoop`, `writeLoop`, `Send` |
| `engine/handler` | `Processor`, `RegisterDefaultHandlers` (`A`, `5`, `2`, `4`, `1`, `0`), `EngineI`/`SeqMgrI` |
| `network` | `Initiator`, `Acceptor`, `Conn` (8192-byte buffered `net.Conn` wrapper), `LoadTLSConfig` (TLS 1.2+, 1-way CA or mTLS) |
| `state` | `StateMachine` (`Disconnected` → `Connecting` → `AwaitingLogon` → `Active` → `LogoutInProgress` / `Reconnecting`) |
| `store` | `Store` interface and `SQLiteStore` (`modernc.org/sqlite`) |
| `heartbeat` | Periodic `Heartbeat` ticker |
| `scheduler` | `RuntimeScheduler` (0-dependency leaf package; minute-level `[Scheduler]` actions via `ConfigReader`) |
| `config` | Thread-safe INI `Manager` (`gopkg.in/ini.v1`) with `ENC:` decryption |
| `crypt` | PBKDF2 + AES-256-GCM string encryption (`EncryptString`/`DecryptString`) |
| `idgen` | `ClOrdIDGenerator` (`NumericGenerator`, `YMDGenerator`) |
| `cmd/stylecheck` | Pure Go AST/text style checker |
| `cmd/create`, `cmd/parse` | CLI utilities (sharing `cmd/internal/fixtags`) |

## Python Tooling (`tools/`)

- `tools/okf/okf.py` — Portable OKF v0.2 knowledge graph CLI (`lint`, `index`, `search`, `status`, `update`, `setup`)
- `tools/verify/check_claims.py` — In-flight sprint claim validator & `IN-FLIGHT.md` generator
- `tools/verify/landing_lease.py` — FIFO landing queue & fenced fast-forward lease

## Related Concepts

- [Root Index](./index.md)
- [Wire Codec & QuickFIX Spec](./wire-codec-and-spec.md)
- [Session, Engine & Persistence](./session-and-engine.md)
- [Build, Test & Verification](./build-and-verification.md)
