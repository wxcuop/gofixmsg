package main

import (
	"go/parser"
	"go/token"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/fixmsg/spec"
)

func TestFixgen_GeneratesValidGo(t *testing.T) {
	xmlSpec := []byte(`
<fix type="FIX" major="4" minor="4">
  <messages>
    <message name="NewOrderSingle" msgtype="D" msgcat="app">
      <field name="ClOrdID" required="Y"/>
      <field name="Symbol" required="Y"/>
      <field name="Side" required="Y"/>
    </message>
  </messages>
  <fields>
    <field number="11" name="ClOrdID" type="STRING"/>
    <field number="54" name="Side" type="CHAR"/>
    <field number="55" name="Symbol" type="STRING"/>
  </fields>
</fix>`)
	s, err := spec.LoadBytes(xmlSpec)
	require.NoError(t, err)

	outDir := t.TempDir()
	require.NoError(t, generate(s, "fix44gen", outDir, nil))

	fset := token.NewFileSet()
	_, err = parser.ParseFile(fset, filepath.Join(outDir, "enums.go"), nil, parser.ParseComments)
	require.NoError(t, err)
	_, err = parser.ParseFile(fset, filepath.Join(outDir, "messages.go"), nil, parser.ParseComments)
	require.NoError(t, err)
}
