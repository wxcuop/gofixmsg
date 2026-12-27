---
type: Index
title: GoFixMsg Knowledge Graph (OKF Bundle)
description: Root navigator and knowledge graph entry point for AI coding agents working on GoFixMsg, a Go FIX protocol engine and wire-format library.
resource: okf/index
tags: [gofixmsg, fix, index, navigation, okf]
timestamp: 2026-12-27T04:45:00Z
generated: antigravity-agent
verified: engineering-lead
status: active
---

# GoFixMsg Open Knowledge Format (OKF) Bundle

Welcome to the **GoFixMsg Knowledge Graph**. Start here to navigate the repository layout, wire-format codec, session engine, and verification workflows without scanning legacy docs or archived Python code.

- **Changelog / Evolution**: [Bundle Log](./log.md)
- **High-Level Architecture**: [ARCHITECTURE.md](../ARCHITECTURE.md)

---

## Core Knowledge Nodes

- **[Architecture Overview](./architecture-overview.md)**
  - Repository layout (`gofixmsg/` Go module, `docs/`, `docs/archive/`, `zz_archive/`), package map, and component boundaries.
- **[Wire Codec & QuickFIX Spec](./wire-codec-and-spec.md)**
  - `FixFragment`, `FixMessage`, `RepeatingGroup`, `fixmsg/codec`, QuickFIX XML `fixmsg/spec`, canonical header/trailer ordering, and `BodyLength`/`CheckSum` rules.
- **[Session, Engine & Persistence](./session-and-engine.md)**
  - `FixEngine`, `MultiSessionEngine`, `engine/session` framing (`readLoop`/`writeLoop`), `engine/handler` (`Processor` and admin handlers), `Application` callbacks, `state.StateMachine`, `SeqManager`, `HeartbeatMonitor`, `store.SQLiteStore`, and `scheduler.RuntimeScheduler`.
- **[Build, Test & Verification](./build-and-verification.md)**
  - Build, vet, race-test, `gofmt`, OKF CLI (`go -C gofixmsg run ./cmd/okf ...`), and known verification gaps.
