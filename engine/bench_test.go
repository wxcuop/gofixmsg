package engine_test

import (
	"net"
	"strconv"
	"testing"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

func newDiscardPipe(b *testing.B) (net.Conn, func()) {
	b.Helper()
	c1, c2 := net.Pipe()
	go func() {
		buf := make([]byte, 8192)
		for {
			if _, err := c2.Read(buf); err != nil {
				return
			}
		}
	}()
	return c1, func() {
		_ = c1.Close()
		_ = c2.Close()
	}
}

func BenchmarkEngine_SendMessage_NoStore(b *testing.B) {
	c1, cleanup := newDiscardPipe(b)
	defer cleanup()

	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "CL"
	eng.TargetCompID = "SV"
	eng.DisablePersistMessages = true
	eng.SetupComponents(state.NewStateMachine(), nil)
	eng.Conn = c1

	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType: "D",
		fixmsg.TagClOrdID: "ORD-1",
		fixmsg.TagSymbol:  "AAPL",
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		delete(msg.FixFragment, fixmsg.TagMsgSeqNum)
		if err := eng.SendMessage(msg); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
}

func BenchmarkEngine_SendMessage_FileStore(b *testing.B) {
	c1, cleanup := newDiscardPipe(b)
	defer cleanup()

	fs := store.NewFileStore()
	if err := fs.Init(b.TempDir()); err != nil {
		b.Fatal(err)
	}
	defer fs.Close()

	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "CL"
	eng.TargetCompID = "SV"
	eng.SetupComponents(state.NewStateMachine(), fs)
	eng.Conn = c1

	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType: "D",
		fixmsg.TagClOrdID: "ORD-1",
		fixmsg.TagSymbol:  "AAPL",
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		delete(msg.FixFragment, fixmsg.TagMsgSeqNum)
		if err := eng.SendMessage(msg); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
}

func BenchmarkEngine_HandleIncoming_EnforceSeqNum(b *testing.B) {
	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "SV"
	eng.TargetCompID = "CL"
	eng.SetEnforceSeqNum(true)
	eng.SetupComponents(state.NewStateMachine(), nil)
	eng.Proc.Register("D", func(m *fixmsg.FixMessage) error { return nil })

	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagBodyLength:   "10",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "CL",
		fixmsg.TagTargetCompID: "SV",
		fixmsg.TagSendingTime:  "20270101-12:00:00.000",
		fixmsg.TagClOrdID:      "ORD-1",
		fixmsg.TagSymbol:       "AAPL",
		fixmsg.TagCheckSum:     "000",
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		msg.Set(fixmsg.TagMsgSeqNum, strconv.Itoa(i+1))
		if err := eng.HandleIncoming(msg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEngine_HandleIncoming_WithSpec(b *testing.B) {
	s := &spec.FixSpec{
		Tags: map[int]*spec.FixTag{
			11: {Number: 11, Name: "ClOrdID", Type: "STRING"},
			55: {Number: 55, Name: "Symbol", Type: "STRING"},
		},
		MessagesByType: map[string]*spec.MessageSpec{
			"D": {
				Name:         "NewOrderSingle",
				MsgType:      "D",
				RequiredTags: map[int]struct{}{11: {}, 55: {}},
			},
		},
	}
	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "SV"
	eng.TargetCompID = "CL"
	eng.SetupComponents(state.NewStateMachine(), nil)
	eng.SetSpec(s)
	eng.Proc.Register("D", func(m *fixmsg.FixMessage) error { return nil })

	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagBodyLength:   "10",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "CL",
		fixmsg.TagTargetCompID: "SV",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagSendingTime:  "20270101-12:00:00.000",
		fixmsg.TagClOrdID:      "ORD-1",
		fixmsg.TagSymbol:       "AAPL",
		fixmsg.TagCheckSum:     "000",
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := eng.HandleIncoming(msg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkEngine_SendMessage_MmapStore(b *testing.B) {
	c1, cleanup := newDiscardPipe(b)
	defer cleanup()

	ms := store.NewMmapStore()
	if err := ms.Init(b.TempDir()); err != nil {
		b.Fatal(err)
	}
	defer ms.Close()

	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "CL"
	eng.TargetCompID = "SV"
	eng.SetupComponents(state.NewStateMachine(), ms)
	eng.Conn = c1

	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType: "D",
		fixmsg.TagClOrdID: "ORD-1",
		fixmsg.TagSymbol:  "AAPL",
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		delete(msg.FixFragment, fixmsg.TagMsgSeqNum)
		if err := eng.SendMessage(msg); err != nil {
			b.Fatal(err)
		}
	}
	b.StopTimer()
}
