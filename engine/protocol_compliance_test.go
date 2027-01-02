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

func TestSessionReject_SentOnValidationFailureAndNoLoop(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()

	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "SV"
	eng.TargetCompID = "CL"
	eng.SetupComponents(state.NewStateMachine(), st)
	eng.SetSpec(&spec.FixSpec{})
	eng.Conn = c1

	received := make(chan *fixmsg.FixMessage, 2)
	go func() {
		buf := make([]byte, 4096)
		n, err := c2.Read(buf)
		if err != nil {
			return
		}
		m := fixmsg.NewFixMessage()
		if lerr := m.LoadFix(buf[:n]); lerr == nil {
			received <- m
		}
	}()

	// Missing mandatory tag 52 -> should trigger 35=3 Reject
	bad := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagBodyLength:   "10",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "CL",
		fixmsg.TagTargetCompID: "SV",
		fixmsg.TagMsgSeqNum:    "7",
		fixmsg.TagCheckSum:     "000",
	})
	err := eng.HandleIncoming(bad)
	require.Error(t, err)

	select {
	case rej := <-received:
		mt, _ := rej.Get(fixmsg.TagMsgType)
		refSeq, _ := rej.Get(45)
		refMT, _ := rej.Get(372)
		reason, _ := rej.Get(373)
		require.Equal(t, "3", mt)
		require.Equal(t, "7", refSeq)
		require.Equal(t, "D", refMT)
		require.Equal(t, "5", reason)
	case <-time.After(time.Second):
		t.Fatal("expected 35=3 Reject to be sent")
	}

	// Invalid 35=3 itself must NOT trigger another Reject
	badReject := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "3",
	})
	require.Error(t, eng.HandleIncoming(badReject))
	select {
	case extra := <-received:
		t.Fatalf("unexpected Reject loop: %v", extra)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestSendingTimeAndPossDupValidation(t *testing.T) {
	eng := engine.NewFixEngine(nil)
	eng.SetMaxSendingTimeDrift(2 * time.Minute)

	now := time.Now().UTC()
	stale := now.Add(-10 * time.Minute).Format("20060102-15:04:05.000")
	fresh := now.Format("20060102-15:04:05.000")
	earlier := now.Add(-1 * time.Minute).Format("20060102-15:04:05.000")
	later := now.Add(1 * time.Minute).Format("20060102-15:04:05.000")

	// Stale SendingTime
	mStale := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagSendingTime: stale,
	})
	require.Error(t, eng.CheckSendingTime(mStale))

	// PossDupFlag=Y missing OrigSendingTime (122)
	mNoOrig := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagSendingTime: fresh,
		fixmsg.TagPossDupFlag: "Y",
	})
	require.Error(t, eng.CheckSendingTime(mNoOrig))

	// OrigSendingTime > SendingTime
	mBadOrig := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagSendingTime: fresh,
		fixmsg.TagPossDupFlag: "Y",
		122:                   later,
	})
	require.Error(t, eng.CheckSendingTime(mBadOrig))

	// Valid PossDupFlag=Y with OrigSendingTime <= SendingTime
	mValid := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagSendingTime: fresh,
		fixmsg.TagPossDupFlag: "Y",
		122:                   earlier,
	})
	require.NoError(t, eng.CheckSendingTime(mValid))
}

func TestFIXT11_DefaultApplVerID(t *testing.T) {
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
	init.BeginString = "FIXT.1.1"
	init.DefaultApplVerID = "9"
	init.SetupComponents(state.NewStateMachine(), nil)
	defer init.Close()

	require.NoError(t, init.Connect())

	logon := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:    "A",
		fixmsg.TagHeartBtInt: "30",
	})
	require.NoError(t, init.SendMessage(logon))

	bs, _ := logon.Get(fixmsg.TagBeginString)
	applVer, _ := logon.Get(1137)
	require.Equal(t, "FIXT.1.1", bs)
	require.Equal(t, "9", applVer)
}

func TestSplitSpecs_And_BusinessMessageReject(t *testing.T) {
	transportSpec := &spec.FixSpec{
		MessagesByType: map[string]*spec.MessageSpec{
			"A": {MsgType: "A"},
		},
	}
	appSpec := &spec.FixSpec{
		Tags: map[int]*spec.FixTag{
			55: {Number: 55, Name: "Symbol", Type: "STRING"},
		},
		MessagesByType: map[string]*spec.MessageSpec{
			"D": {
				MsgType:      "D",
				RequiredTags: map[int]struct{}{55: {}},
			},
		},
	}

	eng := engine.NewFixEngine(nil)
	eng.SetupComponents(state.NewStateMachine(), nil)
	eng.SetSpecs(transportSpec, appSpec)
	eng.Proc.Register("D", func(m *fixmsg.FixMessage) error { return nil })

	// Valid app message against appSpec
	okOrder := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIXT.1.1",
		fixmsg.TagBodyLength:   "10",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "CL",
		fixmsg.TagTargetCompID: "SV",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagSendingTime:  "20270101-12:00:00.000",
		fixmsg.TagSymbol:       "AAPL",
		fixmsg.TagCheckSum:     "000",
	})
	require.NoError(t, eng.HandleIncoming(okOrder))

	// Missing required tag 55 in appSpec -> fails validation
	badOrder := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIXT.1.1",
		fixmsg.TagBodyLength:   "10",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "CL",
		fixmsg.TagTargetCompID: "SV",
		fixmsg.TagMsgSeqNum:    "2",
		fixmsg.TagSendingTime:  "20270101-12:00:00.000",
		fixmsg.TagCheckSum:     "000",
	})
	require.Error(t, eng.HandleIncoming(badOrder))
}
