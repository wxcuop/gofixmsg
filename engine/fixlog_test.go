package engine_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
)

func TestFileMessageLog(t *testing.T) {
	dir := t.TempDir()
	l, err := engine.NewFileMessageLog(dir, "test_")
	require.NoError(t, err)

	l.OnOutgoing([]byte("8=FIX.4.4\x0135=A\x01"))
	l.OnIncoming([]byte("8=FIX.4.4\x0135=0\x01"))
	l.OnEvent("logon completed")
	require.NoError(t, l.Close())

	msgBytes, err := os.ReadFile(filepath.Join(dir, "test_messages.log"))
	require.NoError(t, err)
	require.Contains(t, string(msgBytes), "OUT 8=FIX.4.4")
	require.Contains(t, string(msgBytes), "IN  8=FIX.4.4")

	evtBytes, err := os.ReadFile(filepath.Join(dir, "test_event.log"))
	require.NoError(t, err)
	require.Contains(t, string(evtBytes), "logon completed")
}
