package engine

import (
	"context"
	"log/slog"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wxcuop/gofixmsg/engine/handler"
	"github.com/wxcuop/gofixmsg/engine/session"
	"github.com/wxcuop/gofixmsg/fixmsg"
)

// TestHeartbeatMonitor_SendsTestRequestAndCloses verifies that the monitor
// sends a TestRequest after a missed heartbeat interval and closes the session
// when the TestRequest times out.
func TestHeartbeatMonitor_SendsTestRequestAndCloses(t *testing.T) {
	// create a net.Pipe to observe outbound bytes
	local, peer := net.Pipe()
	defer peer.Close()

	// create a minimal processor that does nothing
	dummy := handler.NewProcessor()

	// create session on local end
	s := session.NewSession(local, dummy)
	s.Start()
	defer s.Stop()

	// create engine and attach session (configure comp ids for test)
	e := &FixEngine{Session: s, SenderCompID: "CL", TargetCompID: "SV"}

	// attach engine to monitor
	mon := NewHeartbeatMonitor(e, 20*time.Millisecond, 40*time.Millisecond)
	e.Monitor = mon

	// start monitor
	mon.Start(context.Background())
	defer mon.Stop()

	// expect a TestRequest to be sent within ~100ms
	buf := make([]byte, 4096)
	peer.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	n, err := peer.Read(buf)
	require.NoError(t, err)
	out := buf[:n]
	// should contain 35=1 (TestRequest)
	require.Contains(t, string(out), "35=1")
	// should contain configured CompIDs
	require.Contains(t, string(out), "49=CL")
	require.Contains(t, string(out), "56=SV")

	// after TestRequest is sent, monitor should close session after timeout
	// wait slightly longer than the TestReqTimeout
	time.Sleep(80 * time.Millisecond)

	// further reads should return an error because session.Stop closed the local side
	peer.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	_, err = peer.Read(buf)
	require.Error(t, err)
}

type fakeHeartbeatEngine struct {
	mu      sync.Mutex
	sent    []*fixmsg.FixMessage
	stopped bool
}

func (f *fakeHeartbeatEngine) SendMessage(m *fixmsg.FixMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.sent = append(f.sent, m)
	return nil
}

func (f *fakeHeartbeatEngine) StopSession() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stopped = true
}

func (f *fakeHeartbeatEngine) CompIDs() (string, string) { return "FAKE_S", "FAKE_T" }
func (f *fakeHeartbeatEngine) GetLogger() *slog.Logger   { return slog.Default() }

func TestHeartbeatMonitor_FakeEngine(t *testing.T) {
	fe := &fakeHeartbeatEngine{}
	mon := NewHeartbeatMonitor(fe, 15*time.Millisecond, 25*time.Millisecond)
	mon.Start(context.Background())
	defer mon.Stop()

	require.Eventually(t, func() bool {
		fe.mu.Lock()
		defer fe.mu.Unlock()
		return len(fe.sent) >= 1 && fe.stopped
	}, 500*time.Millisecond, 10*time.Millisecond)

	fe.mu.Lock()
	defer fe.mu.Unlock()
	mt, _ := fe.sent[0].Get(fixmsg.TagMsgType)
	require.Equal(t, "1", mt)
}

func TestHeartbeatMonitor_RestartAfterStop(t *testing.T) {
	fe := &fakeHeartbeatEngine{}
	mon := NewHeartbeatMonitor(fe, 15*time.Millisecond, 25*time.Millisecond)

	mon.Start(context.Background())
	mon.Stop()

	mon.Start(context.Background())
	defer mon.Stop()

	require.Eventually(t, func() bool {
		fe.mu.Lock()
		defer fe.mu.Unlock()
		return len(fe.sent) >= 1 && fe.stopped
	}, 500*time.Millisecond, 10*time.Millisecond)
}
