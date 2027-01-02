package fixmsg_test

import (
	"testing"

	"github.com/wxcuop/gofixmsg/fixmsg"
)

func FuzzFixMessageLoadFix(f *testing.F) {
	seeds := [][]byte{
		[]byte("8=FIX.4.4\x019=5\x0135=0\x0110=000\x01"),
		[]byte("8=FIX.4.4\x0135=D\x0149=CL\x0156=SV\x0134=1\x0155=AAPL\x0110=123\x01"),
		[]byte(""),
		[]byte("8=FIX.4.4\x019=999999\x01"),
		[]byte("badtag=1\x01=emptytag\x01"),
		[]byte("no_equals_here"),
		[]byte("\x00\x01\x02\xff=val\x01"),
	}
	for _, s := range seeds {
		f.Add(s)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 16*1024 {
			return
		}
		m := fixmsg.NewFixMessage()
		if err := m.LoadFix(data); err == nil {
			if wire, werr := m.ToWire(); werr == nil {
				m2 := fixmsg.NewFixMessage()
				_ = m2.LoadFix(wire)
			}
		}
	})
}
