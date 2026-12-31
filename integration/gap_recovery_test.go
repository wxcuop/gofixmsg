package integration

import (
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/engine/session"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

type gapTestApp struct {
	engine.NoOpApplication
	mu   sync.Mutex
	msgs []*fixmsg.FixMessage
}

func (a *gapTestApp) OnMessage(msg *fixmsg.FixMessage, _ string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.msgs = append(a.msgs, msg)
}

func (a *gapTestApp) snapshot() []*fixmsg.FixMessage {
	a.mu.Lock()
	defer a.mu.Unlock()
	out := make([]*fixmsg.FixMessage, len(a.msgs))
	copy(out, a.msgs)
	return out
}

func TestGapRecovery_EndToEnd(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()

	accStore := store.NewSQLiteStore()
	require.NoError(t, accStore.Init(":memory:"))
	defer accStore.Close()

	accApp := &gapTestApp{}
	acc := engine.NewFixEngine(nil)
	acc.AcceptorMode = true
	acc.SetEnforceSeqNum(true)
	acc.SenderCompID = "SV"
	acc.TargetCompID = "CL"
	acc.SetApplication(accApp)
	acc.SetupComponents(state.NewStateMachine(), accStore)
	acc.Proc.Register("D", func(m *fixmsg.FixMessage) error { return nil })
	defer acc.Close()

	accReady := make(chan struct{})
	go func() {
		c, aerr := ln.Accept()
		if aerr != nil {
			return
		}
		acc.Conn = c
		s := session.NewSession(c, acc.Proc)
		if attachErr := acc.AttachSession(s); attachErr != nil {
			_ = c.Close()
			return
		}
		close(accReady)
	}()

	initStore := store.NewSQLiteStore()
	require.NoError(t, initStore.Init(":memory:"))
	defer initStore.Close()

	init := engine.NewFixEngine(network.NewInitiator(ln.Addr().String()))
	init.SetEnforceSeqNum(true)
	init.SenderCompID = "CL"
	init.TargetCompID = "SV"
	init.SetupComponents(state.NewStateMachine(), initStore)
	defer init.Close()

	require.NoError(t, init.Connect())
	<-accReady

	logon := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "A",
		fixmsg.TagHeartBtInt:  "30",
	})
	require.NoError(t, init.SendMessage(logon))

	require.Eventually(t, func() bool {
		return acc.SeqMgr.Incoming() == 1 && init.SeqMgr.Incoming() == 1
	}, 2*time.Second, 20*time.Millisecond)

	// Persist seq 2 directly in initiator store without sending it, simulating a dropped message.
	dropped := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "CL",
		fixmsg.TagTargetCompID: "SV",
		fixmsg.TagMsgSeqNum:    "2",
		fixmsg.TagSendingTime:  time.Now().UTC().Format("20060102-15:04:05.000"),
		fixmsg.TagClOrdID:      "ORD-GAP-2",
		fixmsg.TagSymbol:       "AAPL",
	})
	droppedWire, err := dropped.ToWire()
	require.NoError(t, err)
	require.NoError(t, initStore.SaveMessage(&store.Message{
		BeginString:  "FIX.4.4",
		SenderCompID: "CL",
		TargetCompID: "SV",
		MsgSeqNum:    2,
		MsgType:      "D",
		Body:         droppedWire,
		Created:      time.Now().UTC(),
	}))
	require.NoError(t, init.SeqMgr.SetOutgoing(2))

	// Send seq 3 over the wire; acceptor should detect gap (expected 2, got 3) and request resend.
	order3 := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "D",
		fixmsg.TagClOrdID:     "ORD-3",
		fixmsg.TagSymbol:      "MSFT",
	})
	require.NoError(t, init.SendMessage(order3))

	var replayed *fixmsg.FixMessage
	require.Eventually(t, func() bool {
		for _, m := range accApp.snapshot() {
			if clOrdID, _ := m.Get(fixmsg.TagClOrdID); clOrdID == "ORD-GAP-2" {
				replayed = m
				return true
			}
		}
		return false
	}, 2*time.Second, 20*time.Millisecond)

	possDup, _ := replayed.Get(fixmsg.TagPossDupFlag)
	require.Equal(t, "Y", possDup)
	origTime, ok := replayed.Get(122)
	require.True(t, ok)
	require.NotEmpty(t, origTime)
}
