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

func TestResendState_DeduplicatesAndChunks(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	sent := make(chan *fixmsg.FixMessage, 4)
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := c2.Read(buf)
			if err != nil {
				return
			}
			m := fixmsg.NewFixMessage()
			if err := m.LoadFix(buf[:n]); err == nil {
				sent <- m
			}
		}
	}()

	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "CL"
	eng.TargetCompID = "SV"
	eng.ResendRequestChunkSize = 5
	eng.SetEnforceSeqNum(true)
	eng.SetupComponents(state.NewStateMachine(), nil)
	eng.Conn = c1

	// Gap at seq 4 (expected 1) -> sends ResendRequest(1, 5)
	err := eng.CheckIncomingSeqNum(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:   "0",
		fixmsg.TagMsgSeqNum: "4",
	}))
	require.Error(t, err)

	select {
	case rr := <-sent:
		b, _ := rr.Get(fixmsg.TagBeginSeqNo)
		e, _ := rr.Get(fixmsg.TagEndSeqNo)
		require.Equal(t, "1", b)
		require.Equal(t, "5", e)
	case <-time.After(time.Second):
		t.Fatal("expected ResendRequest")
	}

	// Subsequent out-of-order seq 3 (<= resendEnd 4) must NOT spam another ResendRequest
	err = eng.CheckIncomingSeqNum(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:   "0",
		fixmsg.TagMsgSeqNum: "3",
	}))
	require.Error(t, err)

	select {
	case extra := <-sent:
		t.Fatalf("unexpected duplicate ResendRequest: %v", extra)
	case <-time.After(50 * time.Millisecond):
	}
}

func TestNextExpectedMsgSeqNum_789(t *testing.T) {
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

	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "CL"
	eng.TargetCompID = "SV"
	eng.EnableNextExpectedMsgSeqNum = true
	eng.SetupComponents(state.NewStateMachine(), st)
	eng.Conn = c1

	logon := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:    "A",
		fixmsg.TagHeartBtInt: "30",
	})
	require.NoError(t, eng.SendMessage(logon))
	v, ok := logon.Get(fixmsg.TagNextExpectedMsgSeqNum)
	require.True(t, ok)
	require.Equal(t, "1", v)
}
