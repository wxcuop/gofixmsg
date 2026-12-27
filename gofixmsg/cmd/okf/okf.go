// Command okf provides a portable, stdlib-only Open Knowledge Format (OKF v0.2)
// CLI & Skill Bootstrapper for managing the docs/okf/ knowledge graph.
package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	logCapBytes         = 30_000
	agentsSectionMarker = "## Knowledge Graph First (`docs/okf/`)"
)

var (
	requiredKeys = []string{"type", "title", "description", "resource", "tags", "timestamp", "status"}
	linkRE       = regexp.MustCompile(`\[([^\]]+)\]\(([^)]+)\)`)
	headingRE    = regexp.MustCompile(`(?m)^#{1,6}\s+(.+)$`)
	tokenRE      = regexp.MustCompile(`[a-zA-Z0-9_]+`)
	tsLineRE     = regexp.MustCompile(`^timestamp:\s*`)
	h2RE         = regexp.MustCompile(`(?m)^## `)
)

func findRepoRoot() string {
	cwd, err := os.Getwd()
	if err != nil {
		return "."
	}
	dir := cwd
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return cwd
		}
		dir = parent
	}
}

func defaultBundleDir() string {
	root := findRepoRoot()
	candidate := filepath.Join(root, "docs", "okf")
	if info, err := os.Stat(candidate); err == nil && info.IsDir() {
		return candidate
	}
	cwd, err := os.Getwd()
	if err != nil {
		return filepath.Join("docs", "okf")
	}
	return filepath.Join(cwd, "docs", "okf")
}

func nowISO() string {
	return time.Now().UTC().Format("2006-01-02T15:04:05Z")
}

func isExternalOrAnchor(target string) bool {
	return strings.HasPrefix(target, "http://") ||
		strings.HasPrefix(target, "https://") ||
		strings.HasPrefix(target, "mailto:") ||
		strings.HasPrefix(target, "#")
}

func listMDFiles(bundleDir string) ([]string, error) {
	entries, err := os.ReadDir(bundleDir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".md") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

func parsePage(fpath string) (map[string]string, string, string) {
	raw, err := os.ReadFile(fpath)
	if err != nil {
		return nil, "", err.Error()
	}
	text := string(raw)
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return nil, text, "Missing opening '---' YAML frontmatter delimiter"
	}
	endIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			endIdx = i
			break
		}
	}
	if endIdx < 0 {
		return nil, text, "Missing closing '---' YAML frontmatter delimiter"
	}

	meta := make(map[string]string)
	for _, line := range lines[1:endIdx] {
		stripped := strings.TrimSpace(line)
		if stripped == "" || strings.HasPrefix(stripped, "#") {
			continue
		}
		idx := strings.IndexByte(stripped, ':')
		if idx < 0 {
			return nil, text, fmt.Sprintf("Invalid frontmatter line: %s", line)
		}
		key := strings.TrimSpace(stripped[:idx])
		val := strings.TrimSpace(stripped[idx+1:])
		if _, exists := meta[key]; exists {
			return nil, text, fmt.Sprintf("Duplicate frontmatter key: %s", key)
		}
		meta[key] = val
	}

	body := strings.Join(lines[endIdx+1:], "\n")
	return meta, body, ""
}

func bumpTimestamp(text, ts string) (string, int) {
	lines := strings.SplitAfter(text, "\n")
	if len(lines) == 0 || strings.TrimSpace(lines[0]) != "---" {
		return text, 0
	}
	endIdx := -1
	for i := 1; i < len(lines); i++ {
		if strings.TrimSpace(lines[i]) == "---" {
			endIdx = i
			break
		}
	}
	if endIdx < 0 {
		return text, 0
	}
	var out strings.Builder
	found := 0
	for i, line := range lines {
		if i > 0 && i < endIdx && tsLineRE.MatchString(line) {
			found++
			if found == 1 {
				out.WriteString("timestamp: " + ts + "\n")
			}
			continue
		}
		out.WriteString(line)
	}
	return out.String(), found
}

// parseArgs separates flags (which may appear anywhere) from positional args.
func parseArgs(args []string, valueFlags map[string]bool, boolFlags map[string]bool) (map[string]string, map[string]bool, []string, error) {
	vals := make(map[string]string)
	bools := make(map[string]bool)
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" {
			name := strings.TrimLeft(a, "-")
			if eq := strings.IndexByte(name, '='); eq >= 0 {
				k, v := name[:eq], name[eq+1:]
				if valueFlags[k] {
					vals[k] = v
					continue
				}
				return nil, nil, nil, fmt.Errorf("unknown flag: --%s", k)
			}
			if boolFlags[name] {
				bools[name] = true
				continue
			}
			if valueFlags[name] {
				if i+1 >= len(args) {
					return nil, nil, nil, fmt.Errorf("flag --%s requires a value", name)
				}
				i++
				vals[name] = args[i]
				continue
			}
			return nil, nil, nil, fmt.Errorf("unknown flag: %s", a)
		}
		pos = append(pos, a)
	}
	return vals, bools, pos, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	sub := "lint"
	var rest []string
	if len(args) > 0 {
		if args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
			fmt.Fprintln(stdout, `Open Knowledge Format (OKF v0.2) CLI

Subcommands:
  init   [bundle]               Scaffold a new OKF v0.2 knowledge bundle (index.md + log.md)
  setup  [--repo ROOT]          Generate/update .agents/skills/okf-knowledge-graph/SKILL.md and AGENTS.md
  lint   [bundle]               Validate YAML frontmatter, relative links, and graph reachability
  search <query...> [--toc]     Ranked search across OKF concept pages
  status [bundle]               Display bundle health, page counts, and recent updates
  update <page> [--log MSG]     Bump frontmatter ISO-8601 timestamp and optionally prepend to log.md
  index  [bundle]               Check that all peer pages in bundle are linked in index.md
  now                           Print current UTC ISO-8601 timestamp`)
			return 0
		}
		sub = args[0]
		rest = args[1:]
	}

	switch sub {
	case "lint":
		_, _, pos, err := parseArgs(rest, map[string]bool{}, map[string]bool{})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		bdir := defaultBundleDir()
		if len(pos) > 0 {
			bdir = pos[0]
		}
		return cmdLint(bdir, stdout, stderr)
	case "init":
		vals, _, pos, err := parseArgs(rest, map[string]bool{"name": true}, map[string]bool{})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		bdir := defaultBundleDir()
		if len(pos) > 0 {
			bdir = pos[0]
		}
		projName := vals["name"]
		if projName == "" {
			projName = filepath.Base(findRepoRoot())
		}
		return cmdInit(bdir, projName, stdout, stderr)
	case "setup":
		vals, _, _, err := parseArgs(rest, map[string]bool{"repo": true, "bundle-rel": true}, map[string]bool{})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		rroot := vals["repo"]
		if rroot == "" {
			rroot = findRepoRoot()
		}
		brel := vals["bundle-rel"]
		if brel == "" {
			brel = "docs/okf"
		}
		return cmdSetup(rroot, brel, stdout, stderr)
	case "search":
		vals, bools, pos, err := parseArgs(rest, map[string]bool{"bundle": true, "max-results": true}, map[string]bool{"toc": true, "json": true})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		bdir := vals["bundle"]
		if bdir == "" {
			bdir = defaultBundleDir()
		}
		maxRes := 10
		if v := vals["max-results"]; v != "" {
			if n, err := strconv.Atoi(v); err == nil && n > 0 {
				maxRes = n
			}
		}
		return cmdSearch(bdir, strings.Join(pos, " "), bools["toc"], bools["json"], maxRes, stdout, stderr)
	case "status":
		_, _, pos, err := parseArgs(rest, map[string]bool{}, map[string]bool{})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		bdir := defaultBundleDir()
		if len(pos) > 0 {
			bdir = pos[0]
		}
		return cmdStatus(bdir, stdout, stderr)
	case "update":
		vals, _, pos, err := parseArgs(rest, map[string]bool{"log": true, "bundle": true}, map[string]bool{})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		if len(pos) == 0 {
			fmt.Fprintln(stderr, "[ERROR] update requires <page> argument")
			return 1
		}
		bdir := vals["bundle"]
		if bdir == "" {
			bdir = defaultBundleDir()
		}
		return cmdUpdate(bdir, pos[0], vals["log"], stdout, stderr)
	case "index":
		_, _, pos, err := parseArgs(rest, map[string]bool{}, map[string]bool{})
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		bdir := defaultBundleDir()
		if len(pos) > 0 {
			bdir = pos[0]
		}
		return cmdIndex(bdir, stdout, stderr)
	case "now":
		fmt.Fprintln(stdout, nowISO())
		return 0
	default:
		fmt.Fprintf(stderr, "unknown subcommand: %s\n", sub)
		return 1
	}
}
