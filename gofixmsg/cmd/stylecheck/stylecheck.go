// Command stylecheck is a fast, stdlib-only Go style checker enforcing the
// conventions in docs/coding-style.md (gofmt, import groups, logging, size,
// deprecated calls, and whitespace).
package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	maxFileLines        = 800
	maxFuncLines        = 120
	maxInterfaceMethods = 6
	modulePrefix        = "github.com/wxcuop/gofixmsg"
)

type severity string

const (
	sevError   severity = "error"
	sevWarning severity = "warning"
)

type diagnostic struct {
	file    string
	line    int
	rule    string
	sev     severity
	message string
}

type options struct {
	fix    bool
	strict bool
	quiet  bool
	paths  []string
}

func parseArgs(args []string) (options, bool, error) {
	var opts options
	for _, a := range args {
		switch a {
		case "-h", "--help", "help":
			return opts, true, nil
		case "--fix":
			opts.fix = true
		case "--strict":
			opts.strict = true
		case "--quiet":
			opts.quiet = true
		default:
			if strings.HasPrefix(a, "-") {
				return opts, false, fmt.Errorf("unknown flag: %s", a)
			}
			opts.paths = append(opts.paths, a)
		}
	}
	if len(opts.paths) == 0 {
		opts.paths = []string{"."}
	}
	return opts, false, nil
}

func run(args []string, stdout, stderr io.Writer) int {
	opts, showHelp, err := parseArgs(args)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if showHelp {
		fmt.Fprintln(stdout, `Usage: stylecheck [--fix] [--strict] [--quiet] [paths...]

Rules:
  SYN001 [error]   Go syntax/parse error
  SIZ001 [error]   File exceeds 800 lines
  FMT001 [warning] File differs from gofmt (auto-fixed by --fix)
  WS001  [warning] Trailing whitespace or missing EOF newline (auto-fixed by --fix)
  IMP001 [warning] Import groups out of order (stdlib / external / internal)
  LOG001 [warning] fmt.Print* in library package (use log/slog)
  LOG002 [warning] nil context passed to slog.*Context
  DEP001 [warning] Deprecated rand.Seed call
  SIZ002 [warning] Function body exceeds 120 lines
  ISP001 [warning] Interface exceeds 6 methods (consider splitting)
  DIP001 [warning] Direct config.GetManager() call in library package`)
		return 0
	}

	files, err := collectGoFiles(opts.paths)
	if err != nil {
		fmt.Fprintf(stderr, "stylecheck: %v\n", err)
		return 1
	}

	var diags []diagnostic
	fixedCount := 0
	for _, f := range files {
		fileDiags, fixed := checkFile(f, opts.fix)
		if fixed {
			fixedCount++
		}
		diags = append(diags, fileDiags...)
	}

	errCount, warnCount := 0, 0
	for _, d := range diags {
		if d.sev == sevError {
			errCount++
		} else {
			warnCount++
		}
		fmt.Fprintf(stdout, "%s:%d: %s [%s] %s\n", d.file, d.line, d.rule, d.sev, d.message)
	}

	failed := errCount > 0 || (opts.strict && warnCount > 0)
	if !opts.quiet {
		fmt.Fprintln(stdout, "======================================================================")
		fmt.Fprintf(stdout, "STYLECHECK: %d file(s) checked, %d error(s), %d warning(s)", len(files), errCount, warnCount)
		if fixedCount > 0 {
			fmt.Fprintf(stdout, ", %d fixed", fixedCount)
		}
		fmt.Fprintln(stdout)
		if failed {
			fmt.Fprintln(stdout, "[FAIL] Style check failed")
		} else {
			fmt.Fprintln(stdout, "[PASS] Style check passed")
		}
		fmt.Fprintln(stdout, "======================================================================")
	}

	if failed {
		return 1
	}
	return 0
}

func collectGoFiles(roots []string) ([]string, error) {
	seen := make(map[string]bool)
	var files []string
	for _, root := range roots {
		info, err := os.Stat(root)
		if err != nil {
			return nil, err
		}
		if !info.IsDir() {
			if strings.HasSuffix(root, ".go") && !seen[root] {
				seen[root] = true
				files = append(files, filepath.Clean(root))
			}
			continue
		}
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				name := d.Name()
				if name == ".git" || name == "vendor" || name == "zz_archive" || name == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(path, ".go") && !seen[path] {
				seen[path] = true
				files = append(files, filepath.Clean(path))
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(files)
	return files, nil
}

func checkFile(path string, fix bool) ([]diagnostic, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return []diagnostic{{file: path, line: 1, rule: "SYN001", sev: sevError, message: err.Error()}}, false
	}

	fixed := false
	if fix {
		cleaned := fixWhitespace(raw)
		if formatted, fmtErr := format.Source(cleaned); fmtErr == nil {
			if !bytes.Equal(raw, formatted) {
				if writeErr := os.WriteFile(path, formatted, 0o644); writeErr == nil {
					raw = formatted
					fixed = true
				}
			}
		} else if !bytes.Equal(raw, cleaned) {
			if writeErr := os.WriteFile(path, cleaned, 0o644); writeErr == nil {
				raw = cleaned
				fixed = true
			}
		}
	}

	var diags []diagnostic
	fset := token.NewFileSet()
	fileAST, parseErr := parser.ParseFile(fset, path, raw, parser.ParseComments)
	if parseErr != nil {
		diags = append(diags, diagnostic{file: path, line: 1, rule: "SYN001", sev: sevError, message: parseErr.Error()})
		return diags, fixed
	}

	// FMT001: gofmt check
	if formatted, fmtErr := format.Source(raw); fmtErr == nil && !bytes.Equal(raw, formatted) {
		diags = append(diags, diagnostic{file: path, line: 1, rule: "FMT001", sev: sevWarning, message: "file is not gofmt-formatted (run with --fix)"})
	}

	// WS001: trailing whitespace and EOF newline
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	if len(raw) > 0 && raw[len(raw)-1] != '\n' {
		diags = append(diags, diagnostic{file: path, line: len(lines), rule: "WS001", sev: sevWarning, message: "missing trailing newline at EOF"})
	}
	for i, l := range lines {
		if len(l) > 0 && (l[len(l)-1] == ' ' || l[len(l)-1] == '\t') {
			diags = append(diags, diagnostic{file: path, line: i + 1, rule: "WS001", sev: sevWarning, message: "trailing whitespace"})
			break
		}
	}

	// SIZ001: file line count
	lineCount := len(lines)
	if len(raw) > 0 && raw[len(raw)-1] == '\n' {
		lineCount--
	}
	if lineCount > maxFileLines {
		diags = append(diags, diagnostic{
			file: path, line: maxFileLines + 1, rule: "SIZ001", sev: sevError,
			message: fmt.Sprintf("file has %d lines (limit %d)", lineCount, maxFileLines),
		})
	}

	// IMP001: import group ordering
	diags = append(diags, checkImports(fset, fileAST, path)...)
	diags = append(diags, checkAST(fset, fileAST, path)...)

	return diags, fixed
}

func checkAST(fset *token.FileSet, fileAST *ast.File, path string) []diagnostic {
	var diags []diagnostic
	isLib := isLibraryFile(path)
	isConfigPkg := strings.Contains(filepath.ToSlash(path), "config/") || strings.HasPrefix(filepath.ToSlash(path), "config/")
	ast.Inspect(fileAST, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.TypeSpec:
			if isLib {
				if iface, ok := node.Type.(*ast.InterfaceType); ok && iface.Methods != nil {
					methods := 0
					for _, field := range iface.Methods.List {
						if len(field.Names) > 0 {
							methods += len(field.Names)
						}
					}
					if methods > maxInterfaceMethods {
						diags = append(diags, diagnostic{
							file: path, line: fset.Position(node.Pos()).Line, rule: "ISP001", sev: sevWarning,
							message: fmt.Sprintf("interface %s has %d methods (soft limit %d; consider splitting)", node.Name.Name, methods, maxInterfaceMethods),
						})
					}
				}
			}
		case *ast.FuncDecl:
			if node.Body != nil {
				start := fset.Position(node.Body.Lbrace).Line
				end := fset.Position(node.Body.Rbrace).Line
				if end-start+1 > maxFuncLines {
					diags = append(diags, diagnostic{
						file: path, line: start, rule: "SIZ002", sev: sevWarning,
						message: fmt.Sprintf("function %s has %d lines (soft limit %d)", node.Name.Name, end-start+1, maxFuncLines),
					})
				}
			}
		case *ast.CallExpr:
			sel, ok := node.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			line := fset.Position(sel.Pos()).Line
			if sel.Sel.Name == "InfoContext" || sel.Sel.Name == "DebugContext" || sel.Sel.Name == "WarnContext" || sel.Sel.Name == "ErrorContext" {
				if len(node.Args) > 0 {
					if arg0, ok := node.Args[0].(*ast.Ident); ok && arg0.Name == "nil" {
						diags = append(diags, diagnostic{
							file: path, line: line, rule: "LOG002", sev: sevWarning,
							message: fmt.Sprintf("nil context passed to %s", sel.Sel.Name),
						})
					}
				}
			}
			ident, ok := sel.X.(*ast.Ident)
			if !ok {
				return true
			}
			if isLib && ident.Name == "fmt" && (sel.Sel.Name == "Print" || sel.Sel.Name == "Printf" || sel.Sel.Name == "Println") {
				diags = append(diags, diagnostic{
					file: path, line: line, rule: "LOG001", sev: sevWarning,
					message: fmt.Sprintf("fmt.%s in library package (use log/slog)", sel.Sel.Name),
				})
			}
			if ident.Name == "rand" && sel.Sel.Name == "Seed" {
				diags = append(diags, diagnostic{
					file: path, line: line, rule: "DEP001", sev: sevWarning,
					message: "rand.Seed is deprecated since Go 1.20",
				})
			}
			if isLib && !isConfigPkg && ident.Name == "config" && sel.Sel.Name == "GetManager" {
				diags = append(diags, diagnostic{
					file: path, line: line, rule: "DIP001", sev: sevWarning,
					message: "direct config.GetManager() call in library package (inject config instead)",
				})
			}
		}
		return true
	})
	return diags
}

func fixWhitespace(raw []byte) []byte {
	s := strings.ReplaceAll(string(raw), "\r\n", "\n")
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimRight(l, " \t")
	}
	out := strings.Join(lines, "\n")
	if len(out) > 0 && !strings.HasSuffix(out, "\n") {
		out += "\n"
	}
	return []byte(out)
}

func importGroup(impPath string) int {
	p := strings.Trim(impPath, `"`)
	if strings.HasPrefix(p, modulePrefix) {
		return 2 // internal
	}
	firstSeg := p
	if idx := strings.IndexByte(p, '/'); idx >= 0 {
		firstSeg = p[:idx]
	}
	if strings.ContainsRune(firstSeg, '.') {
		return 1 // external
	}
	return 0 // stdlib
}

func checkImports(fset *token.FileSet, f *ast.File, path string) []diagnostic {
	var diags []diagnostic
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.IMPORT {
			continue
		}
		maxGroup := -1
		for _, spec := range gen.Specs {
			imp, ok := spec.(*ast.ImportSpec)
			if !ok {
				continue
			}
			g := importGroup(imp.Path.Value)
			if g < maxGroup {
				diags = append(diags, diagnostic{
					file: path, line: fset.Position(imp.Pos()).Line, rule: "IMP001", sev: sevWarning,
					message: fmt.Sprintf("import %s out of group order (expected stdlib -> external -> internal)", imp.Path.Value),
				})
				break
			}
			maxGroup = g
		}
	}
	return diags
}

func isLibraryFile(path string) bool {
	if strings.HasSuffix(path, "_test.go") {
		return false
	}
	slashed := filepath.ToSlash(path)
	if strings.HasPrefix(slashed, "cmd/") || strings.Contains(slashed, "/cmd/") ||
		strings.HasPrefix(slashed, "examples/") || strings.Contains(slashed, "/examples/") {
		return false
	}
	return true
}
