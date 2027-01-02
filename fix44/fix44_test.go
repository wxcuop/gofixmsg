package fix44_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/fix44"
	"github.com/wxcuop/gofixmsg/fixmsg"
)

func TestFix44_RoundTrip(t *testing.T) {
	nos := &fix44.NewOrderSingle{
		ClOrdID:     "ORD-1",
		Symbol:      "AAPL",
		Side:        fix44.SideBuy,
		OrdType:     fix44.OrdTypeLimit,
		OrderQty:    "100",
		Price:       "150.25",
		TimeInForce: fix44.TimeInForceDay,
	}
	wire, err := nos.ToFixMessage().ToWire()
	require.NoError(t, err)

	parsed := fixmsg.NewFixMessage()
	require.NoError(t, parsed.LoadFix(wire))

	got, err := fix44.NewOrderSingleFromFixMessage(parsed)
	require.NoError(t, err)
	require.Equal(t, nos, got)

	_, err = fix44.ExecutionReportFromFixMessage(parsed)
	require.Error(t, err)
}
