# GoFixMsg Agent Instructions & Workspace Rules

GoFixMsg is a FIX (Financial Information eXchange) protocol engine and wire-format library written in Go (`gofixmsg/`).

## 1. Knowledge Graph First (`docs/okf/`)

Before scanning historical files in `docs/archive/` or archived Python code in `zz_archive/`, **always consult the Open Knowledge Format (OKF v0.2) bundle** at [`docs/okf/index.md`](docs/okf/index.md):

- **Root Navigator**: [`docs/okf/index.md`](docs/okf/index.md)
- **Evolution Log (newest first, ~30 KB cap)**: [`docs/okf/log.md`](docs/okf/log.md); older entries in [`docs/okf-archive/`](docs/okf-archive/)
- **Concept Nodes**:
  - [`docs/okf/architecture-overview.md`](docs/okf/architecture-overview.md) — Repository layout, Go module boundary, and package map
  - [`docs/okf/wire-codec-and-spec.md`](docs/okf/wire-codec-and-spec.md) — `FixFragment`, `FixMessage`, `RepeatingGroup`, `fixmsg/codec`, QuickFIX XML `fixmsg/spec`
  - [`docs/okf/session-and-engine.md`](docs/okf/session-and-engine.md) — `FixEngine`, `MultiSessionEngine`, `engine/session`, `engine/handler`, `state`, `store`
  - [`docs/okf/build-and-verification.md`](docs/okf/build-and-verification.md) — Build, test, vet, `gofmt`, and OKF CLI commands

## 2. Build & Verification Rules

- **Code Style**: Follow [`docs/coding-style.md`](docs/coding-style.md) for Go formatting, naming, error handling, concurrency, and FIX protocol conventions.

The Go module lives in `gofixmsg/` (`gofixmsg/go.mod`). Run:

```bash
cd gofixmsg
go build ./...
go vet ./...
go test -race -count=1 ./...
gofmt -l .
go run ./cmd/stylecheck
```

Validate the OKF bundle from the repository root:

```bash
go -C gofixmsg run ./cmd/okf lint
go -C gofixmsg run ./cmd/okf index
```

## 3. OKF Maintenance Rules

- After editing any concept page in `docs/okf/`, bump its `timestamp:` and prepend a changelog entry (newest first) to `docs/okf/log.md`:
  ```bash
  go -C gofixmsg run ./cmd/okf update <page.md> --log "Summary of update"
  ```
- Keep `docs/okf/log.md` under ~30 KB by rotating older entries to `docs/okf-archive/log-YYYY.md`.
- Keep historical rewrite docs in `docs/archive/`.

## 4. Claims & FIFO Landing Lease

- Claim before editing: create `in-flight/NNN.md` (see [`in-flight/README.md`](in-flight/README.md)), regenerate [`IN-FLIGHT.md`](IN-FLIGHT.md) via `python3 tools/verify/check_claims.py --write-index`, and validate with `python3 tools/verify/check_claims.py`.
- Serialize final rebase -> regate -> push through `python3 tools/verify/landing_lease.py`, deleting `in-flight/NNN.md` and regenerating `IN-FLIGHT.md` in the landing commit.
