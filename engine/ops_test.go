package engine_test

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/engine/session"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

func TestAtomicMetrics_Counters(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	go func() {
		buf := make([]byte, 4096)
		for {
			if _, err := c2.Read(buf); err != nil {
				return
			}
		}
	}()

	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()

	m := &engine.AtomicMetrics{}
	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "CL"
	eng.TargetCompID = "SV"
	eng.SetMetrics(m)
	eng.SetEnforceSeqNum(true)
	eng.SetupComponents(state.NewStateMachine(), st)
	eng.SetSpec(&spec.FixSpec{})
	eng.Conn = c1

	// Outbound message
	require.NoError(t, eng.SendMessage(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "0",
	})))

	// Inbound gap (seq 5 when expecting 1) -> ResendRequests++
	_ = eng.HandleIncoming(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagBodyLength:   "10",
		fixmsg.TagMsgType:      "0",
		fixmsg.TagSenderCompID: "SV",
		fixmsg.TagTargetCompID: "CL",
		fixmsg.TagMsgSeqNum:    "5",
		fixmsg.TagSendingTime:  time.Now().UTC().Format("20060102-15:04:05.000"),
		fixmsg.TagCheckSum:     "000",
	}))

	// Inbound invalid message (seq 1, missing 52) -> Rejects++
	_ = eng.HandleIncoming(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagBodyLength:   "10",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "SV",
		fixmsg.TagTargetCompID: "CL",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagCheckSum:     "000",
	}))

	snap := m.Snapshot()
	require.GreaterOrEqual(t, snap.MessagesSent, int64(3))
	require.Equal(t, int64(2), snap.MessagesReceived)
	require.Equal(t, int64(1), snap.ResendRequests)
	require.Equal(t, int64(1), snap.Rejects)
}

func TestFixEngine_GracefulLogout(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()

	acc := engine.NewFixEngine(nil)
	acc.AcceptorMode = true
	acc.SenderCompID = "SV"
	acc.TargetCompID = "CL"
	acc.SetupComponents(state.NewStateMachine(), nil)
	defer acc.Close()

	go func() {
		c, aerr := ln.Accept()
		if aerr != nil {
			return
		}
		acc.Conn = c
		s := session.NewSession(c, acc.Proc)
		if attachErr := acc.AttachSession(s); attachErr != nil {
			_ = c.Close()
		}
	}()

	init := engine.NewFixEngine(network.NewInitiator(ln.Addr().String()))
	init.SenderCompID = "CL"
	init.TargetCompID = "SV"
	sm := state.NewStateMachine()
	init.SetupComponents(sm, nil)
	require.NoError(t, init.Connect())
	_, _ = sm.OnEvent(state.EventConnect)
	_, _ = sm.OnEvent(state.EventConnected)
	_, _ = sm.OnEvent(state.EventLogonReceived)

	start := time.Now()
	require.NoError(t, init.Logout(time.Second))
	require.Less(t, time.Since(start), 500*time.Millisecond)
	require.Equal(t, state.StateDisconnected, sm.State())
}
