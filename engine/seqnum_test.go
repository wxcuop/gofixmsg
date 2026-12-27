package engine_test

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

func TestSeqManager_Basic(t *testing.T) {
	st := store.NewSQLiteStore()
	f := t.TempDir() + "/seq.db"
	require.NoError(t, st.Init(f))
	defer st.Close()

	m := engine.NewSeqManager(st, "S-T-127.0.0.1:1")
	// initial out may be zero
	v, err := m.IncrementOutgoing()
	require.NoError(t, err)
	require.Equal(t, 1, v)
	v2, err := m.IncrementIncoming()
	require.NoError(t, err)
	require.Equal(t, 1, v2)

	// set outgoing and persist
	require.NoError(t, m.SetOutgoing(42))
	require.Equal(t, 42, m.Outgoing())
}

func TestSeqManager_Persistence(t *testing.T) {
	st := store.NewSQLiteStore()
	f := t.TempDir() + "/persist.db"
	require.NoError(t, st.Init(f))
	defer st.Close()

	sid := "session-123"
	m := engine.NewSeqManager(st, sid)

	// Advance sequences
	require.NoError(t, m.SetOutgoing(100))
	require.NoError(t, m.SetIncoming(50))

	// Re-load SeqManager with same store and session ID
	m2 := engine.NewSeqManager(st, sid)
	require.Equal(t, 100, m2.Outgoing(), "Outgoing seq should be persisted")
	require.Equal(t, 50, m2.Incoming(), "Incoming seq should be persisted")

	// Increment and verify
	v, _ := m2.IncrementOutgoing()
	require.Equal(t, 101, v)
	v2, _ := m2.IncrementIncoming()
	require.Equal(t, 51, v2)

	// Re-load again
	m3 := engine.NewSeqManager(st, sid)
	require.Equal(t, 101, m3.Outgoing())
	require.Equal(t, 51, m3.Incoming())
}

type rejectRecorderApp struct {
	engine.NoOpApplication
	rejectedReason string
}

func (a *rejectRecorderApp) OnReject(_ *fixmsg.FixMessage, reason, _ string) {
	a.rejectedReason = reason
}

func TestCheckIncomingSeqNum_MatchGapTooLowAndPossDup(t *testing.T) {
	local, peer := net.Pipe()
	defer local.Close()
	defer peer.Close()

	readCh := make(chan string, 4)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := peer.Read(buf)
			if err != nil {
				return
			}
			readCh <- string(buf[:n])
		}
	}()

	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()

	app := &rejectRecorderApp{}
	e := engine.NewFixEngine(nil)
	e.Conn = local
	e.SetApplication(app)
	e.SetEnforceSeqNum(true)
	e.SetupComponents(state.NewStateMachine(), st)

	// 1. Exact match (expected 1)
	m1 := fixmsg.NewFixMessageFromMap(map[int]string{fixmsg.TagMsgType: "0", fixmsg.TagMsgSeqNum: "1"})
	require.NoError(t, e.HandleIncoming(m1))
	require.Equal(t, 1, e.SeqMgr.Incoming())

	// 2. Gap (expected 2, got 5) -> triggers ResendRequest (35=2, 7=2, 16=0)
	mGap := fixmsg.NewFixMessageFromMap(map[int]string{fixmsg.TagMsgType: "0", fixmsg.TagMsgSeqNum: "5"})
	err := e.HandleIncoming(mGap)
	require.Error(t, err)
	require.Contains(t, err.Error(), "sequence gap")
	select {
	case wire := <-readCh:
		require.Contains(t, wire, "35=2\x01")
		require.Contains(t, wire, "7=2\x01")
		require.Contains(t, wire, "16=0\x01")
	case <-time.After(time.Second):
		t.Fatal("expected ResendRequest to be sent on sequence gap")
	}

	// 3. Too low without PossDupFlag -> rejected + OnReject called
	mLow := fixmsg.NewFixMessageFromMap(map[int]string{fixmsg.TagMsgType: "0", fixmsg.TagMsgSeqNum: "1"})
	err = e.HandleIncoming(mLow)
	require.Error(t, err)
	require.Contains(t, app.rejectedReason, "sequence too low")

	// 4. Too low with PossDupFlag=Y -> tolerated
	mDup := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:     "0",
		fixmsg.TagMsgSeqNum:   "1",
		fixmsg.TagPossDupFlag: "Y",
	})
	require.NoError(t, e.HandleIncoming(mDup))
}
