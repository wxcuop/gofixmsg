package integration

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

// verifyWireFrame asserts strict QuickFIX wire framing:
// starts with "8=", tag 9= equals exact body byte length, and tag 10= equals
// zero-padded 3-digit (sum % 256) checksum.
func verifyWireFrame(t *testing.T, raw []byte) {
	t.Helper()
	require.True(t, bytes.HasPrefix(raw, []byte("8=")), "missing 8= prefix: %q", string(raw))

	soh1 := bytes.IndexByte(raw, '\x01')
	require.Greater(t, soh1, 0)
	require.True(t, bytes.HasPrefix(raw[soh1+1:], []byte("9=")), "second tag must be 9=: %q", string(raw))

	soh2 := bytes.IndexByte(raw[soh1+1:], '\x01')
	require.Greater(t, soh2, 0)
	bodyStart := soh1 + 1 + soh2 + 1

	bodyLenStr := string(raw[soh1+3 : soh1+1+soh2])
	bodyLen, err := strconv.Atoi(bodyLenStr)
	require.NoError(t, err)

	chkTagIdx := bytes.LastIndex(raw, []byte("\x0110="))
	require.Greater(t, chkTagIdx, 0, "missing 10= trailer: %q", string(raw))
	chkStart := chkTagIdx + 1 // points to "10="
	require.Equal(t, bodyLen, chkStart-bodyStart, "BodyLength mismatch in %q", string(raw))

	chkVal := string(raw[chkStart+3 : len(raw)-1])
	sum := 0
	for _, b := range raw[:chkStart] {
		sum += int(b)
	}
	require.Equal(t, fmt.Sprintf("%03d", sum%256), chkVal, "CheckSum mismatch in %q", string(raw))
}

func readFIXFrame(t *testing.T, conn net.Conn, buf *[]byte) []byte {
	t.Helper()
	tmp := make([]byte, 4096)
	for {
		if idx := bytes.Index(*buf, []byte("\x0110=")); idx >= 0 {
			end := idx + 8 // \x0110=XXX\x01
			if len(*buf) >= end {
				frame := append([]byte(nil), (*buf)[:end]...)
				*buf = (*buf)[end:]
				verifyWireFrame(t, frame)
				return frame
			}
		}
		_ = conn.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := conn.Read(tmp)
		require.NoError(t, err)
		*buf = append(*buf, tmp[:n]...)
	}
}

func buildQuickFIXWire(fields ...string) []byte {
	var body bytes.Buffer
	for _, f := range fields[1:] {
		body.WriteString(f)
		body.WriteByte('\x01')
	}
	prefix := fmt.Sprintf("%s\x019=%d\x01", fields[0], body.Len())
	sum := 0
	for _, b := range []byte(prefix) {
		sum += int(b)
	}
	for _, b := range body.Bytes() {
		sum += int(b)
	}
	var out bytes.Buffer
	out.WriteString(prefix)
	out.Write(body.Bytes())
	out.WriteString(fmt.Sprintf("10=%03d\x01", sum%256))
	return out.Bytes()
}

func runQuickFIXMockPeer(t *testing.T, ln net.Listener, peerDone chan struct{}) {
	defer close(peerDone)
	conn, aerr := ln.Accept()
	if aerr != nil {
		return
	}
	defer conn.Close()

	var rx []byte
	// 1. Expect Logon (35=A) and reply 35=A
	f1 := readFIXFrame(t, conn, &rx)
	require.Contains(t, string(f1), "\x0135=A\x01")
	_, err := conn.Write(buildQuickFIXWire(
		"8=FIX.4.4", "35=A", "49=QF_PEER", "56=GO_INIT", "34=1",
		"52="+time.Now().UTC().Format("20060102-15:04:05.000"), "108=30",
	))
	require.NoError(t, err)

	// 2. Send TestRequest (35=1) and expect Heartbeat (35=0) with TestReqID=TR-1
	_, err = conn.Write(buildQuickFIXWire(
		"8=FIX.4.4", "35=1", "49=QF_PEER", "56=GO_INIT", "34=2",
		"52="+time.Now().UTC().Format("20060102-15:04:05.000"), "112=TR-1",
	))
	require.NoError(t, err)
	f2 := readFIXFrame(t, conn, &rx)
	require.Contains(t, string(f2), "\x0135=0\x01")
	require.Contains(t, string(f2), "\x01112=TR-1\x01")

	// 3. Expect NewOrderSingle (35=D) with delimiter-first NoPartyIDs (453=1\x01448=...)
	f3 := readFIXFrame(t, conn, &rx)
	require.Contains(t, string(f3), "\x0135=D\x01")
	require.Contains(t, string(f3), "\x01453=1\x01448=DESK1\x01")

	// 4. Send ResendRequest (35=2, 7=1, 16=0); expect GapFill (35=4, 123=Y) + replayed 35=D (43=Y)
	_, err = conn.Write(buildQuickFIXWire(
		"8=FIX.4.4", "35=2", "49=QF_PEER", "56=GO_INIT", "34=3",
		"52="+time.Now().UTC().Format("20060102-15:04:05.000"), "7=1", "16=0",
	))
	require.NoError(t, err)
	f4 := readFIXFrame(t, conn, &rx)
	require.Contains(t, string(f4), "\x0135=4\x01")
	require.Contains(t, string(f4), "\x01123=Y\x01")
	f5 := readFIXFrame(t, conn, &rx)
	require.Contains(t, string(f5), "\x0135=D\x01")
	require.Contains(t, string(f5), "\x0143=Y\x01")
	require.Contains(t, string(f5), "\x01122=")

	// 5. Send Logout (35=5) and expect Logout reply (35=5)
	_, err = conn.Write(buildQuickFIXWire(
		"8=FIX.4.4", "35=5", "49=QF_PEER", "56=GO_INIT", "34=4",
		"52="+time.Now().UTC().Format("20060102-15:04:05.000"),
	))
	require.NoError(t, err)
	f6 := readFIXFrame(t, conn, &rx)
	require.Contains(t, string(f6), "\x0135=5\x01")
}

func TestQuickFIXInterop_FullSessionLifecycle(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()

	peerDone := make(chan struct{})
	go runQuickFIXMockPeer(t, ln, peerDone)

	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()

	s := &spec.FixSpec{
		MessagesByType: map[string]*spec.MessageSpec{
			"A": {MsgType: "A"},
			"0": {MsgType: "0"},
			"1": {MsgType: "1"},
			"2": {MsgType: "2"},
			"4": {MsgType: "4"},
			"5": {MsgType: "5"},
			"D": {
				MsgType: "D",
				Groups: map[int]*spec.GroupSpec{
					453: {NumberTag: 453, FirstTag: 448},
				},
			},
		},
	}

	eng := engine.NewFixEngine(network.NewInitiator(ln.Addr().String()))
	eng.SenderCompID = "GO_INIT"
	eng.TargetCompID = "QF_PEER"
	eng.SetEnforceSeqNum(true)
	eng.SetupComponents(state.NewStateMachine(), st)
	eng.SetSpec(s)
	eng.Proc.Register("D", func(m *fixmsg.FixMessage) error { return nil })
	defer eng.Close()

	require.NoError(t, eng.Connect())
	_, _ = eng.SM.OnEvent(state.EventConnect)
	_, _ = eng.SM.OnEvent(state.EventConnected)
	require.NoError(t, eng.SendMessage(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "A",
		fixmsg.TagHeartBtInt:  "30",
	})))

	require.Eventually(t, func() bool {
		return eng.SM.State() == state.StateActive && eng.SeqMgr.Incoming() == 2
	}, 2*time.Second, 20*time.Millisecond)

	order := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "D",
		fixmsg.TagClOrdID:     "ORD-QF-1",
		fixmsg.TagSymbol:      "AAPL",
	})
	rg := fixmsg.NewRepeatingGroup(453)
	rg.FirstTag = 448
	m := rg.Add()
	m.Set(448, "DESK1")
	m.Set(447, "D")
	m.Set(452, "1")
	order.SetGroup(453, rg)
	require.NoError(t, eng.SendMessage(order))

	<-peerDone
	require.Eventually(t, func() bool {
		return eng.SM.State() == state.StateDisconnected
	}, 2*time.Second, 20*time.Millisecond)
}

func TestQuickFIXInterop_MultiSessionAcceptor(t *testing.T) {
	mse := engine.NewMultiSessionEngine("127.0.0.1:0")
	require.NoError(t, mse.Start())
	defer mse.Stop()

	addr := mse.Acceptor.AddrString()
	for _, cl := range []string{"CL1", "CL2"} {
		c, err := net.Dial("tcp", addr)
		require.NoError(t, err)
		defer c.Close()

		_, err = c.Write(buildQuickFIXWire(
			"8=FIX.4.4", "35=A", "49="+cl, "56=SV", "34=1",
			"52="+time.Now().UTC().Format("20060102-15:04:05.000"), "108=30",
		))
		require.NoError(t, err)

		var rx []byte
		reply := readFIXFrame(t, c, &rx)
		require.Contains(t, string(reply), "\x0135=A\x01")
	}

	require.Eventually(t, func() bool {
		_, ok1 := mse.GetSession("FIX.4.4:SV:CL1")
		_, ok2 := mse.GetSession("FIX.4.4:SV:CL2")
		return ok1 && ok2
	}, 2*time.Second, 20*time.Millisecond)

	_ = io.Discard
}
