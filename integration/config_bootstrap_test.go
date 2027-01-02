package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/config"
	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
)

func TestConfigBootstrap_MultiSessionINI(t *testing.T) {
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	require.NoError(t, mse.Start())
	defer mse.Stop()

	addr := mse.Acceptor.AddrString()
	iniContent := fmt.Sprintf(`
[DEFAULT]
BeginString=FIX.4.4
HeartBtInt=30
ValidateSequenceNumbers=Y

[SESSION]
ConnectionType=acceptor
SenderCompID=SV
TargetCompID=CL1

[SESSION]
ConnectionType=initiator
SenderCompID=CL1
TargetCompID=SV
connect_addr=%s
`, addr)

	cfgPath := filepath.Join(t.TempDir(), "fix.ini")
	require.NoError(t, os.WriteFile(cfgPath, []byte(iniContent), 0600))

	cfgs, err := config.LoadSessions(cfgPath)
	require.NoError(t, err)
	require.Len(t, cfgs, 2)

	toSettings := func(c config.SessionConfig) engine.SessionSettings {
		return engine.SessionSettings{
			BeginString:       c.BeginString,
			SenderCompID:      c.SenderCompID,
			TargetCompID:      c.TargetCompID,
			ConnectAddr:       c.ConnectAddr,
			HeartbeatInterval: c.HeartbeatInterval,
			EnforceSeqNum:     c.EnforceSeqNum,
		}
	}

	mse.RegisterSessionSettings(toSettings(cfgs[0]))

	initEng, err := engine.NewFixEngineFromSettings(toSettings(cfgs[1]))
	require.NoError(t, err)
	defer initEng.Store.Close()
	defer initEng.Close()

	require.NoError(t, initEng.Connect())
	require.NoError(t, initEng.SendMessage(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:    "A",
		fixmsg.TagHeartBtInt: "30",
	})))

	require.Eventually(t, func() bool {
		_, ok := mse.GetSession("FIX.4.4:SV:CL1")
		return ok
	}, 2*time.Second, 20*time.Millisecond)
}
