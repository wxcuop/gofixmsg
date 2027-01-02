package engine_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
)

func TestNewFixEngineFromSettings_SQLiteAndFile(t *testing.T) {
	eng, err := engine.NewFixEngineFromSettings(engine.SessionSettings{
		BeginString:         "FIXT.1.1",
		DefaultApplVerID:    "9",
		SenderCompID:        "CL",
		TargetCompID:        "SV",
		ConnectAddr:         "127.0.0.1:5001",
		HeartbeatInterval:   15,
		EnforceSeqNum:       true,
		MaxSendingTimeDrift: 90 * time.Second,
		StoreType:           "sqlite",
		StorePath:           ":memory:",
	})
	require.NoError(t, err)
	defer eng.Store.Close()
	defer eng.Close()

	require.Equal(t, "FIXT.1.1", eng.BeginString)
	require.Equal(t, "9", eng.DefaultApplVerID)
	require.Equal(t, "CL", eng.SenderCompID)
	require.Equal(t, "SV", eng.TargetCompID)
	require.True(t, eng.EnforceSeqNum)
	require.Equal(t, 90*time.Second, eng.MaxSendingTimeDrift)

	engFile, err := engine.NewFixEngineFromSettings(engine.SessionSettings{
		BeginString:  "FIX.4.4",
		SenderCompID: "CL",
		TargetCompID: "SV",
		StoreType:    "file",
		StorePath:    t.TempDir(),
	})
	require.NoError(t, err)
	defer engFile.Store.Close()
	defer engFile.Close()
}
