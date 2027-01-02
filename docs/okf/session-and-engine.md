---
type: Concept
title: Session, Engine & Persistence
description: FixEngine lifecycle, TCP session framing, admin message handlers, state machine, sequence management, and SQLite store.
resource: engine/session
tags: [engine, session, handler, statemachine, store, heartbeat]
timestamp: 2027-01-02T00:47:40Z
generated: antigravity-agent
verified: engineering-lead
status: active
---

# Session, Engine & Persistence

## Session Framing (`engine/session`)

- `Session` wraps a `net.Conn` with `readLoop`, `writeLoop`, and a buffered `sendCh` (`chan []byte`, capacity 128); shutdown cancels `ctx` without closing `sendCh` so concurrent `Send` calls never race on a closed channel.
- `findBodyLengthFrameEnd(buf)` frames inbound FIX messages using tag `8=` (`BeginString`), tag `9=` (`BodyLength`, capped at 1 MiB), exact byte count, and trailing `10=NNN\x01`; `readLoop` resynchronizes past leading garbage, enforces a 1 MiB buffer cap, and optionally verifies checksums via `SetVerifyChecksum(true)`.
- Complete frames are parsed via `Session.getCodec()` (injectable `fixmsg.Codec` via `SetCodec`, defaulting to `codec.New(nil)`) and dispatched sequentially on the `readLoop` goroutine to preserve message ordering.

## Engine & Lifecycle (`engine`)

- `FixEngine` coordinates `Initiator`, `Session`, `Processor`, `state.StateMachine`, `store.Store`, `SeqManager`, `HeartbeatMonitor`, `heartbeat.Heartbeat`, `Application` callbacks, `Config` (`scheduler.ConfigReader`), `Spec` (`SetSpec` wires `Session.SetCodec` and `codec.ValidateMessage`), `EnforceSeqNum` (`CheckIncomingSeqNum` with automatic `ResendRequest` gap recovery), `AcceptorMode` (auto-Logon reply in `handleLogon`), and `scheduler.RuntimeScheduler`.
- `SetupComponents(sm, st)` wires the processor, sequence manager, INI config (`heartbeat_interval`, `sender_comp_id`, `target_comp_id`, `ssl_*`), default admin handlers, and scheduler actions.
- `AttachSession(s)` invokes `OnCreate`, starts `HeartbeatMonitor` and `hbSender`, wires `s.SetOnMessage` and `s.SetOnClose` (which detaches and optionally starts `startReconnectLoop`), and calls `s.Start()`.
- `MultiSessionEngine` manages multiple concurrent acceptor sessions keyed by session ID, blocking each `handleNewConnection` on `<-s.Context().Done()` so `Acceptor` keeps the connection open for the full session lifetime.
- `FixEngine.Close()` stops any active reconnect loop; `DetachSession` clears `hbSender` and `HeartbeatMonitor.Stop()` resets `ctx` so both restart cleanly on reconnect.

## Handlers, State, Store & Heartbeat

- `engine/handler`: `Processor` dispatches by tag `35` (`MsgType`) and wraps non-admin handlers with `FromApp` / `OnMessage` / `OnReject`. `RegisterDefaultHandlers` wires separate admin handlers (`admin_session.go`, `admin_resend.go`, `admin_heartbeat.go`, `messages.go`) for `A`, `5`, `2` (ResendRequest with GapFill `SendingTime` and outbound persistence in `FixEngine.SendMessage`), `4` (SequenceReset advancing incoming seqnum and rejecting regressions), `1`, and `0`.
- `HeartbeatMonitor`: depends on a narrow `heartbeatEngine` interface (`SendMessage`, `StopSession`, `CompIDs`, `GetLogger`) rather than concrete `*FixEngine`.
- `state.StateMachine`: thread-safe state transitions with async subscriber notifications, including `EventLogoutReceived` from `StateActive`.
- `store.Store` & `store.SQLiteStore`: persists `messages` and `sessions` (`seq`, `in_seq`) in SQLite (`WAL` mode, `SetMaxOpenConns(1)`, `busy_timeout=5000`) and exposes `Close() error`.

## Related Concepts

- [Root Index](./index.md)
- [Architecture Overview](./architecture-overview.md)
- [Wire Codec & QuickFIX Spec](./wire-codec-and-spec.md)
- [Build, Test & Verification](./build-and-verification.md)
