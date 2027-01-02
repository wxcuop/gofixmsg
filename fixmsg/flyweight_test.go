package fixmsg_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/fixmsg"
)

func TestWireEncoder_And_MessageView_RoundTrip(t *testing.T) {
	enc := fixmsg.NewWireEncoder(512)
	enc.Reset("FIX.4.4", "D")
	enc.AddString(fixmsg.TagSenderCompID, "CL")
	enc.AddString(fixmsg.TagTargetCompID, "SV")
	enc.AddInt(fixmsg.TagMsgSeqNum, 42)
	enc.AddString(fixmsg.TagClOrdID, "ORD-1")
	enc.AddString(fixmsg.TagSymbol, "AAPL")
	enc.AddRawData(95, 96, []byte("AB\x01CD\x01E"))

	wire := enc.Finish()
	view := fixmsg.ParseView(wire)
	require.True(t, view.VerifyChecksum())
	require.Equal(t, []byte("D"), view.MsgType())
	seq, ok := view.SeqNum()
	require.True(t, ok)
	require.Equal(t, 42, seq)

	raw96, ok := view.Get(96)
	require.True(t, ok)
	require.Equal(t, []byte("AB\x01CD\x01E"), raw96)

	// Compatibility with FixMessage.LoadFix
	m := fixmsg.NewFixMessage()
	require.NoError(t, m.LoadFix(wire))
	sym, _ := m.Get(fixmsg.TagSymbol)
	require.Equal(t, "AAPL", sym)
}

func BenchmarkWireEncoder_ZeroAlloc(b *testing.B) {
	enc := fixmsg.NewWireEncoder(512)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		enc.Reset("FIX.4.4", "D")
		enc.AddString(fixmsg.TagSenderCompID, "SENDER")
		enc.AddString(fixmsg.TagTargetCompID, "TARGET")
		enc.AddInt(fixmsg.TagMsgSeqNum, int64(i+1))
		enc.AddString(fixmsg.TagSendingTime, "20270101-12:00:00.000")
		enc.AddString(fixmsg.TagClOrdID, "ORD-1001")
		enc.AddString(fixmsg.TagSymbol, "AAPL")
		enc.AddString(fixmsg.TagSide, "1")
		enc.AddString(fixmsg.TagOrdType, "2")
		enc.AddString(fixmsg.TagPrice, "150.25")
		_ = enc.Finish()
	}
}

func BenchmarkMessageView_ForEach_ZeroAlloc(b *testing.B) {
	enc := fixmsg.NewWireEncoder(512)
	enc.Reset("FIX.4.4", "D")
	enc.AddString(fixmsg.TagSenderCompID, "SENDER")
	enc.AddString(fixmsg.TagTargetCompID, "TARGET")
	enc.AddInt(fixmsg.TagMsgSeqNum, 1)
	enc.AddString(fixmsg.TagSendingTime, "20270101-12:00:00.000")
	enc.AddString(fixmsg.TagClOrdID, "ORD-1001")
	enc.AddString(fixmsg.TagSymbol, "AAPL")
	enc.AddString(fixmsg.TagSide, "1")
	enc.AddString(fixmsg.TagOrdType, "2")
	enc.AddString(fixmsg.TagPrice, "150.25")
	wire := append([]byte(nil), enc.Finish()...)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		view := fixmsg.ParseView(wire)
		if err := view.ForEach(func(tag int, val []byte) bool {
			return true
		}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMessageView_GetAndVerify_ZeroAlloc(b *testing.B) {
	enc := fixmsg.NewWireEncoder(512)
	enc.Reset("FIX.4.4", "D")
	enc.AddString(fixmsg.TagSenderCompID, "SENDER")
	enc.AddString(fixmsg.TagTargetCompID, "TARGET")
	enc.AddInt(fixmsg.TagMsgSeqNum, 1)
	enc.AddString(fixmsg.TagSymbol, "AAPL")
	wire := append([]byte(nil), enc.Finish()...)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		view := fixmsg.ParseView(wire)
		if !view.VerifyChecksum() {
			b.Fatal("bad checksum")
		}
		if _, ok := view.Get(fixmsg.TagSymbol); !ok {
			b.Fatal("missing symbol")
		}
	}
}
