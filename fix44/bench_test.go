package fix44_test

import (
	"testing"

	"github.com/wxcuop/gofixmsg/fix44"
	"github.com/wxcuop/gofixmsg/fixmsg"
)

func BenchmarkFix44_NewOrderSingleRoundTrip(b *testing.B) {
	nos := &fix44.NewOrderSingle{
		ClOrdID:     "ORD-1001",
		Symbol:      "AAPL",
		Side:        fix44.SideBuy,
		OrdType:     fix44.OrdTypeLimit,
		OrderQty:    "100",
		Price:       "150.25",
		TimeInForce: fix44.TimeInForceDay,
	}
	dst := fixmsg.NewFixMessage()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wire, err := nos.ToFixMessage().ToWire()
		if err != nil {
			b.Fatal(err)
		}
		if err := dst.LoadFix(wire); err != nil {
			b.Fatal(err)
		}
		if _, err := fix44.NewOrderSingleFromFixMessage(dst); err != nil {
			b.Fatal(err)
		}
	}
}
