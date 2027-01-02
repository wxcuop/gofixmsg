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

func TestFixMessage_BinaryDataEmbeddedSOH(t *testing.T) {
	raw := []byte("8=FIX.4.4\x0135=D\x0195=7\x0196=AB\x01CD\x01E\x0155=AAPL\x0110=000\x01")
	m := fixmsg.NewFixMessage()
	if err := m.LoadFix(raw); err != nil {
		t.Fatalf("LoadFix failed: %v", err)
	}
	got, ok := m.Get(96)
	if !ok || got != "AB\x01CD\x01E" {
		t.Fatalf("expected binary data %q, got %q (ok=%v)", "AB\x01CD\x01E", got, ok)
	}
	sym, _ := m.Get(55)
	if sym != "AAPL" {
		t.Fatalf("expected Symbol AAPL after binary data, got %q", sym)
	}
}
