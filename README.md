# GoFixMsg

[![Go Tests](https://github.com/wxcuop/gofixmsg/actions/workflows/go-tests.yml/badge.svg)](https://github.com/wxcuop/gofixmsg/actions/workflows/go-tests.yml)
[![Release](https://img.shields.io/github/v/release/wxcuop/gofixmsg)](https://github.com/wxcuop/gofixmsg/releases)
[![GoDoc](https://img.shields.io/badge/godoc-reference-blue.svg)](https://wxcuop.github.io/gofixmsg/godoc/index.html)

A FIX (Financial Information eXchange) protocol engine and wire-format library written in Go.

## Overview

GoFixMsg is an implementation of the FIX session management library, providing support for:

- **Async-first architecture** using goroutines for concurrent session handling
- **State machine-based session management** (`Disconnected` → `Connecting` → `AwaitingLogon` → `Active` → `LogoutInProgress`)
- **Flexible message handlers** for custom FIX message processing
- **Persistent message stores** with SQLite (`SQLiteStore`) and append-only file (`FileStore` with `Rotate()`) support
- **Observability & lifecycle** via zero-dependency `Metrics` / `AtomicMetrics` hooks and graceful `Logout(timeout)`
- **QuickFIX-style INI config** (`[DEFAULT]` + `[SESSION]` sections) and native Go fuzz targets for wire/codec/session framing
- **TLS/mTLS & failover** with auto-SNI, handshake timeouts, zero-downtime cert reload, and multi-host initiator failover
- **Typed FIX 4.4 & codegen** via `fix44` package and `cmd/fixgen` QuickFIX XML generator
- **Heartbeat and test request management**
- **Multi-session support** with configurable scheduling

## Installation

```bash
go get github.com/wxcuop/gofixmsg@v0.5.0
```

Requires **Go 1.26+**.

## QuickStart

```go
package main

import (
	"log"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

func main() {
	st := store.NewSQLiteStore()
	if err := st.Init(":memory:"); err != nil {
		log.Fatal(err)
	}
	defer st.Close()

	eng := engine.NewFixEngine(network.NewInitiator("127.0.0.1:5001"))
	eng.SenderCompID = "CLIENT"
	eng.TargetCompID = "SERVER"
	eng.SetEnforceSeqNum(true)
	eng.SetupComponents(state.NewStateMachine(), st)

	if s, err := spec.Load("FIX44.xml"); err == nil {
		eng.SetSpec(s)
	}

	if err := eng.Connect(); err != nil {
		log.Fatal(err)
	}
	defer eng.Close()

	order := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "D",
		fixmsg.TagClOrdID:     "ORD-1",
		fixmsg.TagSymbol:      "AAPL",
	})
	if err := eng.SendMessage(order); err != nil {
		log.Fatal(err)
	}
}
```

See `examples/` for complete initiator and acceptor applications.

## Directory Structure

- `engine/` - Core FIX engine, `FixEngine`, `MultiSessionEngine`, and `engine/handler/`
- `fixmsg/` - FIX message parsing, serialization, `fixmsg/codec/`, and `fixmsg/spec/`
- `network/` - Network connection management (`Initiator` / `Acceptor`, TLS)
- `store/` - Message persistence layer
- `state/` - Session state machine
- `heartbeat/` - Heartbeat and test request logic
- `scheduler/` - Scheduled tasks for session actions
- `integration/` - Integration tests
- `examples/` - Example applications

## Building & Running Tests

```bash
go build ./...
go vet ./...
go test -race -count=1 ./...
go run ./cmd/stylecheck --strict
```

## Documentation

- [Architecture Overview](docs/ARCHITECTURE.md) - High-level system design
- [OKF Knowledge Graph](docs/okf/index.md) - Structured architecture & workflow graph
- [Coding Style](docs/coding-style.md) - Go style, concurrency, and SOLID conventions
- [Migration Guide](docs/migration.md) - Python-to-Go migration guide

## License

See [LICENSE.md](LICENSE.md) for licensing information.
