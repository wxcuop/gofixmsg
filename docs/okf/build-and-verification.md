---
type: Concept
title: Build, Test & Verification
description: Go build, vet, race-test, formatting, and OKF knowledge graph validation commands for GoFixMsg.
resource: workflow/build-verification
tags: [build, test, vet, gofmt, okf, verification]
timestamp: 2026-12-27T04:49:01Z
generated: antigravity-agent
verified: engineering-lead
status: active
---

# Build, Test & Verification

## Go Module Commands (`gofixmsg/`)

The Go module lives in `gofixmsg/` (`gofixmsg/go.mod`):

```bash
cd gofixmsg
go build ./...
go vet ./...
go test -race -count=1 ./...
gofmt -l .
go run ./cmd/stylecheck
```

## OKF Knowledge Graph CLI (`cmd/okf`)

Run from the repository root using `go -C gofixmsg run ./cmd/okf`:

```bash
# Table of contents and ranked keyword search
go -C gofixmsg run ./cmd/okf search --toc
go -C gofixmsg run ./cmd/okf search <keywords>

# Bundle status and validation
go -C gofixmsg run ./cmd/okf status
go -C gofixmsg run ./cmd/okf lint
go -C gofixmsg run ./cmd/okf index

# Bump page timestamp and prepend to docs/okf/log.md (newest first)
go -C gofixmsg run ./cmd/okf update <page.md> --log "Summary of update"
```

## Related Concepts

- [Root Index](./index.md)
- [Coding Style](../coding-style.md)
- [Architecture Overview](./architecture-overview.md)
- [Session, Engine & Persistence](./session-and-engine.md)
