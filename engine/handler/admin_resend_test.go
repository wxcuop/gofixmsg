package handler

import (
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

type resendCaptureEngine struct {
	mu   sync.Mutex
	sent [][]byte
	seq  SeqMgrI
}

func (e *resendCaptureEngine) SendMessage(*fixmsg.FixMessage) error { return nil }
func (e *resendCaptureEngine) SessionSend(b []byte) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.sent = append(e.sent, append([]byte(nil), b...))
	return nil
}
func (e *resendCaptureEngine) GetApp() Application  { return nil }
func (e *resendCaptureEngine) GetSessionID() string { return "test-session" }
func (e *resendCaptureEngine) GetSeqMgr() SeqMgrI   { return e.seq }
func (e *resendCaptureEngine) GetLogger() *slog.Logger {
	return slog.Default()
}

func saveTestMsg(t *testing.T, st store.Store, seq int, msgType string) {
	t.Helper()
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagMsgType:      msgType,
		fixmsg.TagSenderCompID: "SV",
		fixmsg.TagTargetCompID: "CL",
		fixmsg.TagMsgSeqNum:    string(rune('0' + seq)),
		fixmsg.TagSendingTime:  "20261230-12:00:00.000",
	})
	if msgType == "D" {
		m.Set(fixmsg.TagClOrdID, "ORD-3")
	}
	wire, err := m.ToWire()
	require.NoError(t, err)
	require.NoError(t, st.SaveMessage(&store.Message{
		BeginString:  "FIX.4.4",
		SenderCompID: "SV",
		TargetCompID: "CL",
		MsgSeqNum:    seq,
		MsgType:      msgType,
		Body:         wire,
		Created:      time.Now().UTC(),
	}))
}

func TestHandleResendRequest_CoalescesGapFill(t *testing.T) {
	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()

	// seq 1=Logon, 2=Heartbeat, 3=App(D), 4=Heartbeat, 5=missing
	saveTestMsg(t, st, 1, "A")
	saveTestMsg(t, st, 2, "0")
	saveTestMsg(t, st, 3, "D")
	saveTestMsg(t, st, 4, "0")

	eng := &resendCaptureEngine{}
	ctx := &HandlerContext{
		SM:     state.NewStateMachine(),
		Store:  st,
		Engine: eng,
	}

	req := NewResendRequestMessage("CL", "SV", 1, 5)
	req.Set(fixmsg.TagBeginString, "FIX.4.4")
	require.NoError(t, handleResendRequest(ctx, req))

	require.Len(t, eng.sent, 3)

	m1 := fixmsg.NewFixMessage()
	require.NoError(t, m1.LoadFix(eng.sent[0]))
	mt1, _ := m1.Get(fixmsg.TagMsgType)
	seq1, _ := m1.Get(fixmsg.TagMsgSeqNum)
	newSeq1, _ := m1.Get(fixmsg.TagNewSeqNo)
	require.Equal(t, "4", mt1)
	require.Equal(t, "1", seq1)
	require.Equal(t, "3", newSeq1)

	m2 := fixmsg.NewFixMessage()
	require.NoError(t, m2.LoadFix(eng.sent[1]))
	mt2, _ := m2.Get(fixmsg.TagMsgType)
	seq2, _ := m2.Get(fixmsg.TagMsgSeqNum)
	pd2, _ := m2.Get(fixmsg.TagPossDupFlag)
	require.Equal(t, "D", mt2)
	require.Equal(t, "3", seq2)
	require.Equal(t, "Y", pd2)

	m3 := fixmsg.NewFixMessage()
	require.NoError(t, m3.LoadFix(eng.sent[2]))
	mt3, _ := m3.Get(fixmsg.TagMsgType)
	seq3, _ := m3.Get(fixmsg.TagMsgSeqNum)
	newSeq3, _ := m3.Get(fixmsg.TagNewSeqNo)
	require.Equal(t, "4", mt3)
	require.Equal(t, "4", seq3)
	require.Equal(t, "6", newSeq3)
}
