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
