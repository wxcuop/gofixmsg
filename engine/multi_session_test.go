package engine_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/network"
)

// TestMultiSessionEngine_Creation verifies the multi-session engine can be created.
func TestMultiSessionEngine_Creation(t *testing.T) {
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	require.NotNil(t, mse)
	require.NotNil(t, mse.Acceptor)
	require.Equal(t, 0, mse.SessionCount())
}

// TestMultiSessionEngine_Start verifies acceptor can start and stop.
func TestMultiSessionEngine_Start(t *testing.T) {
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	require.NoError(t, mse.Start())

	addr := mse.Acceptor.AddrString()
	require.NotEmpty(t, addr)

	require.NoError(t, mse.Stop())
}

// TestMultiSessionEngine_GetSession verifies session retrieval works for non-existent sessions.
func TestMultiSessionEngine_GetSession(t *testing.T) {
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	require.NoError(t, mse.Start())
	defer mse.Stop()

	// Non-existent session
	sess, exists := mse.GetSession("nonexistent")
	require.False(t, exists)
	require.Nil(t, sess)
}

// TestMultiSessionEngine_SessionIDs verifies session ID listing.
func TestMultiSessionEngine_SessionIDs(t *testing.T) {
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	require.NoError(t, mse.Start())
	defer mse.Stop()

	// No sessions initially
	ids := mse.SessionIDs()
	require.Empty(t, ids)
}

func TestMultiSessionEngine_ClientConnectAndSessionStaysAlive(t *testing.T) {
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	require.NoError(t, mse.Start())

	init := network.NewInitiator(mse.Acceptor.AddrString())
	conn, err := init.Connect()
	require.NoError(t, err)
	defer conn.Close()

	logon := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagMsgType:      "A",
		fixmsg.TagSenderCompID: "CL",
		fixmsg.TagTargetCompID: "SV",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagSendingTime:  time.Now().UTC().Format("20060102-15:04:05.000"),
	})
	wire, err := logon.ToWire()
	require.NoError(t, err)
	require.NoError(t, conn.Send(wire))

	require.Eventually(t, func() bool {
		return mse.SessionCount() == 1
	}, 2*time.Second, 20*time.Millisecond)

	// Connection must remain open while idle (not closed immediately by Acceptor)
	time.Sleep(50 * time.Millisecond)
	require.Equal(t, 1, mse.SessionCount())

	require.NoError(t, mse.Stop())
	require.Equal(t, 0, mse.SessionCount())
}

func TestMultiSessionEngine_RekeysOnLogon(t *testing.T) {
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	require.NoError(t, mse.Start())

	init := network.NewInitiator(mse.Acceptor.AddrString())
	conn, err := init.Connect()
	require.NoError(t, err)
	defer conn.Close()

	logon := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagMsgType:      "A",
		fixmsg.TagSenderCompID: "CL",
		fixmsg.TagTargetCompID: "SV",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagSendingTime:  time.Now().UTC().Format("20060102-15:04:05.000"),
	})
	wire, err := logon.ToWire()
	require.NoError(t, err)
	require.NoError(t, conn.Send(wire))

	require.Eventually(t, func() bool {
		_, ok := mse.GetSession("FIX.4.4:SV:CL")
		return ok
	}, 2*time.Second, 20*time.Millisecond)

	ids := mse.SessionIDs()
	require.Equal(t, []string{"FIX.4.4:SV:CL"}, ids)

	require.NoError(t, mse.Stop())
	require.Equal(t, 0, mse.SessionCount())
}
