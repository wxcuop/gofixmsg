package fixmsg_test

import (
	"testing"

	"github.com/wxcuop/gofixmsg/fixmsg"
)

func BenchmarkFixMessageToWire(b *testing.B) {
	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "SENDER",
		fixmsg.TagTargetCompID: "TARGET",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagSendingTime:  "20261230-12:00:00.000",
		fixmsg.TagClOrdID:      "ORD-1001",
		fixmsg.TagSymbol:       "AAPL",
		fixmsg.TagSide:         "1",
		fixmsg.TagOrdType:      "2",
		fixmsg.TagPrice:        "150.25",
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := msg.ToWire(); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFixMessageLoadFix(b *testing.B) {
	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "SENDER",
		fixmsg.TagTargetCompID: "TARGET",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagSendingTime:  "20261230-12:00:00.000",
		fixmsg.TagClOrdID:      "ORD-1001",
		fixmsg.TagSymbol:       "AAPL",
		fixmsg.TagSide:         "1",
		fixmsg.TagOrdType:      "2",
		fixmsg.TagPrice:        "150.25",
	})
	wire, err := msg.ToWire()
	if err != nil {
		b.Fatal(err)
	}
	dst := fixmsg.NewFixMessage()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := dst.LoadFix(wire); err != nil {
			b.Fatal(err)
		}
	}
}

func TestFixMessage_Reset(t *testing.T) {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "D",
	})
	m.Direction = 1
	m.RawMessage = []byte("raw")
	m.Reset()
	if len(m.FixFragment) != 0 || len(m.RawMessage) != 0 || m.Direction != -1 {
		t.Fatalf("Reset did not clear message: %+v", m)
	}
}
