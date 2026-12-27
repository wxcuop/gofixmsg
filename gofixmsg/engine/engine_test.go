package engine_test

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/store"
)

func TestEngineConnect(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	addr := ln.Addr().String()
	// accept in background
	go func() {
		c, _ := ln.Accept()
		defer c.Close()
		// wait a bit
		time.Sleep(10 * time.Millisecond)
	}()
	init := network.NewInitiator(addr)
	e := engine.NewFixEngine(init)
	require.NoError(t, e.Connect())
	defer e.Close()
}

func TestEngineSendMessagePersistsToStore(t *testing.T) {
	local, peer := net.Pipe()
	defer local.Close()
	defer peer.Close()

	go func() {
		buf := make([]byte, 4096)
		_, _ = peer.Read(buf)
	}()

	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()

	e := engine.NewFixEngine(nil)
	e.SenderCompID = "CL"
	e.TargetCompID = "SV"
	e.Conn = local
	e.Store = st

	m := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "D",
		fixmsg.TagMsgSeqNum:   "7",
	})
	require.NoError(t, e.SendMessage(m))

	got, err := st.GetMessage("FIX.4.4", "CL", "SV", 7)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, "D", got.MsgType)
	require.Contains(t, string(got.Body), "34=7\x01")
}
