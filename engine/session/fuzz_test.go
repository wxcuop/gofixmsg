package session_test

import (
	"net"
	"testing"
	"time"

	"github.com/wxcuop/gofixmsg/engine/handler"
	"github.com/wxcuop/gofixmsg/engine/session"
	"github.com/wxcuop/gofixmsg/network"
)

func FuzzSessionFraming(f *testing.F) {
	seeds := [][]byte{
		[]byte("8=FIX.4.4\x019=5\x0135=0\x0110=161\x01"),
		[]byte("8=FIX.4.4\x019=5\x0135=0\x0110=999\x01"),
		[]byte("garbage8=FIX.4.4\x019=5\x0135=0\x0110=161\x01"),
		[]byte("8=FIX.4.4\x019=999999999\x0135=0\x0110=000\x01"),
		[]byte("8=FIX.4.4\x019=-5\x0135=0\x0110=000\x01"),
		[]byte("8=FIX.4.4\x019=5\x0135=0\x0110=161\x018=FIX.4.4\x019=5\x0135=0\x0110=161\x01"),
		[]byte(""),
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 16*1024 {
			return
		}
		c1, c2 := net.Pipe()
		nc := network.NewConn(c1)
		sess := session.NewSession(nc, handler.NewProcessor())
		sess.SetVerifyChecksum(true)
		sess.Start()

		go func() {
			_ = c2.SetWriteDeadline(time.Now().Add(200 * time.Millisecond))
			_, _ = c2.Write(data)
			_ = c2.Close()
		}()

		select {
		case <-sess.Context().Done():
		case <-time.After(500 * time.Millisecond):
		}
		sess.Stop()
		_ = c1.Close()
	})
}
