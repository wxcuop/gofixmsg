package handler

import (
	"log/slog"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

// MockStore for testing handlers
type MockStore struct {
	messages map[string]*store.Message
	outSeqs  map[string]int
	inSeqs   map[string]int
}

func NewMockStore() *MockStore {
	return &MockStore{
		messages: make(map[string]*store.Message),
		outSeqs:  make(map[string]int),
		inSeqs:   make(map[string]int),
	}
}
func (m *MockStore) Init(path string) error { return nil }
func (m *MockStore) SaveMessage(msg *store.Message) error {
	key := msg.BeginString + ":" + msg.SenderCompID + ":" + msg.TargetCompID + ":" + strconv.Itoa(msg.MsgSeqNum)
	m.messages[key] = msg
	return nil
}
func (m *MockStore) GetMessage(begin, sender, target string, seq int) (*store.Message, error) {
	key := begin + ":" + sender + ":" + target + ":" + strconv.Itoa(seq)
	if msg, ok := m.messages[key]; ok {
		return msg, nil
	}
	return nil, nil // not found
}
func (m *MockStore) SaveSessionSeq(sessionID string, outSeq int, inSeq int) error {
	m.outSeqs[sessionID] = outSeq
	m.inSeqs[sessionID] = inSeq
	return nil
}
func (m *MockStore) GetSessionSeq(sessionID string) (int, int, error) {
	return m.outSeqs[sessionID], m.inSeqs[sessionID], nil
}
func (m *MockStore) Close() error { return nil }

// DummyConn for capturing session writes
type DummyConn struct {
	net.Conn
	written [][]byte
}

func (d *DummyConn) Write(b []byte) (n int, err error) {
	cpy := make([]byte, len(b))
	copy(cpy, b)
	d.written = append(d.written, cpy)
	return len(b), nil
}
func (d *DummyConn) Close() error { return nil }
func (d *DummyConn) Read(b []byte) (n int, err error) {
	// block slightly to simulate idle read, but return EOF eventually to allow clean shutdown
	time.Sleep(10 * time.Millisecond)
	return 0, net.ErrClosed
}
func (d *DummyConn) SetReadDeadline(t time.Time) error  { return nil }
func (d *DummyConn) SetWriteDeadline(t time.Time) error { return nil }

type testSeqMgr struct {
	in  int
	out int
}

func (s *testSeqMgr) Incoming() int                   { return s.in }
func (s *testSeqMgr) Outgoing() int                   { return s.out }
func (s *testSeqMgr) SetIncoming(n int) error         { s.in = n; return nil }
func (s *testSeqMgr) SetOutgoing(n int) error         { s.out = n; return nil }
func (s *testSeqMgr) IncrementIncoming() (int, error) { s.in++; return s.in, nil }
func (s *testSeqMgr) IncrementOutgoing() (int, error) { s.out++; return s.out, nil }

type testEngine struct {
	SeqMgr    *testSeqMgr
	conn      *DummyConn
	sessionID string
	app       Application
	logger    *slog.Logger
}

func (e *testEngine) SendMessage(m *fixmsg.FixMessage) error {
	b, err := m.ToWire()
	if err != nil {
		return err
	}
	return e.SessionSend(b)
}

func (e *testEngine) SessionSend(b []byte) error {
	if e.conn == nil {
		return nil
	}
	_, err := e.conn.Write(b)
	return err
}

func (e *testEngine) GetApp() Application  { return e.app }
func (e *testEngine) GetSessionID() string { return e.sessionID }
func (e *testEngine) GetSeqMgr() SeqMgrI {
	if e.SeqMgr == nil {
		e.SeqMgr = &testSeqMgr{}
	}
	return e.SeqMgr
}
func (e *testEngine) GetLogger() *slog.Logger {
	if e.logger == nil {
		return slog.Default()
	}
	return e.logger
}

func TestResendRequestHandler_Hardening(t *testing.T) {
	mockStore := NewMockStore()
	sm := state.NewStateMachine()

	fe := &testEngine{SeqMgr: &testSeqMgr{}, sessionID: "session1"}

	conn := &DummyConn{}
	fe.conn = conn

	ctx := &HandlerContext{
		SM:     sm,
		Store:  mockStore,
		Engine: fe,
	}

	proc := NewProcessor()
	RegisterDefaultHandlers(proc, ctx)

	// Populate the mock store with some messages
	// 1. Admin message (Heartbeat) - seq 1
	// 2. App message (NewOrderSingle) - seq 2
	// 3. Missing message - seq 3
	// 4. App message (ExecutionReport) - seq 4

	origTime := "20260228-10:00:00.000"

	hbMsg := fixmsg.NewFixMessageFromMap(map[int]string{8: "FIX.4.4", 35: "0", 49: "TARGET", 56: "SENDER", 34: "1", 52: origTime})
	hbBytes, _ := hbMsg.ToWire()
	_ = mockStore.SaveMessage(&store.Message{BeginString: "FIX.4.4", SenderCompID: "TARGET", TargetCompID: "SENDER", MsgSeqNum: 1, MsgType: "0", Body: hbBytes})

	appMsg1 := fixmsg.NewFixMessageFromMap(map[int]string{8: "FIX.4.4", 35: "D", 49: "TARGET", 56: "SENDER", 34: "2", 52: origTime, 11: "ORD1"})
	appBytes1, _ := appMsg1.ToWire()
	_ = mockStore.SaveMessage(&store.Message{BeginString: "FIX.4.4", SenderCompID: "TARGET", TargetCompID: "SENDER", MsgSeqNum: 2, MsgType: "D", Body: appBytes1})

	appMsg2 := fixmsg.NewFixMessageFromMap(map[int]string{8: "FIX.4.4", 35: "8", 49: "TARGET", 56: "SENDER", 34: "4", 52: origTime, 37: "EXEC1"})
	appBytes2, _ := appMsg2.ToWire()
	_ = mockStore.SaveMessage(&store.Message{BeginString: "FIX.4.4", SenderCompID: "TARGET", TargetCompID: "SENDER", MsgSeqNum: 4, MsgType: "8", Body: appBytes2})

	// Construct incoming ResendRequest (seqs 1 to 4)
	rrMsg := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "2",
		49: "SENDER", // the peer asking us
		56: "TARGET", // us
		34: "100",
		52: origTime,
		7:  "1", // begin seq no
		16: "4", // end seq no
	})
	rrMsg.SetLenAndChecksum()

	err := proc.Process(rrMsg)
	assert.NoError(t, err)

	assert.Equal(t, 4, len(conn.written), "Should have sent 4 messages in response")

	// Verify msg 1: Should be SequenceReset (GapFill) for seq 1 because it's an admin message
	msg1 := fixmsg.NewFixMessage()
	_ = msg1.LoadFix(conn.written[0])
	mType1, _ := msg1.Get(35)
	assert.Equal(t, "4", mType1, "Seq 1 should be SequenceReset")
	gf1, _ := msg1.Get(123)
	assert.Equal(t, "Y", gf1)
	newSeq1, _ := msg1.Get(36)
	assert.Equal(t, "2", newSeq1) // next seq
	seqnum1, _ := msg1.Get(34)
	assert.Equal(t, "1", seqnum1, "Should retain original seqnum 1")
	pd1, _ := msg1.Get(43)
	assert.Equal(t, "Y", pd1, "Should have PossDupFlag=Y")
	s1, _ := msg1.Get(49)
	t1, _ := msg1.Get(56)
	st1, _ := msg1.Get(52)
	assert.Equal(t, "TARGET", s1, "GapFill SenderCompID should be us")
	assert.Equal(t, "SENDER", t1, "GapFill TargetCompID should be peer")
	assert.NotEmpty(t, st1, "GapFill should include SendingTime")

	// Verify msg 2: Should be replayed NewOrderSingle (D)
	msg2 := fixmsg.NewFixMessage()
	_ = msg2.LoadFix(conn.written[1])
	mType2, _ := msg2.Get(35)
	assert.Equal(t, "D", mType2, "Seq 2 should be replayed app message")
	seqnum2, _ := msg2.Get(34)
	assert.Equal(t, "2", seqnum2)
	pd2, _ := msg2.Get(43)
	assert.Equal(t, "Y", pd2, "Replayed message should have PossDupFlag=Y")
	origST2, _ := msg2.Get(122)
	assert.Equal(t, origTime, origST2, "OrigSendingTime should match original SendingTime")
	st2, _ := msg2.Get(52)
	assert.NotEqual(t, origTime, st2, "SendingTime should be updated")

	// Verify msg 3: Should be GapFill for missing seq 3
	msg3 := fixmsg.NewFixMessage()
	_ = msg3.LoadFix(conn.written[2])
	mType3, _ := msg3.Get(35)
	assert.Equal(t, "4", mType3, "Seq 3 should be GapFill because missing")
	seqnum3, _ := msg3.Get(34)
	assert.Equal(t, "3", seqnum3)
	newSeq3, _ := msg3.Get(36)
	assert.Equal(t, "4", newSeq3)

	// Verify msg 4: Should be replayed ExecutionReport (8)
	msg4 := fixmsg.NewFixMessage()
	_ = msg4.LoadFix(conn.written[3])
	mType4, _ := msg4.Get(35)
	assert.Equal(t, "8", mType4, "Seq 4 should be replayed app message")
	seqnum4, _ := msg4.Get(34)
	assert.Equal(t, "4", seqnum4)
	pd4, _ := msg4.Get(43)
	assert.Equal(t, "Y", pd4)
}

func TestLogonHandler_ResetSeqNumFlag(t *testing.T) {
	mockStore := NewMockStore()
	sm := state.NewStateMachine()

	fe := &testEngine{SeqMgr: &testSeqMgr{}, sessionID: "session1"}
	// simulate sequence numbers advanced
	_ = fe.SeqMgr.SetOutgoing(100)
	_ = fe.SeqMgr.SetIncoming(100)

	ctx := &HandlerContext{
		SM:     sm,
		Store:  mockStore,
		Engine: fe,
	}

	proc := NewProcessor()
	RegisterDefaultHandlers(proc, ctx)

	// Send Logon with ResetSeqNumFlag=Y
	logonMsg := fixmsg.NewFixMessageFromMap(map[int]string{
		8:   "FIX.4.4",
		35:  "A",
		49:  "SENDER",
		56:  "TARGET",
		34:  "1",
		52:  time.Now().UTC().Format("20060102-15:04:05.000"),
		141: "Y",
	})
	logonMsg.SetLenAndChecksum()

	err := proc.Process(logonMsg)
	assert.NoError(t, err)

	outSeq := fe.SeqMgr.Outgoing()
	assert.Equal(t, 1, outSeq, "Outgoing sequence should be reset to 1")
	inSeq := fe.SeqMgr.Incoming()
	assert.Equal(t, 1, inSeq, "Incoming sequence should be reset to 1")
}

func TestResendRequestHandler_EndSeqNoZero(t *testing.T) {
	mockStore := NewMockStore()
	sm := state.NewStateMachine()
	fe := &testEngine{SeqMgr: &testSeqMgr{}, sessionID: "session1"}
	_ = fe.SeqMgr.SetOutgoing(10) // Current outgoing is 10

	conn := &DummyConn{}
	fe.conn = conn

	ctx := &HandlerContext{SM: sm, Store: mockStore, Engine: fe}
	proc := NewProcessor()
	RegisterDefaultHandlers(proc, ctx)

	// Peer requests 5 to 0 (all messages after 5)
	rrMsg := fixmsg.NewFixMessageFromMap(map[int]string{
		8: "FIX.4.4", 35: "2", 49: "SENDER", 56: "TARGET", 34: "100", 52: "20260228-10:00:00.000",
		7: "5", 16: "0",
	})
	rrMsg.SetLenAndChecksum()

	err := proc.Process(rrMsg)
	assert.NoError(t, err)

	// Outgoing was 10, so messages 5,6,7,8,9,10 should be replayed (or gap-filled)
	// In our mock store they are missing, so 6 messages should be sent.
	assert.Equal(t, 1, len(conn.written), "Should have sent 1 coalesced GapFill for 5 to 10")
}

func TestLogonHandler_ResetSeqNumFlagNo(t *testing.T) {
	mockStore := NewMockStore()
	sm := state.NewStateMachine()
	fe := &testEngine{SeqMgr: &testSeqMgr{}, sessionID: "session1"}
	_ = fe.SeqMgr.SetOutgoing(100)
	_ = fe.SeqMgr.SetIncoming(100)

	ctx := &HandlerContext{SM: sm, Store: mockStore, Engine: fe}
	proc := NewProcessor()
	RegisterDefaultHandlers(proc, ctx)

	// Logon with ResetSeqNumFlag=N
	logonMsg := fixmsg.NewFixMessageFromMap(map[int]string{
		8: "FIX.4.4", 35: "A", 49: "SENDER", 56: "TARGET", 34: "1", 52: "20260228-10:00:00.000",
		141: "N",
	})
	logonMsg.SetLenAndChecksum()

	err := proc.Process(logonMsg)
	assert.NoError(t, err)

	assert.Equal(t, 100, fe.SeqMgr.Outgoing(), "Outgoing sequence should NOT be reset")
	assert.Equal(t, 100, fe.SeqMgr.Incoming(), "Incoming sequence should NOT be reset")
}

func TestSequenceResetHandler_UpdatesIncomingAndRejectsRegression(t *testing.T) {
	mockStore := NewMockStore()
	sm := state.NewStateMachine()
	fe := &testEngine{SeqMgr: &testSeqMgr{}, sessionID: "session1"}
	_ = fe.SeqMgr.SetOutgoing(3)
	_ = fe.SeqMgr.SetIncoming(5)

	ctx := &HandlerContext{SM: sm, Store: mockStore, Engine: fe}
	proc := NewProcessor()
	RegisterDefaultHandlers(proc, ctx)

	sr := fixmsg.NewFixMessageFromMap(map[int]string{
		8: "FIX.4.4", 35: "4", 49: "SENDER", 56: "TARGET", 34: "6", 36: "10",
	})
	sr.SetLenAndChecksum()
	assert.NoError(t, proc.Process(sr))
	assert.Equal(t, 9, fe.SeqMgr.Incoming(), "Incoming should advance to NewSeqNo-1")
	assert.Equal(t, 3, fe.SeqMgr.Outgoing(), "Outgoing must not be modified by SequenceReset")

	// Regression: NewSeqNo <= current incoming (9) must fail
	bad := fixmsg.NewFixMessageFromMap(map[int]string{
		8: "FIX.4.4", 35: "4", 49: "SENDER", 56: "TARGET", 34: "7", 36: "5",
	})
	bad.SetLenAndChecksum()
	assert.Error(t, proc.Process(bad))
}

type countingApp struct {
	fromAppCount   int
	onMessageCount int
}

func (a *countingApp) OnCreate(string)                             {}
func (a *countingApp) OnLogon(string)                              {}
func (a *countingApp) OnLogout(string)                             {}
func (a *countingApp) ToAdmin(*fixmsg.FixMessage, string) error    { return nil }
func (a *countingApp) FromAdmin(*fixmsg.FixMessage, string) error  { return nil }
func (a *countingApp) ToApp(*fixmsg.FixMessage, string) error      { return nil }
func (a *countingApp) FromApp(*fixmsg.FixMessage, string) error    { a.fromAppCount++; return nil }
func (a *countingApp) OnMessage(*fixmsg.FixMessage, string)        { a.onMessageCount++ }
func (a *countingApp) OnReject(*fixmsg.FixMessage, string, string) {}

func TestProcessor_RegisterWithFromAppCallsOnce(t *testing.T) {
	app := &countingApp{}
	proc := NewProcessor()
	proc.SetApplication(app)
	proc.RegisterWithFromApp("D", "SID-1", func(m *fixmsg.FixMessage) error {
		return nil
	})

	msg := fixmsg.NewFixMessageFromMap(map[int]string{fixmsg.TagMsgType: "D"})
	assert.NoError(t, proc.Process(msg))
	assert.Equal(t, 1, app.fromAppCount, "FromApp should be called once")
	assert.Equal(t, 1, app.onMessageCount, "OnMessage should be called once")
}

func TestLogoutHandler_NoPingPongWhenLogoutInProgress(t *testing.T) {
	mockStore := NewMockStore()
	sm := state.NewStateMachine()
	_, _ = sm.OnEvent(state.EventConnect)
	_, _ = sm.OnEvent(state.EventConnected)
	_, _ = sm.OnEvent(state.EventLogonReceived)
	_, _ = sm.OnEvent(state.EventLogout)
	assert.Equal(t, state.StateLogoutInProgress, sm.State())

	conn := &DummyConn{}
	fe := &testEngine{SeqMgr: &testSeqMgr{}, conn: conn, sessionID: "session1"}
	ctx := &HandlerContext{SM: sm, Store: mockStore, Engine: fe}
	proc := NewProcessor()
	RegisterDefaultHandlers(proc, ctx)

	logout := NewLogoutMessage("SENDER", "TARGET")
	assert.NoError(t, proc.Process(logout))
	assert.Equal(t, 0, len(conn.written), "must not reply with Logout when already in LogoutInProgress")
	assert.Equal(t, state.StateDisconnected, sm.State())
}

type adminRejectApp struct {
	countingApp
	rejectErr   error
	fromAdminN  int
	rejectedMsg *fixmsg.FixMessage
}

func (a *adminRejectApp) FromAdmin(m *fixmsg.FixMessage, _ string) error {
	a.fromAdminN++
	return a.rejectErr
}

func (a *adminRejectApp) OnReject(m *fixmsg.FixMessage, _ string, _ string) {
	a.rejectedMsg = m
}

func TestProcessor_AdminCallsFromAdminAndBlocksOnReject(t *testing.T) {
	app := &adminRejectApp{}
	proc := NewProcessor()
	proc.SetApplication(app)

	called := false
	proc.Register("0", func(m *fixmsg.FixMessage) error {
		called = true
		return nil
	})

	hb := NewHeartbeatMessage("S", "T")
	assert.NoError(t, proc.Process(hb))
	assert.Equal(t, 1, app.fromAdminN)
	assert.True(t, called)

	called = false
	app.rejectErr = assert.AnError
	assert.Error(t, proc.Process(hb))
	assert.Equal(t, 2, app.fromAdminN)
	assert.False(t, called, "handler must not run when FromAdmin rejects")
	assert.Equal(t, hb, app.rejectedMsg)
}

func TestLogonHandler_AcceptorRepliesWithLogon(t *testing.T) {
	mockStore := NewMockStore()
	sm := state.NewStateMachine()
	conn := &DummyConn{}
	fe := &testEngine{SeqMgr: &testSeqMgr{}, conn: conn, sessionID: "acc-1"}

	ctx := &HandlerContext{SM: sm, Store: mockStore, Engine: fe, AcceptorMode: true}
	proc := NewProcessor()
	RegisterDefaultHandlers(proc, ctx)

	inLogon := NewLogonMessage("CL", "SV")
	inLogon.Set(fixmsg.TagHeartBtInt, "30")
	assert.NoError(t, proc.Process(inLogon))
	assert.Equal(t, 1, len(conn.written), "acceptor should reply with Logon")

	reply := fixmsg.NewFixMessage()
	assert.NoError(t, reply.LoadFix(conn.written[0]))
	mt, _ := reply.Get(fixmsg.TagMsgType)
	hb, _ := reply.Get(fixmsg.TagHeartBtInt)
	assert.Equal(t, "A", mt)
	assert.Equal(t, "30", hb)
}
