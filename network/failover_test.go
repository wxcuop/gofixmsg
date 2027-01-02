package network_test

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/network"
)

func TestInitiator_FailoverAddrs(t *testing.T) {
	// Closed primary address
	deadLn, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	deadAddr := deadLn.Addr().String()
	_ = deadLn.Close()

	// Live backup address
	liveLn, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer liveLn.Close()

	go func() {
		c, aerr := liveLn.Accept()
		if aerr == nil {
			_ = c.Close()
		}
	}()

	init := network.NewInitiator(deadAddr).WithFailoverAddrs(liveLn.Addr().String())
	init.Timeout = 500 * time.Millisecond

	// First attempt tries deadAddr -> fails
	_, err = init.Connect()
	require.Error(t, err)

	// Second attempt rotates to liveLn -> succeeds
	conn, err := init.Connect()
	require.NoError(t, err)
	_ = conn.Close()
}
