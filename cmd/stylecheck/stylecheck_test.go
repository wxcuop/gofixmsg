package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func runStylecheck(args ...string) (int, string, string) {
	var out, errBuf bytes.Buffer
	rc := run(args, &out, &errBuf)
	return rc, out.String(), errBuf.String()
}

func TestCleanFilePassesStrict(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "clean.go")
	src := `package clean

import "fmt"

func Greet() string {
	return fmt.Sprintf("hello")
}
`
	require.NoError(t, os.WriteFile(f, []byte(src), 0o644))

	rc, out, errOut := runStylecheck("--strict", dir)
	require.Equal(t, 0, rc, out+errOut)
	require.Contains(t, out, "[PASS]")
}

func TestRulesAndFix(t *testing.T) {
	dir := t.TempDir()
	libFile := filepath.Join(dir, "bad.go")
	// Triggers FMT001, WS001, IMP001, LOG001, LOG002, DEP001
	badSrc := "package bad\n\nimport (\n\t\"github.com/wxcuop/gofixmsg/fixmsg\"\n\t\"fmt\"\n\t\"log/slog\"\n\t\"math/rand\"\n)\n\nfunc Do() {\n\tfmt.Println(\"hi\")   \n\trand.Seed(1)\n\tslog.InfoContext(nil, \"x\")\n\t_ = fixmsg.TagMsgType\n}"
	require.NoError(t, os.WriteFile(libFile, []byte(badSrc), 0o644))

	rc, out, _ := runStylecheck("--strict", libFile)
	require.NotEqual(t, 0, rc)
	require.Contains(t, out, "FMT001")
	require.Contains(t, out, "WS001")
	require.Contains(t, out, "IMP001")
	require.Contains(t, out, "LOG001")
	require.Contains(t, out, "LOG002")
	require.Contains(t, out, "DEP001")

	// --fix should repair FMT001 and WS001
	rc, out, errOut := runStylecheck("--fix", libFile)
	require.Equal(t, 0, rc, out+errOut)
	require.NotContains(t, out, "FMT001")
	require.NotContains(t, out, "WS001")
}

func TestLog001SkippedInCmdAndTests(t *testing.T) {
	dir := t.TempDir()
	cmdDir := filepath.Join(dir, "cmd", "demo")
	require.NoError(t, os.MkdirAll(cmdDir, 0o755))

	cmdFile := filepath.Join(cmdDir, "main.go")
	src := `package main

import "fmt"

func main() {
	fmt.Println("ok")
}
`
	require.NoError(t, os.WriteFile(cmdFile, []byte(src), 0o644))

	testFile := filepath.Join(dir, "foo_test.go")
	testSrc := `package foo

import "fmt"

func helper() {
	fmt.Println("ok")
}
`
	require.NoError(t, os.WriteFile(testFile, []byte(testSrc), 0o644))

	rc, out, errOut := runStylecheck("--strict", dir)
	require.Equal(t, 0, rc, out+errOut)
	require.NotContains(t, out, "LOG001")
}

func TestSizeRules(t *testing.T) {
	dir := t.TempDir()
	bigFile := filepath.Join(dir, "big.go")
	var sb strings.Builder
	sb.WriteString("package big\n\nfunc Huge() {\n")
	for i := 0; i < 125; i++ {
		sb.WriteString("\t_ = 1\n")
	}
	sb.WriteString("}\n")
	for i := 0; i < 680; i++ {
		sb.WriteString("// pad\n")
	}
	require.NoError(t, os.WriteFile(bigFile, []byte(sb.String()), 0o644))

	rc, out, _ := runStylecheck(bigFile)
	require.NotEqual(t, 0, rc)
	require.Contains(t, out, "SIZ001 [error]")
	require.Contains(t, out, "SIZ002 [warning]")
}

func TestSolidProxyRules(t *testing.T) {
	dir := t.TempDir()
	libFile := filepath.Join(dir, "solid.go")
	src := `package solid

import "github.com/wxcuop/gofixmsg/config"

type Small interface {
	A()
	B()
	C()
	D()
	E()
	F()
}

type TooBig interface {
	A()
	B()
	C()
	D()
	E()
	F()
	G()
}

func UseGlobal() {
	_ = config.GetManager()
}
`
	require.NoError(t, os.WriteFile(libFile, []byte(src), 0o644))

	rc, out, _ := runStylecheck("--strict", libFile)
	require.NotEqual(t, 0, rc)
	require.Contains(t, out, "ISP001 [warning]")
	require.Contains(t, out, "TooBig")
	require.NotContains(t, out, "Small")
	require.Contains(t, out, "DIP001 [warning]")
}
