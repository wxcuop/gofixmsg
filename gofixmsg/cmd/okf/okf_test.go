package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const fixturePage = `---
type: Concept
title: Fixture Page
description: Fixture page for okf tests.
resource: fixture/page
tags: [fixture]
timestamp: 2026-01-01T00:00:00Z
timestamp: 2025-12-31T00:00:00Z
timestamp: 2025-12-30T00:00:00Z
status: active
---

# Fixture Page

See [index](./index.md) and [log](./log.md).
`

const fixtureIndex = `---
type: Index
title: Fixture Index
description: Fixture index for okf tests.
resource: okf/index
tags: [index]
timestamp: 2026-01-01T00:00:00Z
status: active
---

# Fixture Index

- [Fixture Page](./page.md)
- [Log](./log.md)
`

const fixtureLog = `---
type: Log
title: Fixture Log
description: Fixture log for okf tests.
resource: okf/log
tags: [log]
timestamp: 2026-01-01T00:00:00Z
timestamp: 2025-12-31T00:00:00Z
status: active
---

# Fixture Log

Newest first.

## 2026-01-01 — Older entry
- Existing entry that must stay below new ones.
`

func runOKF(args ...string) (int, string, string) {
	var out, errBuf bytes.Buffer
	rc := run(args, &out, &errBuf)
	return rc, out.String(), errBuf.String()
}

func setupFixtureBundle(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "index.md"), []byte(fixtureIndex), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "page.md"), []byte(fixturePage), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "log.md"), []byte(fixtureLog), 0o644))
	return dir
}

func TestLintFailsOnDuplicateFrontmatterKey(t *testing.T) {
	bundle := setupFixtureBundle(t)
	rc, out, errOut := runOKF("lint", bundle)
	require.NotEqual(t, 0, rc, out+errOut)
	require.Contains(t, out, "Duplicate frontmatter key: timestamp")
}

func TestUpdateCollapsesTimestampsAndPrependsLog(t *testing.T) {
	bundle := setupFixtureBundle(t)

	rc, out, errOut := runOKF("update", "page.md", "--bundle", bundle, "--log", "Sprint fixture entry")
	require.Equal(t, 0, rc, out+errOut)

	pageBytes, err := os.ReadFile(filepath.Join(bundle, "page.md"))
	require.NoError(t, err)
	require.Equal(t, 1, strings.Count(string(pageBytes), "\ntimestamp:"))

	logBytes, err := os.ReadFile(filepath.Join(bundle, "log.md"))
	require.NoError(t, err)
	logStr := string(logBytes)
	require.Equal(t, 1, strings.Count(logStr, "\ntimestamp:"))

	var headings []string
	for _, line := range strings.Split(logStr, "\n") {
		if strings.HasPrefix(line, "## ") {
			headings = append(headings, line)
		}
	}
	require.GreaterOrEqual(t, len(headings), 2)
	require.Contains(t, headings[0], "Updated `page.md`")
	require.Contains(t, headings[1], "Older entry")

	// Second update must not re-duplicate anything.
	rc, out, errOut = runOKF("update", "page.md", "--bundle", bundle, "--log", "Second fixture entry")
	require.Equal(t, 0, rc, out+errOut)
	pageBytes, _ = os.ReadFile(filepath.Join(bundle, "page.md"))
	logBytes, _ = os.ReadFile(filepath.Join(bundle, "log.md"))
	require.Equal(t, 1, strings.Count(string(pageBytes), "\ntimestamp:"))
	require.Equal(t, 1, strings.Count(string(logBytes), "\ntimestamp:"))

	// Bundle is lint-clean once duplicates are collapsed.
	rc, out, errOut = runOKF("lint", bundle)
	require.Equal(t, 0, rc, out+errOut)
	require.Contains(t, out, "[PASS]")
}

func TestInitAndSetup(t *testing.T) {
	repo := t.TempDir()
	rc, out, errOut := runOKF("setup", "--repo", repo, "--bundle-rel", "docs/okf")
	require.Equal(t, 0, rc, out+errOut)

	require.FileExists(t, filepath.Join(repo, "docs", "okf", "index.md"))
	require.FileExists(t, filepath.Join(repo, "docs", "okf", "log.md"))
	require.FileExists(t, filepath.Join(repo, ".agents", "skills", "okf-knowledge-graph", "SKILL.md"))
	agentsPath := filepath.Join(repo, "AGENTS.md")
	require.FileExists(t, agentsPath)

	// Verify setup does not clobber an existing AGENTS.md.
	custom := "# Custom AGENTS\n"
	require.NoError(t, os.WriteFile(agentsPath, []byte(custom), 0o644))
	rc, out, errOut = runOKF("setup", "--repo", repo)
	require.Equal(t, 0, rc, out+errOut)
	got, err := os.ReadFile(agentsPath)
	require.NoError(t, err)
	require.Equal(t, custom, string(got))

	// Lint and index should pass on freshly initialized bundle.
	bundle := filepath.Join(repo, "docs", "okf")
	rc, out, errOut = runOKF("lint", bundle)
	require.Equal(t, 0, rc, out+errOut)
	rc, out, errOut = runOKF("index", bundle)
	require.Equal(t, 0, rc, out+errOut)
}

func TestLintFailures(t *testing.T) {
	bundle := t.TempDir()
	rc, out, errOut := runOKF("init", bundle, "--name", "testproj")
	require.Equal(t, 0, rc, out+errOut)

	// Add an unreachable page with a missing required key and a broken link.
	badPage := `---
type: Concept
title: Bad Page
description: Missing keys and broken link
resource: bad/page
tags: [bad]
status: active
---

# Bad Page

See [missing](./does-not-exist.md).
`
	require.NoError(t, os.WriteFile(filepath.Join(bundle, "bad.md"), []byte(badPage), 0o644))

	rc, out, _ = runOKF("lint", bundle)
	require.NotEqual(t, 0, rc)
	require.Contains(t, out, "Missing required frontmatter keys: [timestamp]")
	require.Contains(t, out, "Broken relative link -> ./does-not-exist.md")
	require.Contains(t, out, "Unreachable OKF files from index.md: [bad.md]")

	rc, out, _ = runOKF("index", bundle)
	require.NotEqual(t, 0, rc)
	require.Contains(t, out, "bad.md")
}

func TestSearchStatusAndNow(t *testing.T) {
	bundle := t.TempDir()
	rc, _, _ := runOKF("init", bundle, "--name", "searchproj")
	require.Equal(t, 0, rc)

	activePage := `---
type: Concept
title: Wire Codec
description: SOH-delimited FIX wire serialization and parsing.
resource: fixmsg/codec
tags: [codec, wire, soh]
timestamp: 2026-01-02T00:00:00Z
status: active
---

# Wire Codec

Handles BodyLength and CheckSum calculation.
`
	archivedPage := `---
type: Concept
title: Archived Codec
description: Old codec notes.
resource: fixmsg/old
tags: [codec]
timestamp: 2025-01-01T00:00:00Z
status: archived
---

# Archived Codec
`
	require.NoError(t, os.WriteFile(filepath.Join(bundle, "codec.md"), []byte(activePage), 0o644))
	require.NoError(t, os.WriteFile(filepath.Join(bundle, "archived.md"), []byte(archivedPage), 0o644))

	// Ranked JSON search should return codec.md and skip archived.md.
	rc, out, errOut := runOKF("search", "codec", "--bundle", bundle, "--json")
	require.Equal(t, 0, rc, out+errOut)
	var results []searchResult
	require.NoError(t, json.Unmarshal([]byte(out), &results))
	require.Len(t, results, 1)
	require.Equal(t, "docs/okf/codec.md", results[0].File)

	// --toc --json should list all pages.
	rc, out, errOut = runOKF("search", "--toc", "--json", "--bundle", bundle)
	require.Equal(t, 0, rc, out+errOut)
	var rows []tocRow
	require.NoError(t, json.Unmarshal([]byte(out), &rows))
	require.Len(t, rows, 4)

	// status
	rc, out, errOut = runOKF("status", bundle)
	require.Equal(t, 0, rc, out+errOut)
	require.Contains(t, out, "Total pages      : 4 (active: 3, archived: 1)")

	// now
	rc, out, errOut = runOKF("now")
	require.Equal(t, 0, rc, out+errOut)
	require.Regexp(t, `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}Z\n$`, out)
}
