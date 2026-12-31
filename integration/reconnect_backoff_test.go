package integration

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

// TestReconnectBackoff verifies that initiator reconnect backoff re-establishes
// a dropped connection once the peer starts listening again.
func TestReconnectBackoff(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	addr := ln.Addr().String()

	init := network.NewInitiator(addr)
	initiator := engine.NewFixEngine(init)
	initiator.SenderCompID = "CL"
	initiator.TargetCompID = "SV"

	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()
	sm := state.NewStateMachine()
	initiator.SetupComponents(sm, st)
	initiator.SetReconnectParams(30*time.Millisecond, 100*time.Millisecond, true)
	defer initiator.Close()

	accepted1 := make(chan net.Conn, 1)
	go func() {
		c, aerr := ln.Accept()
		if aerr != nil {
			return
		}
		accepted1 <- c
	}()

	require.NoError(t, initiator.Connect())
	c1 := <-accepted1

	// Force disconnect and close listener so initial reconnect attempts fail/back off.
	_ = c1.Close()
	_ = ln.Close()
	time.Sleep(60 * time.Millisecond)

	ln2, err := net.Listen("tcp", addr)
	if err != nil {
		t.Skipf("could not rebind %s: %v", addr, err)
	}
	defer ln2.Close()

	accepted2 := make(chan net.Conn, 1)
	go func() {
		c, aerr := ln2.Accept()
		if aerr != nil {
			return
		}
		accepted2 <- c
	}()

	select {
	case c2 := <-accepted2:
		_ = c2.Close()
	case <-time.After(2 * time.Second):
		t.Fatal("initiator did not reconnect within timeout")
	}
}
