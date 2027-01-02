package network_test

import (
	"io"
	"net"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/network"
)

func TestConn_ConcurrentWrites(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	go func() {
		_, _ = io.Copy(io.Discard, c2)
	}()

	conn := network.NewConn(c1)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 20; j++ {
				require.NoError(t, conn.Send([]byte("8=FIX.4.4\x01")))
			}
		}()
	}
	wg.Wait()
}
