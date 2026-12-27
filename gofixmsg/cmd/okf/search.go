package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type tocRow struct {
	File        string `json:"file"`
	Type        string `json:"type"`
	Title       string `json:"title"`
	Resource    string `json:"resource"`
	Tags        string `json:"tags"`
	Description string `json:"description"`
}

type searchResult struct {
	File         string   `json:"file"`
	Title        string   `json:"title"`
	Type         string   `json:"type"`
	Score        int      `json:"score"`
	MatchedTerms []string `json:"matched_terms"`
	Description  string   `json:"description"`
	Snippet      string   `json:"snippet"`
}

func cmdSearch(bundleDir, query string, toc, asJSON bool, maxResults int, stdout, stderr io.Writer) int {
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

	if toc {
		return printTOC(bundleDir, mdFiles, asJSON, stdout)
	}

	rawTerms := tokenRE.FindAllString(query, -1)
	terms := make([]string, 0, len(rawTerms))
	for _, t := range rawTerms {
		if t != "" {
			terms = append(terms, strings.ToLower(t))
		}
	}
	if len(terms) == 0 {
		fmt.Fprintln(stderr, "[ERROR] Empty search query. Provide search terms or use --toc.")
		return 1
	}

	var results []searchResult
	for _, fname := range mdFiles {
		if r, ok := scoreFile(bundleDir, fname, terms); ok {
			results = append(results, r)
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].File < results[j].File
	})
	if maxResults > 0 && len(results) > maxResults {
		results = results[:maxResults]
	}

	if asJSON {
		b, _ := json.MarshalIndent(results, "", "  ")
		fmt.Fprintln(stdout, string(b))
		return 0
	}
	if len(results) == 0 {
		fmt.Fprintf(stdout, "No OKF pages matched query: '%s'\n", query)
		return 0
	}

	fmt.Fprintf(stdout, "OKF Search Results for '%s' (%d match(es)):\n\n", query, len(results))
	for i, r := range results {
		fmt.Fprintf(stdout, "%d. %s [score=%d, type=%s] — %s\n", i+1, r.File, r.Score, r.Type, r.Title)
		fmt.Fprintf(stdout, "   Description: %s\n", r.Description)
		if r.Snippet != "" && r.Snippet != r.Description {
			fmt.Fprintf(stdout, "   Snippet    : %s\n", r.Snippet)
		}
	}
	return 0
}

func printTOC(bundleDir string, mdFiles []string, asJSON bool, stdout io.Writer) int {
	rows := make([]tocRow, 0, len(mdFiles))
	for _, fname := range mdFiles {
		meta, _, _ := parsePage(filepath.Join(bundleDir, fname))
		if meta == nil {
			meta = map[string]string{}
		}
		t := meta["type"]
		if t == "" {
			t = "Unknown"
		}
		title := meta["title"]
		if title == "" {
			title = strings.TrimSuffix(fname, ".md")
		}
		tags := meta["tags"]
		if tags == "" {
			tags = "[]"
		}
		rows = append(rows, tocRow{
			File: fname, Type: t, Title: title,
			Resource: meta["resource"], Tags: tags, Description: meta["description"],
		})
	}
	if asJSON {
		b, _ := json.MarshalIndent(rows, "", "  ")
		fmt.Fprintln(stdout, string(b))
		return 0
	}
	fmt.Fprintf(stdout, "OKF Table of Contents (%s):\n\n", bundleDir)
	for _, r := range rows {
		fmt.Fprintf(stdout, "- [%s] (%s) %s\n", r.File, r.Type, r.Title)
		fmt.Fprintf(stdout, "    Resource : %s | Tags: %s\n", r.Resource, r.Tags)
		fmt.Fprintf(stdout, "    Summary  : %s\n", r.Description)
	}
	return 0
}

func scoreFile(bundleDir, fname string, terms []string) (searchResult, bool) {
	meta, body, _ := parsePage(filepath.Join(bundleDir, fname))
	if meta == nil {
		meta = map[string]string{}
	}
	status := meta["status"]
	if status == "" {
		status = "active"
	}
	if strings.ToLower(status) == "archived" {
		return searchResult{}, false
	}

	title := strings.ToLower(meta["title"])
	stem := strings.ToLower(strings.TrimSuffix(fname, ".md"))
	tags := strings.ToLower(meta["tags"])
	resource := strings.ToLower(meta["resource"])
	desc := strings.ToLower(meta["description"])
	var hdParts []string
	for _, m := range headingRE.FindAllStringSubmatch(body, -1) {
		hdParts = append(hdParts, m[1])
	}
	headings := strings.ToLower(strings.Join(hdParts, " "))
	bodyLower := strings.ToLower(body)

	score := 0
	var matchedTerms []string
	for _, term := range terms {
		termScore := 0
		if strings.Contains(title, term) || strings.Contains(stem, term) {
			termScore += 5
		}
		if strings.Contains(tags, term) || strings.Contains(resource, term) {
			termScore += 4
		}
		if strings.Contains(desc, term) {
			termScore += 3
		}
		if strings.Contains(headings, term) {
			termScore += 2
		}
		hits := strings.Count(bodyLower, term)
		if hits > 0 {
			if hits > 5 {
				hits = 5
			}
			termScore += hits
		}
		if termScore > 0 {
			matchedTerms = append(matchedTerms, term)
			score += termScore
		}
	}
	if score == 0 {
		return searchResult{}, false
	}

	snippet := meta["description"]
	for _, line := range strings.Split(body, "\n") {
		sline := strings.TrimSpace(line)
		if sline == "" || strings.HasPrefix(sline, "#") {
			continue
		}
		lower := strings.ToLower(sline)
		matched := false
		for _, t := range terms {
			if strings.Contains(lower, t) {
				matched = true
				break
			}
		}
		if matched {
			if len(sline) > 140 {
				snippet = sline[:140]
			} else {
				snippet = sline
			}
			break
		}
	}
	rTitle := meta["title"]
	if rTitle == "" {
		rTitle = fname
	}
	return searchResult{
		File: "docs/okf/" + fname, Title: rTitle, Type: meta["type"],
		Score: score, MatchedTerms: matchedTerms, Description: meta["description"], Snippet: snippet,
	}, true
}
