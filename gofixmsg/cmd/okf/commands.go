package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const skillTemplate = `---
name: okf-knowledge-graph
description: >-
  Use this skill to navigate, query, update, and validate the Open Knowledge Format (OKF v0.2)
  knowledge bundle in %s/ whenever researching project architecture or recording new
  architectural decisions, ABI/API rules, or invariants.
---

# Open Knowledge Format (OKF v0.2) Skill

This skill provides the workflow for traversing and maintaining the structured knowledge graph in [` + "`%s/index.md`" + `](../../../%s/index.md).

## 1. Navigating & Searching the Knowledge Graph (Query-First)

1. **Always start at [` + "`%s/index.md`" + `](../../../%s/index.md).**
2. Follow relative markdown links from ` + "`index.md`" + ` to the specific domain concept page you need.
3. **Ranked Search & Table of Contents**: Before falling back to raw ` + "`grep`" + ` across legacy docs, use ` + "`%s`" + `:
   ` + "```bash" + `
   # Ranked keyword search across title (5x), tags/resource (4x), description (3x), headings (2x), body (1x)
   %s search <keywords>

   # Print full Table of Contents with summaries and tags
   %s search --toc

   # Check bundle status and page timestamps
   %s status
   ` + "```" + `

## 2. Adding or Updating an OKF Concept Node

Every ` + "`.md`" + ` file in ` + "`%s/`" + ` must begin with a valid OKF v0.2 YAML frontmatter block containing all required keys (` + "`type`, `title`, `description`, `resource`, `tags`, `timestamp`, `status`" + `):

` + "```markdown" + `
---
type: Concept
title: Concise Concept Title
description: One-sentence summary of the architectural rule or subsystem.
resource: category/slug
tags: [tag1, tag2, tag3]
timestamp: %s
generated: antigravity-agent
verified: engineering-lead
status: active
---
` + "```" + `

### Graph Linking & Updating Rules
- Link every new concept file from [` + "`%s/index.md`" + `](../../../%s/index.md) using a relative path (` + "`[Title](./my-concept.md)`" + `).
- Include a ` + "`## Related Concepts`" + ` section at the bottom of each concept file with relative links back to ` + "`[Root Index](./index.md)`" + ` and related peer nodes.
- After editing a concept page, bump its timestamp and prepend a changelog entry (newest first) to [` + "`%s/log.md`" + `](../../../%s/log.md):
  ` + "```bash" + `
  %s update <page.md> --log "Describe the architectural update"
  ` + "```" + `

## 3. Validating the OKF Bundle

After creating or editing any file in ` + "`%s/`" + `, always run:

` + "```bash" + `
%s lint
%s index
` + "```" + `

Ensure both report ` + "`[PASS]`" + ` / ` + "`[OK]`" + ` with ` + "`0`" + ` broken links, valid YAML frontmatter, and 100%% reachability from ` + "`index.md`" + `.
`

func formatSkill(bundleRel, cliCmd, ts string) string {
	b := strings.Trim(bundleRel, "/")
	return fmt.Sprintf(skillTemplate,
		b,
		b, b,
		b, b,
		cliCmd,
		cliCmd, cliCmd, cliCmd,
		b,
		ts,
		b, b,
		b, b,
		cliCmd,
		b,
		cliCmd, cliCmd,
	)
}

func cmdInit(bundleDir, projectName string, stdout, stderr io.Writer) int {
	if err := os.MkdirAll(bundleDir, 0o755); err != nil {
		fmt.Fprintf(stderr, "[ERROR] Failed to create %s: %v\n", bundleDir, err)
		return 1
	}
	ts := nowISO()
	indexPath := filepath.Join(bundleDir, "index.md")
	logPath := filepath.Join(bundleDir, "log.md")

	if _, err := os.Stat(indexPath); os.IsNotExist(err) {
		content := fmt.Sprintf(`---
type: Index
title: %s Knowledge Graph (OKF Bundle)
description: Root navigator and knowledge graph entry point for AI coding agents working on %s.
resource: okf/index
tags: [index, navigation, okf]
timestamp: %s
generated: okf-cli
verified: engineering-lead
status: active
---

# %s Open Knowledge Format (OKF) Bundle

Welcome to the **%s Knowledge Graph**. Start here to navigate architectural rules, invariants, and workflows.

- **Changelog / Evolution**: [Bundle Log](./log.md)
`, projectName, projectName, ts, projectName, projectName)
		if err := os.WriteFile(indexPath, []byte(content), 0o644); err != nil {
			fmt.Fprintf(stderr, "[ERROR] Failed to write %s: %v\n", indexPath, err)
			return 1
		}
		fmt.Fprintf(stdout, "[OK] Created %s\n", indexPath)
	} else {
		fmt.Fprintf(stdout, "[SKIP] %s already exists\n", indexPath)
	}

	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		content := fmt.Sprintf(`---
type: Log
title: %s OKF Knowledge Bundle Log
description: Sequential changelog tracking how and when the %s OKF knowledge bundle evolves.
resource: okf/log
tags: [changelog, log, okf]
timestamp: %s
generated: okf-cli
verified: engineering-lead
status: active
---

# %s OKF Bundle Log

This file tracks sequential updates to the [%s OKF Knowledge Graph](./index.md).

## %s — Initialized OKF v0.2 Bundle
- Created [index.md](./index.md) and [log.md](./log.md).
`, projectName, projectName, ts, projectName, projectName, ts[:10])
		if err := os.WriteFile(logPath, []byte(content), 0o644); err != nil {
			fmt.Fprintf(stderr, "[ERROR] Failed to write %s: %v\n", logPath, err)
			return 1
		}
		fmt.Fprintf(stdout, "[OK] Created %s\n", logPath)
	} else {
		fmt.Fprintf(stdout, "[SKIP] %s already exists\n", logPath)
	}

	return 0
}

func cmdSetup(repoRoot, bundleRel string, stdout, stderr io.Writer) int {
	absRoot, err := filepath.Abs(repoRoot)
	if err != nil {
		fmt.Fprintf(stderr, "[ERROR] Resolve repo root: %v\n", err)
		return 1
	}
	bundleRel = strings.Trim(bundleRel, "/")
	bundleDir := filepath.Join(absRoot, bundleRel)
	if info, err := os.Stat(bundleDir); err != nil || !info.IsDir() {
		if rc := cmdInit(bundleDir, filepath.Base(absRoot), stdout, stderr); rc != 0 {
			return rc
		}
	}

	cliCmd := "go -C gofixmsg run ./cmd/okf"
	skillDir := filepath.Join(absRoot, ".agents", "skills", "okf-knowledge-graph")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		fmt.Fprintf(stderr, "[ERROR] Create skill dir: %v\n", err)
		return 1
	}
	skillFile := filepath.Join(skillDir, "SKILL.md")
	if err := os.WriteFile(skillFile, []byte(formatSkill(bundleRel, cliCmd, nowISO())), 0o644); err != nil {
		fmt.Fprintf(stderr, "[ERROR] Write skill file: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "[OK] Configured agent skill -> %s\n", skillFile)

	agentsMD := filepath.Join(absRoot, "AGENTS.md")
	if _, err := os.Stat(agentsMD); os.IsNotExist(err) {
		content := fmt.Sprintf(`# Agent Instructions & Workspace Rules

%s

Before scanning historical files in `+"`docs/`"+`, **always consult the Open Knowledge Format (OKF v0.2) bundle** at [`+"`%s/index.md`"+`](%s/index.md):

- **Root Navigator**: [`+"`%s/index.md`"+`](%s/index.md)
- **Sequential Evolution Log**: [`+"`%s/log.md`"+`](%s/log.md)
- **CLI Commands**:
  `+"```bash"+`
  %s search --toc
  %s search <query>
  %s status
  %s update <page.md> --log "Summary of update"
  %s lint
  `+"```"+`
`, agentsSectionMarker, bundleRel, bundleRel, bundleRel, bundleRel, bundleRel, bundleRel,
			cliCmd, cliCmd, cliCmd, cliCmd, cliCmd)
		if err := os.WriteFile(agentsMD, []byte(content), 0o644); err != nil {
			fmt.Fprintf(stderr, "[ERROR] Write AGENTS.md: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "[OK] Created workspace rules -> %s\n", agentsMD)
	} else {
		fmt.Fprintf(stdout, "[OK] Verified existing workspace rules -> %s\n", agentsMD)
	}

	return 0
}

func cmdLint(bundleDir string, stdout, stderr io.Writer) int {
	info, err := os.Stat(bundleDir)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "[ERROR] OKF directory not found: %s\n", bundleDir)
		return 1
	}
	mdFiles, err := listMDFiles(bundleDir)
	if err != nil {
		fmt.Fprintf(stderr, "[ERROR] Read bundle directory: %v\n", err)
		return 1
	}
	fileSet := make(map[string]bool, len(mdFiles))
	for _, f := range mdFiles {
		fileSet[f] = true
	}
	if !fileSet["index.md"] {
		fmt.Fprintln(stderr, "[ERROR] Missing required root navigator file: index.md")
		return 1
	}
	if !fileSet["log.md"] {
		fmt.Fprintln(stderr, "[ERROR] Missing required sequential changelog file: log.md")
		return 1
	}

	absBundle, _ := filepath.Abs(bundleDir)
	var errorsList []string
	edges := make(map[string]map[string]bool, len(mdFiles))
	for _, f := range mdFiles {
		edges[f] = make(map[string]bool)
	}

	for _, fname := range mdFiles {
		fpath := filepath.Join(bundleDir, fname)
		raw, err := os.ReadFile(fpath)
		if err != nil {
			errorsList = append(errorsList, fmt.Sprintf("%s: %v", fname, err))
			continue
		}
		meta, _, parseErr := parsePage(fpath)
		if parseErr != "" {
			errorsList = append(errorsList, fmt.Sprintf("%s: %s", fname, parseErr))
		} else if meta != nil {
			var missing []string
			for _, k := range requiredKeys {
				if _, ok := meta[k]; !ok {
					missing = append(missing, k)
				}
			}
			if len(missing) > 0 {
				sort.Strings(missing)
				errorsList = append(errorsList, fmt.Sprintf("%s: Missing required frontmatter keys: %v", fname, missing))
			}
		}

		for _, m := range linkRE.FindAllStringSubmatch(string(raw), -1) {
			target := m[2]
			if isExternalOrAnchor(target) {
				continue
			}
			targetPath := strings.SplitN(target, "#", 2)[0]
			resolved, err := filepath.Abs(filepath.Join(bundleDir, targetPath))
			if err != nil {
				errorsList = append(errorsList, fmt.Sprintf("%s: Broken relative link -> %s", fname, target))
				continue
			}
			if _, err := os.Stat(resolved); os.IsNotExist(err) {
				errorsList = append(errorsList, fmt.Sprintf("%s: Broken relative link -> %s", fname, target))
			} else if filepath.Dir(resolved) == absBundle {
				edges[fname][filepath.Base(resolved)] = true
			}
		}
	}

	visited := make(map[string]bool)
	stack := []string{"index.md"}
	for len(stack) > 0 {
		curr := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if visited[curr] {
			continue
		}
		visited[curr] = true
		for nxt := range edges[curr] {
			if !visited[nxt] {
				stack = append(stack, nxt)
			}
		}
	}

	var unreachable []string
	for _, f := range mdFiles {
		if !visited[f] {
			unreachable = append(unreachable, f)
		}
	}
	if len(unreachable) > 0 {
		sort.Strings(unreachable)
		errorsList = append(errorsList, fmt.Sprintf("Unreachable OKF files from index.md: %v", unreachable))
	}

	edgeCount := 0
	for _, v := range edges {
		edgeCount += len(v)
	}

	fmt.Fprintln(stdout, "======================================================================")
	fmt.Fprintln(stdout, "OKF BUNDLE VALIDATION SUMMARY")
	fmt.Fprintln(stdout, "======================================================================")
	fmt.Fprintf(stdout, "Bundle path : %s\n", bundleDir)
	fmt.Fprintf(stdout, "Files found : %d (%s)\n", len(mdFiles), strings.Join(mdFiles, ", "))
	fmt.Fprintf(stdout, "Graph edges : %d internal links\n", edgeCount)
	fmt.Fprintf(stdout, "Reachable   : %d/%d from index.md\n", len(visited), len(mdFiles))

	if len(errorsList) > 0 {
		fmt.Fprintln(stdout, "\n[FAIL] Validation errors:")
		for _, e := range errorsList {
			fmt.Fprintf(stdout, "  - %s\n", e)
		}
		return 1
	}

	fmt.Fprintln(stdout, "\n[PASS] All OKF v0.2 frontmatter schemas, relative links, and graph reachability verified!")
	fmt.Fprintln(stdout, "======================================================================")
	return 0
}

func cmdStatus(bundleDir string, stdout, stderr io.Writer) int {
	info, err := os.Stat(bundleDir)
	if err != nil || !info.IsDir() {
		fmt.Fprintf(stderr, "[ERROR] OKF directory not found: %s\n", bundleDir)
		return 1
	}
	mdFiles, err := listMDFiles(bundleDir)
	if err != nil {
		fmt.Fprintf(stderr, "[ERROR] Read bundle directory: %v\n", err)
		return 1
	}

	activeCount, archivedCount, totalLinks := 0, 0, 0
	type pageInfo struct {
		ts, fname, ptype, title string
	}
	pages := make([]pageInfo, 0, len(mdFiles))

	for _, fname := range mdFiles {
		fpath := filepath.Join(bundleDir, fname)
		raw, err := os.ReadFile(fpath)
		if err != nil {
			continue
		}
		meta, _, _ := parsePage(fpath)
		if meta == nil {
			meta = map[string]string{}
		}
		status := meta["status"]
		if status == "" {
			status = "active"
		}
		if strings.ToLower(status) == "archived" {
			archivedCount++
		} else {
			activeCount++
		}
		for _, m := range linkRE.FindAllStringSubmatch(string(raw), -1) {
			if !isExternalOrAnchor(m[2]) {
				totalLinks++
			}
		}
		pages = append(pages, pageInfo{
			ts: meta["timestamp"], fname: fname, ptype: meta["type"], title: meta["title"],
		})
	}

	sort.Slice(pages, func(i, j int) bool {
		if pages[i].ts != pages[j].ts {
			return pages[i].ts > pages[j].ts
		}
		return pages[i].fname > pages[j].fname
	})

	fmt.Fprintln(stdout, "======================================================================")
	fmt.Fprintln(stdout, "OKF BUNDLE STATUS")
	fmt.Fprintln(stdout, "======================================================================")
	fmt.Fprintf(stdout, "Bundle directory : %s\n", bundleDir)
	fmt.Fprintf(stdout, "Total pages      : %d (active: %d, archived: %d)\n", len(mdFiles), activeCount, archivedCount)
	fmt.Fprintf(stdout, "Internal links   : %d\n", totalLinks)
	fmt.Fprintln(stdout, "\nPages by timestamp:")
	for _, p := range pages {
		fmt.Fprintf(stdout, "  - %-28s [%-13s] %s  (%s)\n", p.fname, p.ptype, p.ts, p.title)
	}
	fmt.Fprintln(stdout, "======================================================================")
	return 0
}

func cmdUpdate(bundleDir, pageArg, logMsg string, stdout, stderr io.Writer) int {
	pagePath := pageArg
	if _, err := os.Stat(pagePath); os.IsNotExist(err) {
		cand := filepath.Join(bundleDir, pageArg)
		if !strings.HasSuffix(cand, ".md") {
			cand += ".md"
		}
		pagePath = cand
	}
	if _, err := os.Stat(pagePath); os.IsNotExist(err) {
		fmt.Fprintf(stderr, "[ERROR] OKF page not found: %s\n", pageArg)
		return 1
	}

	raw, err := os.ReadFile(pagePath)
	if err != nil {
		fmt.Fprintf(stderr, "[ERROR] Read %s: %v\n", pagePath, err)
		return 1
	}
	ts := nowISO()
	newText, count := bumpTimestamp(string(raw), ts)
	if count == 0 {
		fmt.Fprintf(stderr, "[ERROR] Could not find 'timestamp:' key in %s\n", filepath.Base(pagePath))
		return 1
	}
	if err := os.WriteFile(pagePath, []byte(newText), 0o644); err != nil {
		fmt.Fprintf(stderr, "[ERROR] Write %s: %v\n", pagePath, err)
		return 1
	}
	fmt.Fprintf(stdout, "[OK] Updated timestamp in %s -> %s\n", filepath.Base(pagePath), ts)

	if logMsg != "" {
		logPath := filepath.Join(bundleDir, "log.md")
		if logRaw, err := os.ReadFile(logPath); err == nil {
			logText, _ := bumpTimestamp(string(logRaw), ts)
			dateStr := ts[:10]
			entry := fmt.Sprintf("## %s — Updated `%s`\n- %s\n\n", dateStr, filepath.Base(pagePath), logMsg)
			if loc := h2RE.FindStringIndex(logText); loc != nil {
				logText = logText[:loc[0]] + entry + logText[loc[0]:]
			} else {
				logText = strings.TrimRight(logText, " \t\r\n") + "\n\n" + entry
			}
			if err := os.WriteFile(logPath, []byte(logText), 0o644); err != nil {
				fmt.Fprintf(stderr, "[ERROR] Write %s: %v\n", logPath, err)
				return 1
			}
			fmt.Fprintf(stdout, "[OK] Prepended update entry to %s (newest first)\n", filepath.Base(logPath))
			if len(logText) > logCapBytes {
				fmt.Fprintf(stdout, "[WARN] %s is %d bytes, over the ~%d-byte cap; rotate older entries to docs/okf-archive/log-YYYY.md (see AGENTS.md section 3)\n",
					filepath.Base(logPath), len(logText), logCapBytes)
			}
		}
	}
	return 0
}

func cmdIndex(bundleDir string, stdout, stderr io.Writer) int {
	indexPath := filepath.Join(bundleDir, "index.md")
	raw, err := os.ReadFile(indexPath)
	if err != nil {
		fmt.Fprintf(stderr, "[ERROR] index.md not found in %s\n", bundleDir)
		return 1
	}
	linked := make(map[string]bool)
	for _, m := range linkRE.FindAllStringSubmatch(string(raw), -1) {
		target := m[2]
		if isExternalOrAnchor(target) {
			continue
		}
		base := filepath.Base(strings.SplitN(target, "#", 2)[0])
		linked[base] = true
	}

	mdFiles, err := listMDFiles(bundleDir)
	if err != nil {
		fmt.Fprintf(stderr, "[ERROR] Read bundle directory: %v\n", err)
		return 1
	}
	var unindexed []string
	peerCount := 0
	for _, f := range mdFiles {
		if f == "index.md" {
			continue
		}
		peerCount++
		if !linked[f] {
			unindexed = append(unindexed, f)
		}
	}
	if len(unindexed) == 0 {
		fmt.Fprintf(stdout, "[OK] All %d peer pages in %s are linked from index.md.\n", peerCount, bundleDir)
		return 0
	}
	fmt.Fprintf(stdout, "[WARN] Unindexed pages not directly linked in index.md: %v\n", unindexed)
	return 1
}
