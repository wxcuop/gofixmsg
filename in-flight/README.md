# In-flight sprint claims

One file per active claim: `in-flight/NNN.md`, filename = sprint
number. Claims live on `main`, visible to every stream and sandbox;
`main` is the only shared truth. [`IN-FLIGHT.md`](../IN-FLIGHT.md) is a
generated index (`python3 tools/verify/check_claims.py --write-index`);
hand edits fail CI. Closed history is not kept in-tree: the landing
commit message and the OKF log carry it (`git log --grep='Sprint NNN'`
finds any sprint).

## Claim file format

YAML frontmatter (scalars, inline `[]` lists, block lists, quoted strings)
plus a free-text body with scope detail and exclusions:

```markdown
---
sprint: 1
title: Short scope title
owner: Develop
status: claimed            # claimed | implementing | gating | parked
base: 804f8a9              # origin/main SHA at claim time
claimed_at: 2026-12-26T23:55:00-05:00
expires_at: 2027-01-02T23:55:00-05:00   # default +7 days
landing_order: 1           # relative; lower lands first among overlaps
after: []                  # sprint numbers that must land first
touch:
  - gofixmsg/engine/*.go
okf_impact:
  - docs/okf/session-and-engine.md
# or: okf_impact: none
#     okf_none_reason: "test tooling only, no design surface"
gates: standard            # standard | md-only | full
---

Scope, exclusions, repro. Preserve other claims' scope.
```

## Rules

1. **Claim**: fetch `origin/main`, pick the next free number, add
   `in-flight/NNN.md`, regenerate `IN-FLIGHT.md`, and push fast-forward.
2. **Update**: edit only your own claim file and regenerate `IN-FLIGHT.md`
   in the same commit.
3. **Land**: the product commit deletes your claim file
   (`git rm in-flight/NNN.md`) in the same commit as code + OKF updates,
   and regenerates `IN-FLIGHT.md`.
4. **FIFO Landing Lease**: serialize the final rebase -> regate -> push
   window through `python3 tools/verify/landing_lease.py`.

## Checker

`python3 tools/verify/check_claims.py` runs in CI on every push and PR.
