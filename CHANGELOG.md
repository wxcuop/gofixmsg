# Changelog

All notable changes to GoFixMsg are documented in this file.

## [v0.5.0] - 2027-01-01

- **Sprint 30**: Added exchange compatibility knobs (`EnableLastMsgSeqNumProcessed` / tag 369, `DisablePersistMessages`, `DisableRequireOrigSendingTime`, `CheckCompID`) and wired them through `config.LoadSessions` and `engine.SessionSettings`.
- **Sprint 29**: Hardened TLS with auto-SNI (`ServerName`), `HandshakeContext` timeout, zero-downtime `GetCertificate` reload, `MultiSessionEngine.WithTLS`, multi-host initiator failover (`WithFailoverAddrs`), `FileMessageLog`, and end-to-end FIX-over-mTLS test.
- **Sprint 28**: Added `cmd/fixgen` QuickFIX XML → Go code generator and core strongly-typed `fix44` package (`NewOrderSingle`, `ExecutionReport`, `OrderCancelRequest`, `OrderCancelReplaceRequest`, `OrderCancelReject`).
- **Sprint 27**: Added binary `DATA`/`LENGTH` embedded-SOH parsing, in-flight `ResendRequest` deduplication & chunking (`ResendRequestChunkSize`), `NextExpectedMsgSeqNum (789)`, `scheduler.SessionWindow`, and `ValidationOptions.RejectUnknownTags`.

## [v0.4.0] - 2027-01-01

- **Sprint 26**: Added QuickFIX-style `[DEFAULT]` + `[SESSION]` INI loader (`config.LoadSessions`), `engine.NewFixEngineFromSettings`, `MultiSessionEngine.RegisterSessionSettings`, and end-to-end config bootstrap test.
- **Sprint 25**: Added native Go fuzz targets (`FuzzFixMessageLoadFix`, `FuzzCodecParse`, `FuzzSessionFraming`).

## [v0.3.1] - 2027-01-01

- **Sprint 24**: Fixed `golangci-lint` (`revive`) doc comments on `Metrics` implementations and registered `MultiSessionEngine` sessions before `AttachSession` to eliminate the Logon-rekey race.

## [v0.3.0] - 2027-01-01

- **Sprint 23**: Finalized `v0.3.0` changelog and README.
- **Sprint 22**: Added split transport/application `FixSpec` support (`SetSpecs`), `BusinessMessageReject (35=j)` helper, `FixMessage.Reset()`, in-place `LoadFix`, and stack-allocated `Codec.Parse` tokenization.
- **Sprint 21**: Added zero-dependency `Metrics` / `AtomicMetrics`, graceful `FixEngine.Logout(timeout)`, and `FileStore.Rotate()`.
- **Sprint 20**: Added wire-level QuickFIX interop conformance suite (`integration/quickfix_interop_test.go`).
- **Sprint 19**: Fixed `network.Conn` concurrent write race, upgraded `golangci-lint` config to v2, and fixed `Publish GoDoc` Go version.

## [v0.2.0] - 2026-12-31

- **Sprint 18**: Added high-throughput append-only `store.FileStore` (passing `RunStoreContractTests`) with reopen persistence and benchmarks.
- **Sprint 17**: Added automatic Session Reject (`35=3`) on validation failure, `MaxSendingTimeDrift` / `PossDupFlag` / `OrigSendingTime` checks (`engine/timecheck.go`), and `FIXT.1.1` + `DefaultApplVerID (1137)` support.
- **Sprint 16**: Optimized `fixmsg.ToWire`, `defaultParse`, and `fixmsg/codec` (`Parse`/`Serialise`) hot paths (2.4x faster `ToWire`, 65% fewer allocations).
- **Sprint 15**: Updated `golang.org/x/crypto` to clear all Dependabot alerts, bumped GitHub Actions workflows to Node 24-native versions, and refreshed `README.md`.

## [v0.1.0] - 2026-12-30

- **Sprint 14**: Added `.github/workflows/release.yml` for automated GitHub Releases on `v*` tags and finalized `v0.1.0` changelog.
- **Sprint 13**: Moved `ValidateMessage` to `fixmsg/codec`, decoupled `FixEngine.Config` via `scheduler.ConfigReader`, and decoupled `HandlerContext.SM` via `StateMachineI`.
- **Sprint 12**: Coalesced contiguous GapFills in `handleResendRequest`, added post-Logon `MultiSessionEngine` session ID re-keying (`BeginString:SenderCompID:TargetCompID`), and added `fixmsg`/`fixmsg/codec` benchmarks.
- **Sprint 11**: Added `config` unit tests, real TCP reconnect-backoff and end-to-end gap-recovery integration tests, removed `cmd/query` stub, and extracted shared `cmd/internal/fixtags`.
- **Sprint 10**: Guarded nil `net.Conn` on closed listener in `TestEngineConnect` and `TestEngineStoreIntegration` for macOS CI.

- **Sprint 9**: Moved the Go module (`go.mod`, `go.sum`, and all Go packages) to the repository root for standard `go get github.com/wxcuop/gofixmsg@v0.1.0` support; removed `zz_archive/`.
- **Sprint 8**: Added inbound `MsgSeqNum (34)` validation & automatic `ResendRequest (35=2)` gap recovery (`CheckIncomingSeqNum` / `EnforceSeqNum`), `AcceptorMode` Logon reply, and end-to-end `FixSpec` wiring (`SetSpec`).
- **Sprint 7**: Reduced package coupling (`engine.Application` aliased to `engine/handler`, `scheduler` decoupled via `ConfigReader`, `engine/reconnect.go` extracted, `FromAdmin`/`ToAdmin` centralized).
- **Sprint 6**: Fixed `FixSpec.TagNumber` nil guard & `FirstTag` preservation across `<component>`s, active-state `EventLogoutReceived`, Logout ping-pong guard, SQLite `SetMaxOpenConns(1)` + `busy_timeout`, 1-way CA TLS 1.2+, and removed committed binaries/dead `handler/` package.
- **Sprint 5**: Fixed `Session.Send` close/send race, `SeqManager` lock ordering across `SaveSessionSeq`, `RuntimeScheduler` deduplication & restartability, and `Processor.RegisterWithFromApp` double-wrapping.
- **Sprint 4**: Hardened `Session.readLoop` (1 MiB buffer cap, `"8="` resync, optional checksum verification), fixed `MultiSessionEngine` acceptor connection lifetime & `BroadcastMessage`, and fixed reconnect restart for `HeartbeatMonitor` and `hbSender`.
- **Sprint 3**: Tightened GitHub Actions workflows (`stylecheck --strict`, `check_claims.py --range`).
- **Sprint 2**: Fixed `RepeatingGroup.FirstTag` delimiter-first serialization, `LoadFix` stale-tag clearing, `parseGroup` `count+1` boundary, `SequenceReset` incoming sequence update, `ResendRequest` GapFill CompIDs/`SendingTime`, and `SendMessage` store persistence.
- **Sprint 1**: Added `cmd/stylecheck`, `docs/coding-style.md`, `docs/okf/`, `tools/okf/okf.py`, `tools/verify/check_claims.py`, `tools/verify/landing_lease.py`, LSP contract tests, and SOLID refactors.
