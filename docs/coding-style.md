# GoFixMsg Coding Style

Style reference for contributors and agents. This records the conventions the
codebase follows; where existing code is mixed, these rules apply to **new and
touched code** — do not churn untouched files just to reflow them.

Build and verification rules live in [`AGENTS.md`](../AGENTS.md) §2, OKF upkeep
in `AGENTS.md` §3, and architectural invariants in the OKF bundle
([`docs/okf/index.md`](okf/index.md)). Where this file and `AGENTS.md` overlap,
`AGENTS.md` is the operative contract and this file is the summary.

---

## 1. Directory Layout

```
gofixmsg/                 # Active Go module (go.mod, Go 1.24+)
  fixmsg/                 #   FixFragment, FixMessage, RepeatingGroup, tags
    codec/                #     SOH wire-format parser & serializer
    spec/                 #     QuickFIX XML data dictionary loader
  engine/                 #   FixEngine, MultiSessionEngine, SeqManager, HeartbeatMonitor, Validator
    session/              #     TCP framing (BodyLength), readLoop, writeLoop
    handler/              #     Processor & default admin handlers (A, 5, 2, 4, 1, 0)
  network/                #   Initiator, Acceptor, buffered Conn, TLS config
  state/                  #   Session StateMachine
  store/                  #   Store interface & SQLiteStore
  heartbeat/              #   Periodic Heartbeat ticker
  scheduler/              #   RuntimeScheduler for config-driven actions
  config/                 #   INI ConfigManager with ENC: decryption
  crypt/                  #   PBKDF2 + AES-256-GCM string encryption
  idgen/                  #   ClOrdID generators
  cmd/                    #   CLI tools (okf, create, parse, query)
  examples/               #   Example initiator/acceptor/parser apps
  integration/            #   End-to-end integration tests
docs/                     # Root documentation, migration, API parity, this file
docs/archive/             # Historical Python-to-Go rewrite planning docs
docs/okf/                 # OKF v0.2 knowledge bundle (architecture knowledge graph)
docs/okf-archive/         # Rotated OKF changelog archives (log-YYYY.md)
zz_archive/               # Archived Python pyfixmsg / pyfixmsg_plus codebase
.agents/                  # Agent skills (okf-knowledge-graph)
```

Module rule: one package per concern under `gofixmsg/`; a new concern gets its
own package, not a pile of unrelated files in an existing one.

---

## 2. Imports & Package Boundaries

- **Three import groups**, separated by blank lines (`goimports` order):
  1. Standard library (`"context"`, `"fmt"`, `"sync"`)
  2. Third-party (`"github.com/stretchr/testify/require"`, `"modernc.org/sqlite"`)
  3. Internal (`"github.com/wxcuop/gofixmsg/fixmsg"`)
- **Acyclic dependencies via consumer-defined interfaces.** Define minimal
  interfaces in the *consuming* package rather than introducing circular imports
  (e.g., `fixmsg.Codec`, `session.ProcessorIface`, `handler.EngineI`,
  `handler.SeqMgrI`).
- **No `init()` goroutines or hidden side effects.** Keep `init()` limited to
  pure static table setup (e.g., `fixmsg.HeaderSortMap`).

---

## 3. Naming

| Item | Convention | Examples |
| :--- | :--- | :--- |
| Packages | Lowercase single word, no underscores | `fixmsg`, `codec`, `spec`, `session`, `store` |
| Exported types | `PascalCase`, domain acronyms preserved | `FixMessage`, `RepeatingGroup`, `TLSConfig`, `ClOrdIDGenerator` |
| Interfaces | Behavior/role name, consumer-scoped | `Codec`, `Store`, `Application`, `ProcessorIface` |
| Constructors | `New<Type>(...)` | `NewFixMessage()`, `NewSession()`, `NewSQLiteStore()` |
| Constants / FIX tags | `PascalCase`, `fixmsg.Tag*` | `fixmsg.TagMsgType`, `fixmsg.TagMsgSeqNum`, `SOH` |
| Receivers | Short, consistent lowercase abbreviation | `(m *FixMessage)`, `(e *FixEngine)`, `(s *Session)` |
| Files | `snake_case.go` / `*_test.go` | `multi_session.go`, `heartbeat_monitor_test.go` |

---

## 4. Code Style, Formatting & Error Handling

- **`gofmt` is mandatory** on all new and touched files. Existing unformatted
  files are standing debt — format files you touch, do not mass-reformat
  unrelated files.
- **File section order**: `package` + GoDoc → `import` → `const` → `type` →
  `var` (sentinels) → `New...` constructors → primary methods → helpers.
- **Size guidelines**: keep files under ~600–800 lines and functions under ~100
  lines; split whole related responsibilities into well-named helpers or files.
- **Comments**: GoDoc on all exported symbols (`// TypeName ...`). Comments
  explain *why* and state invariants (especially FIX tag rules), not *what* the
  next line does.
- **Error handling**:
  - Never ignore `error` returns; check or explicitly discard with a comment.
  - Wrap errors with package/operation context: `fmt.Errorf("codec: parse: %w", err)`.
  - Return early on error; avoid deep `else` nesting.
  - Never silently fall back on store or sequence-number errors (e.g., do not
    default `MsgSeqNum` to `1` when persistence fails).
  - Do not use `panic` for control flow.
- **Logging**: use `log/slog` with structured key-value pairs (`e.Logger.Error("...", "error", err)`).
  Never use `fmt.Printf`/`fmt.Println` in library or engine paths, and never
  pass `nil` to `InfoContext`/`DebugContext` (use `context.Background()` or `Info`/`Debug`).

---

## 5. Concurrency & Lifecycle Discipline

- **Goroutine ownership**: every goroutine must have a clear owner that stops it
  via `context.Context` cancellation and waits on `sync.WaitGroup`.
- **No `recover()` to mask channel races**: never rely on `recover()` to catch
  `send on closed channel` during shutdown. Coordinate `Send` and `Close`/`Stop`
  explicitly with a mutex or dedicated `done` channel.
- **Lock ordering & persistence**: hold the protecting mutex across ordered
  state + persistence updates (e.g., `SeqManager` must not release `mu` before
  `SaveSessionSeq` if concurrent callers can persist out of order), and never
  call `Session.Stop()` synchronously while holding a lock that `DetachSession`
  also acquires (ABBA deadlock).
- **Bounded network buffers**: cap inbound framing buffers (e.g., `Session.readLoop`)
  and resynchronize on malformed frames rather than growing unboundedly.
- **Clean reconnects**: `DetachSession` / `Stop` must leave components in a
  re-startable state (e.g., resetting `ctx` on `HeartbeatMonitor`, `hbSender`,
  and `RuntimeScheduler`), and `FixEngine.Close()` must stop any background
  reconnect loop.

---

## 6. FIX Protocol & Wire Invariants

Do not duplicate protocol details here — the OKF bundle is the source of truth:
- Wire format, `RepeatingGroup`, and QuickFIX XML spec → [`docs/okf/wire-codec-and-spec.md`](okf/wire-codec-and-spec.md)
- Session framing, state machine, handlers, and store → [`docs/okf/session-and-engine.md`](okf/session-and-engine.md)

Key coding rules:
- Use `fixmsg.Tag*` constants instead of raw magic numbers in new code.
- Emit `RepeatingGroup.FirstTag` first for every group member before sorting
  remaining member tags.
- Do not hardcode `"FIX.4.4"` when session or message `BeginString` (tag `8`) is
  available.
- Do not alias caller-owned `[]byte` slices in `RawMessage` or `Send` queues
  when mutation is possible.

---

## 7. Verification & Testing

- Test files live alongside source (`*_test.go`); end-to-end tests live in
  `gofixmsg/integration/`.
- Use `github.com/stretchr/testify/require` for fatal setup/preconditions and
  `assert` for non-fatal checks. Prefer table-driven tests for codecs, state
  transitions, and validators.
- Every bug fix — especially protocol, concurrency, or lifecycle fixes — must
  land with a regression test that exercises the real path (not a stub).
- Mandatory verification commands:
  ```bash
  cd gofixmsg
  go build ./...
  go vet ./...
  go test -race -count=1 ./...
  gofmt -l .
  go run ./cmd/stylecheck
  ```
  `cmd/stylecheck` is a zero-dependency AST/text style checker (`--fix` for
  `gofmt`/whitespace, `--strict` to fail on warnings, including `ISP001`/`DIP001`
  SOLID proxy checks); `gofixmsg/.golangci.yml` configures `golangci-lint` in CI
  (`only-new-issues: true`). Shared LSP contract test suites live in
  `store/contract_test.go`, `fixmsg/codec/contract_test.go`, and
  `idgen/contract_test.go`.
  And from the repository root:
  ```bash
  go -C gofixmsg run ./cmd/okf lint
  go -C gofixmsg run ./cmd/okf index
  ```

---

## 8. Commits & OKF Documentation Discipline

- One logical change per commit; keep historical rewrite docs in `docs/archive/`.
- After any architectural or workflow change, update the relevant `docs/okf/*.md`
  concept page(s), bump the timestamp and prepend a newest-first entry to
  `docs/okf/log.md`, and validate:
  ```bash
  go -C gofixmsg run ./cmd/okf update <page.md> --log "Summary of update"
  go -C gofixmsg run ./cmd/okf lint
  go -C gofixmsg run ./cmd/okf index
  ```
- Keep `docs/okf/log.md` under ~30 KB by rotating older entries to
  `docs/okf-archive/log-YYYY.md`.

---

## 9. SOLID Principles & Go Design Patterns

- **Single Responsibility**: one package/file per concern (`codec`, `spec`,
  `state`, `store`, `heartbeat`, `scheduler`).
- **Open/Closed**: extend message handling via `Processor.Register` and
  `fixmsg.Codec` / `store.Store` / `engine.Application` interfaces rather than
  editing core dispatch loops.
- **Liskov Substitution**: implementations of `Store`, `Codec`, and `Application`
  must honor the full contract (e.g., `Store` implementations must be safe for
  concurrent use and initialized before use).
- **Interface Segregation**: keep consumer-side interfaces minimal
  (`session.ProcessorIface`, `handler.SeqMgrI`).
- **Dependency Inversion**: depend on interfaces in `engine` and `handler`,
  wired via constructors or `SetupComponents`.
- Avoid unnecessary pattern bloat (no speculative factories, observers, or
  mediators without a second real consumer).
