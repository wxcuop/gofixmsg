# Changelog

All notable changes to GoFixMsg are documented in this file.

## [Unreleased] — v0.1.0 Ready

- **Sprint 9**: Moved the Go module (`go.mod`, `go.sum`, and all Go packages) to the repository root for standard `go get github.com/wxcuop/gofixmsg@v0.1.0` support; removed `zz_archive/`.
- **Sprint 8**: Added inbound `MsgSeqNum (34)` validation & automatic `ResendRequest (35=2)` gap recovery (`CheckIncomingSeqNum` / `EnforceSeqNum`), `AcceptorMode` Logon reply, and end-to-end `FixSpec` wiring (`SetSpec`).
- **Sprint 7**: Reduced package coupling (`engine.Application` aliased to `engine/handler`, `scheduler` decoupled via `ConfigReader`, `engine/reconnect.go` extracted, `FromAdmin`/`ToAdmin` centralized).
- **Sprint 6**: Fixed `FixSpec.TagNumber` nil guard & `FirstTag` preservation across `<component>`s, active-state `EventLogoutReceived`, Logout ping-pong guard, SQLite `SetMaxOpenConns(1)` + `busy_timeout`, 1-way CA TLS 1.2+, and removed committed binaries/dead `handler/` package.
- **Sprint 5**: Fixed `Session.Send` close/send race, `SeqManager` lock ordering across `SaveSessionSeq`, `RuntimeScheduler` deduplication & restartability, and `Processor.RegisterWithFromApp` double-wrapping.
- **Sprint 4**: Hardened `Session.readLoop` (1 MiB buffer cap, `"8="` resync, optional checksum verification), fixed `MultiSessionEngine` acceptor connection lifetime & `BroadcastMessage`, and fixed reconnect restart for `HeartbeatMonitor` and `hbSender`.
- **Sprint 3**: Tightened GitHub Actions workflows (`stylecheck --strict`, `check_claims.py --range`).
- **Sprint 2**: Fixed `RepeatingGroup.FirstTag` delimiter-first serialization, `LoadFix` stale-tag clearing, `parseGroup` `count+1` boundary, `SequenceReset` incoming sequence update, `ResendRequest` GapFill CompIDs/`SendingTime`, and `SendMessage` store persistence.
- **Sprint 1**: Added `cmd/stylecheck`, `docs/coding-style.md`, `docs/okf/`, `tools/okf/okf.py`, `tools/verify/check_claims.py`, `tools/verify/landing_lease.py`, LSP contract tests, and SOLID refactors.
