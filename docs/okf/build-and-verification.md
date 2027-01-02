---
type: Concept
title: Build, Test & Verification
description: Go build, vet, race-test, formatting, and OKF knowledge graph validation commands for GoFixMsg.
resource: workflow/build-verification
tags: [build, test, vet, gofmt, okf, verification]
timestamp: 2027-01-02T01:21:37Z
generated: antigravity-agent
verified: engineering-lead
status: active
---

# Build, Test & Verification

## Go Module Commands

The Go module lives at the repository root (`go.mod`):

```bash
go build ./...
go vet ./...
go test -race -count=1 ./...
gofmt -l .
go run ./cmd/stylecheck --strict
```

## OKF Knowledge Graph CLI (`tools/okf/okf.py`)

Run from the repository root:

```bash
# Table of contents and ranked keyword search
python3 tools/okf/okf.py search --toc
python3 tools/okf/okf.py search <keywords>

# Bundle status and validation
python3 tools/okf/okf.py status
python3 tools/okf/okf.py lint
python3 tools/okf/okf.py index

# Bump page timestamp and prepend to docs/okf/log.md (newest first)
python3 tools/okf/okf.py update <page.md> --log "Summary of update"
```

## Claims & FIFO Landing Lease (`tools/verify/`)

```bash
python3 tools/verify/check_claims.py --write-index
python3 tools/verify/check_claims.py
```

CI (`.github/workflows/go-tests.yml`) runs `go vet ./...`, `go run ./cmd/stylecheck --strict`, `okf.py lint`/`index`, `check_claims.py --range`, `golangci-lint`, and `go test -race`.

## Related Concepts

- [Root Index](./index.md)
- [Coding Style](../coding-style.md)
- [Architecture Overview](./architecture-overview.md)
- [Session, Engine & Persistence](./session-and-engine.md)
