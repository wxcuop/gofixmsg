package config_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/config"
)

func TestLoadSessions_QuickFIXAndSnakeCase(t *testing.T) {
	iniData := `
[DEFAULT]
ConnectionType=initiator
BeginString=FIX.4.4
HeartBtInt=20
ValidateSequenceNumbers=Y
MaxLatency=120

[SESSION]
SenderCompID=CL1
TargetCompID=SV
SocketConnectHost=127.0.0.1
SocketConnectPort=5001
FileStorePath=/tmp/fix-cl1

[SESSION]
SenderCompID=CL2
TargetCompID=SV
connect_addr=127.0.0.1:5002
heartbeat_interval=45
store_type=sqlite
store_path=:memory:
`
	dir := t.TempDir()
	path := filepath.Join(dir, "sessions.ini")
	require.NoError(t, os.WriteFile(path, []byte(iniData), 0600))

	sessions, err := config.LoadSessions(path)
	require.NoError(t, err)
	require.Len(t, sessions, 2)

	require.Equal(t, "initiator", sessions[0].ConnectionType)
	require.Equal(t, "FIX.4.4", sessions[0].BeginString)
	require.Equal(t, "CL1", sessions[0].SenderCompID)
	require.Equal(t, "SV", sessions[0].TargetCompID)
	require.Equal(t, "127.0.0.1:5001", sessions[0].ConnectAddr)
	require.Equal(t, 20, sessions[0].HeartbeatInterval)
	require.True(t, sessions[0].EnforceSeqNum)
	require.Equal(t, 120*time.Second, sessions[0].MaxSendingTimeDrift)
	require.Equal(t, "file", sessions[0].StoreType)
	require.Equal(t, "/tmp/fix-cl1", sessions[0].StorePath)

	require.Equal(t, "CL2", sessions[1].SenderCompID)
	require.Equal(t, "127.0.0.1:5002", sessions[1].ConnectAddr)
	require.Equal(t, 45, sessions[1].HeartbeatInterval)
	require.Equal(t, "sqlite", sessions[1].StoreType)
}

func TestLoadSessions_Errors(t *testing.T) {
	_, err := config.LoadSessions(filepath.Join(t.TempDir(), "missing.ini"))
	require.Error(t, err)

	_, err = config.LoadSessionsBytes([]byte("[DEFAULT]\nHeartBtInt=30\n"))
	require.Error(t, err)

	_, err = config.LoadSessionsBytes([]byte("[SESSION]\nBeginString=FIX.4.4\nSenderCompID=CL\n"))
	require.Error(t, err)

	_, err = config.LoadSessionsBytes([]byte("[SESSION]\nBeginString=FIX.4.4\nSenderCompID=CL\nTargetCompID=SV\nHeartBtInt=bad\n"))
	require.Error(t, err)
}
