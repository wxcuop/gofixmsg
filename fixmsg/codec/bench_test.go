package codec_test

import (
	"testing"

	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/codec"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
)

func BenchmarkCodecParse(b *testing.B) {
	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "SENDER",
		fixmsg.TagTargetCompID: "TARGET",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagSendingTime:  "20261230-12:00:00.000",
		fixmsg.TagClOrdID:      "ORD-1001",
		fixmsg.TagSymbol:       "AAPL",
	})
	wire, err := msg.ToWire()
	if err != nil {
		b.Fatal(err)
	}
	c := codec.NewNoGroups()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.Parse(wire); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCodecParseWithGroup(b *testing.B) {
	s := &spec.FixSpec{
		MessagesByType: map[string]*spec.MessageSpec{
			"D": {
				MsgType: "D",
				Groups: map[int]*spec.GroupSpec{
					453: {
						NumberTag: 453,
						FirstTag:  448,
					},
				},
			},
		},
	}
	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "SENDER",
		fixmsg.TagTargetCompID: "TARGET",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagSendingTime:  "20261230-12:00:00.000",
	})
	g := fixmsg.NewRepeatingGroup(453)
	m1 := g.Add()
	m1.Set(448, "PARTY1")
	m1.Set(447, "D")
	m1.Set(452, "1")
	m2 := g.Add()
	m2.Set(448, "PARTY2")
	m2.Set(447, "D")
	m2.Set(452, "3")
	msg.SetGroup(453, g)

	wire, err := msg.ToWire()
	if err != nil {
		b.Fatal(err)
	}
	c := codec.New(s)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.Parse(wire); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCodecSerialise(b *testing.B) {
	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString:  "FIX.4.4",
		fixmsg.TagMsgType:      "D",
		fixmsg.TagSenderCompID: "SENDER",
		fixmsg.TagTargetCompID: "TARGET",
		fixmsg.TagMsgSeqNum:    "1",
		fixmsg.TagSendingTime:  "20270101-12:00:00.000",
		fixmsg.TagClOrdID:      "ORD-1001",
		fixmsg.TagSymbol:       "AAPL",
	})
	msg.SetLenAndChecksum()
	c := codec.NewNoGroups()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.Serialise(msg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkValidateMessage_Spec(b *testing.B) {
	s := &spec.FixSpec{
		Tags: map[int]*spec.FixTag{
			11: {Number: 11, Name: "ClOrdID", Type: "STRING"},
			54: {Number: 54, Name: "Side", Type: "CHAR", Values: map[string]string{"1": "BUY", "2": "SELL"}},
			55: {Number: 55, Name: "Symbol", Type: "STRING"},
			44: {Number: 44, Name: "Price", Type: "PRICE"},
		},
		MessagesByType: map[string]*spec.MessageSpec{
			"D": {
				Name:         "NewOrderSingle",
				MsgType:      "D",
				RequiredTags: map[int]struct{}{11: {}, 54: {}, 55: {}},
				Tags:         map[int]struct{}{11: {}, 54: {}, 55: {}, 44: {}},
			},
		},
	}
	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		9:  "10",
		35: "D",
		49: "SENDER",
		56: "TARGET",
		34: "1",
		52: "20270101-12:00:00.000",
		11: "ORD-1",
		54: "1",
		55: "AAPL",
		44: "150.25",
		10: "000",
	})
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := codec.ValidateMessage(msg, s); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCodecParse_BinaryData(b *testing.B) {
	raw := []byte("8=FIX.4.4\x0135=D\x0195=7\x0196=AB\x01CD\x01E\x0155=AAPL\x0110=000\x01")
	c := codec.NewNoGroups()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.Parse(raw); err != nil {
			b.Fatal(err)
		}
	}
}
