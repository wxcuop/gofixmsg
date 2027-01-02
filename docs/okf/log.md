---
type: Log
title: GoFixMsg OKF Knowledge Bundle Log
description: Newest-first changelog tracking how and when the GoFixMsg OKF knowledge bundle evolves. Capped at ~30 KB; older entries rotate to docs/okf-archive/.
resource: okf/log
tags: [gofixmsg, changelog, log, okf]
timestamp: 2027-01-02T02:46:14Z
generated: antigravity-agent
verified: engineering-lead
status: active
---

# GoFixMsg OKF Bundle Log

This file tracks sequential updates to the [GoFixMsg OKF Knowledge Graph](./index.md).

## 2027-01-02 — Updated `session-and-engine.md`
- Sprint 35: documented store.MmapStore

## 2027-01-02 — Updated `architecture-overview.md`
- Sprint 35: added cross-platform binary MmapStore

## 2027-01-02 — Updated `wire-codec-and-spec.md`
- Sprint 34: added zero-alloc MessageView flyweight parser and WireEncoder

## 2027-01-02 — Updated `build-and-verification.md`
- Sprint 32: added full-stack performance benchmarks across codec, fix44, engine, and E2E TCP/mTLS

## 2027-01-02 — Updated `session-and-engine.md`
- Sprint 30: added exchange compatibility knobs (369, PersistMessages, RequiresOrigSendingTime, CheckCompID)

## 2027-01-02 — Updated `architecture-overview.md`
- Sprint 28: added cmd/fixgen code generator and typed fix44 package

## 2027-01-02 — Updated `session-and-engine.md`
- Sprint 27: added in-flight resend deduplication/chunking, NextExpectedMsgSeqNum (789), and SessionWindow

## 2027-01-02 — Updated `wire-codec-and-spec.md`
- Sprint 27: added binary DATA/LENGTH parsing and RejectUnknownTags validation

## 2027-01-02 — Updated `session-and-engine.md`
- Sprint 26: added NewFixEngineFromSettings and MultiSessionEngine.RegisterSessionSettings

## 2027-01-02 — Updated `architecture-overview.md`
- Sprint 26: added config.LoadSessions and engine.SessionSettings

## 2027-01-02 — Updated `build-and-verification.md`
- Sprint 25: added native Go fuzz targets for fixmsg, codec, and session framing

## 2027-01-02 — Updated `session-and-engine.md`
- Sprint 22: added split transport/app FixSpec (SetSpecs) and BusinessMessageReject (35=j)

## 2027-01-02 — Updated `wire-codec-and-spec.md`
- Sprint 22: added FixMessage.Reset, in-place LoadFix, and stack-allocated Codec.Parse tokenization

## 2027-01-02 — Updated `session-and-engine.md`
- Sprint 21: added Metrics/AtomicMetrics, graceful Logout, and FileStore.Rotate

## 2026-12-31 — Updated `session-and-engine.md`
- Sprint 18: documented store.FileStore alongside SQLiteStore

## 2026-12-31 — Updated `architecture-overview.md`
- Sprint 18: added store.FileStore

## 2026-12-31 — Updated `session-and-engine.md`
- Sprint 17: automatic 35=3 Reject, SendingTime/PossDup validation, and FIXT.1.1 DefaultApplVerID

## 2026-12-31 — Updated `wire-codec-and-spec.md`
- Sprint 16: optimized ToWire, defaultParse, and Codec.Parse/Serialise hot paths

## 2026-12-31 — Updated `build-and-verification.md`
- Sprint 15: updated golang.org/x/crypto, bumped CI actions to Node 24-native versions, and refreshed README

## 2026-12-31 — Updated `session-and-engine.md`
- Sprint 13: decoupled engine->config and HandlerContext.SM via StateMachineI

## 2026-12-31 — Updated `wire-codec-and-spec.md`
- Sprint 13: ValidateMessage now lives in fixmsg/codec

## 2026-12-31 — Updated `architecture-overview.md`
- Sprint 13: moved ValidateMessage to fixmsg/codec

## 2026-12-31 — Updated `session-and-engine.md`
- Sprint 12: GapFill coalescing, MultiSessionEngine post-Logon re-keying, and codec benchmarks

## 2026-12-31 — Updated `architecture-overview.md`
- Sprint 11: removed cmd/query stub and added cmd/internal/fixtags

## 2026-12-27 — Updated `build-and-verification.md`
- Sprint 9: updated build/test/CI commands for root Go module layout

## 2026-12-27 — Updated `architecture-overview.md`
- Sprint 9: moved Go module to repo root and removed zz_archive

## 2026-12-27 — Updated `session-and-engine.md`
- Sprint 8: added inbound MsgSeqNum gap recovery, AcceptorMode Logon reply, and end-to-end FixSpec wiring

## 2026-12-27 — Updated `session-and-engine.md`
- Sprint 7: aliased engine.Application to handler, extracted engine/reconnect.go, centralized FromAdmin/ToAdmin

## 2026-12-27 — Updated `architecture-overview.md`
- Sprint 7: decoupled scheduler from config via ConfigReader interface

## 2026-12-27 — Updated `architecture-overview.md`
- Sprint 6: 1-way CA TLS 1.2+, removed committed example binaries and dead handler package

## 2026-12-27 — Updated `session-and-engine.md`
- Sprint 6: active-state EventLogoutReceived, no Logout ping-pong, SQLite busy_timeout

## 2026-12-27 — Updated `wire-codec-and-spec.md`
- Sprint 6: nil-safe FixSpec.TagNumber and FirstTag preservation across components

## 2026-12-27 — Updated `session-and-engine.md`
- Sprint 5: fixed Session.Send channel race, SeqManager lock ordering, Scheduler dedup/restart, and Processor double-wrap

## 2026-12-27 — Updated `session-and-engine.md`
- Sprint 4: hardened Session framing, fixed MultiSessionEngine lifecycle/broadcast, and fixed reconnect restart

## 2026-12-27 — Updated `build-and-verification.md`
- Sprint 3: tightened CI workflows (stylecheck --strict, check_claims --range, full trigger paths)

## 2026-12-27 — Updated `session-and-engine.md`
- Sprint 2: fix SequenceReset incoming seq, ResendRequest GapFill CompIDs/SendingTime, and SendMessage store persistence

## 2026-12-27 — Updated `wire-codec-and-spec.md`
- Sprint 2: emit RepeatingGroup FirstTag first, clear stale tags in LoadFix, fix parseGroup count+1

## 2026-12-27 — Updated `build-and-verification.md`
- Sprint 1: switched OKF commands to python3 tools/okf/okf.py and reached 0-warning stylecheck --strict

## 2026-12-27 — Updated `session-and-engine.md`
- Sprint 1: decomposed Application sub-interfaces and injected FixEngine.Config

## 2026-12-27 — Updated `architecture-overview.md`
- Sprint 1: moved OKF CLI to tools/okf/okf.py and added Python tools/verify/ claim+lease scripts

## 2026-12-27 — Updated `architecture-overview.md`
- Migrated and consolidated gofixmsg/doc/ into root docs/ and docs/archive/

## 2026-12-27 — Updated `session-and-engine.md`
- SOLID refactors: Session.Codec, store.Close, split admin handlers, decoupled HeartbeatMonitor

## 2026-12-27 — Updated `build-and-verification.md`
- Added cmd/stylecheck and golangci-lint configuration

## 2026-12-27 — Updated `build-and-verification.md`
- Added docs/coding-style.md reference

## 2026-12-27 — Initialized OKF v0.2 Bundle & Go CLI
- Added pure Go OKF v0.2 CLI and test suite in `gofixmsg/cmd/okf/` (`main.go`, `okf.go`, `okf_test.go`).
- Created root `docs/ARCHITECTURE.md`, `docs/okf-archive/`, and initial OKF concept nodes (`architecture-overview.md`, `wire-codec-and-spec.md`, `session-and-engine.md`, `build-and-verification.md`).
- Bootstrapped `.agents/skills/okf-knowledge-graph/SKILL.md` and `AGENTS.md`.
