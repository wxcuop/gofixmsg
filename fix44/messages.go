package fix44

import (
	"fmt"

	"github.com/wxcuop/gofixmsg/fixmsg"
)

// NewOrderSingle represents FIX 4.4 MsgType=D.
type NewOrderSingle struct {
	ClOrdID     string
	Symbol      string
	Side        string
	OrdType     string
	OrderQty    string
	Price       string
	TimeInForce string
}

// ToFixMessage converts NewOrderSingle to a *fixmsg.FixMessage.
func (o *NewOrderSingle) ToFixMessage() *fixmsg.FixMessage {
	m := fixmsg.NewFixMessage()
	m.Set(fixmsg.TagBeginString, "FIX.4.4")
	m.Set(fixmsg.TagMsgType, "D")
	m.SetOrDelete(fixmsg.TagClOrdID, o.ClOrdID)
	m.SetOrDelete(fixmsg.TagSymbol, o.Symbol)
	m.SetOrDelete(fixmsg.TagSide, o.Side)
	m.SetOrDelete(fixmsg.TagOrdType, o.OrdType)
	m.SetOrDelete(fixmsg.TagOrderQty, o.OrderQty)
	m.SetOrDelete(fixmsg.TagPrice, o.Price)
	m.SetOrDelete(59, o.TimeInForce)
	return m
}

// NewOrderSingleFromFixMessage parses a *fixmsg.FixMessage into NewOrderSingle.
func NewOrderSingleFromFixMessage(m *fixmsg.FixMessage) (*NewOrderSingle, error) {
	if err := expectMsgType(m, "D"); err != nil {
		return nil, err
	}
	o := &NewOrderSingle{}
	o.ClOrdID, _ = m.Get(fixmsg.TagClOrdID)
	o.Symbol, _ = m.Get(fixmsg.TagSymbol)
	o.Side, _ = m.Get(fixmsg.TagSide)
	o.OrdType, _ = m.Get(fixmsg.TagOrdType)
	o.OrderQty, _ = m.Get(fixmsg.TagOrderQty)
	o.Price, _ = m.Get(fixmsg.TagPrice)
	o.TimeInForce, _ = m.Get(59)
	return o, nil
}

// ExecutionReport represents FIX 4.4 MsgType=8.
type ExecutionReport struct {
	OrderID   string
	ExecID    string
	ExecType  string
	OrdStatus string
	Symbol    string
	Side      string
	LeavesQty string
	CumQty    string
	AvgPx     string
}

// ToFixMessage converts ExecutionReport to a *fixmsg.FixMessage.
func (e *ExecutionReport) ToFixMessage() *fixmsg.FixMessage {
	m := fixmsg.NewFixMessage()
	m.Set(fixmsg.TagBeginString, "FIX.4.4")
	m.Set(fixmsg.TagMsgType, "8")
	m.SetOrDelete(37, e.OrderID)
	m.SetOrDelete(17, e.ExecID)
	m.SetOrDelete(150, e.ExecType)
	m.SetOrDelete(39, e.OrdStatus)
	m.SetOrDelete(fixmsg.TagSymbol, e.Symbol)
	m.SetOrDelete(fixmsg.TagSide, e.Side)
	m.SetOrDelete(151, e.LeavesQty)
	m.SetOrDelete(14, e.CumQty)
	m.SetOrDelete(6, e.AvgPx)
	return m
}

// ExecutionReportFromFixMessage parses a *fixmsg.FixMessage into ExecutionReport.
func ExecutionReportFromFixMessage(m *fixmsg.FixMessage) (*ExecutionReport, error) {
	if err := expectMsgType(m, "8"); err != nil {
		return nil, err
	}
	e := &ExecutionReport{}
	e.OrderID, _ = m.Get(37)
	e.ExecID, _ = m.Get(17)
	e.ExecType, _ = m.Get(150)
	e.OrdStatus, _ = m.Get(39)
	e.Symbol, _ = m.Get(fixmsg.TagSymbol)
	e.Side, _ = m.Get(fixmsg.TagSide)
	e.LeavesQty, _ = m.Get(151)
	e.CumQty, _ = m.Get(14)
	e.AvgPx, _ = m.Get(6)
	return e, nil
}

// OrderCancelRequest represents FIX 4.4 MsgType=F.
type OrderCancelRequest struct {
	OrigClOrdID string
	ClOrdID     string
	Symbol      string
	Side        string
	OrderQty    string
}

// ToFixMessage converts OrderCancelRequest to a *fixmsg.FixMessage.
func (c *OrderCancelRequest) ToFixMessage() *fixmsg.FixMessage {
	m := fixmsg.NewFixMessage()
	m.Set(fixmsg.TagBeginString, "FIX.4.4")
	m.Set(fixmsg.TagMsgType, "F")
	m.SetOrDelete(41, c.OrigClOrdID)
	m.SetOrDelete(fixmsg.TagClOrdID, c.ClOrdID)
	m.SetOrDelete(fixmsg.TagSymbol, c.Symbol)
	m.SetOrDelete(fixmsg.TagSide, c.Side)
	m.SetOrDelete(fixmsg.TagOrderQty, c.OrderQty)
	return m
}

// OrderCancelRequestFromFixMessage parses a *fixmsg.FixMessage into OrderCancelRequest.
func OrderCancelRequestFromFixMessage(m *fixmsg.FixMessage) (*OrderCancelRequest, error) {
	if err := expectMsgType(m, "F"); err != nil {
		return nil, err
	}
	c := &OrderCancelRequest{}
	c.OrigClOrdID, _ = m.Get(41)
	c.ClOrdID, _ = m.Get(fixmsg.TagClOrdID)
	c.Symbol, _ = m.Get(fixmsg.TagSymbol)
	c.Side, _ = m.Get(fixmsg.TagSide)
	c.OrderQty, _ = m.Get(fixmsg.TagOrderQty)
	return c, nil
}

// OrderCancelReplaceRequest represents FIX 4.4 MsgType=G.
type OrderCancelReplaceRequest struct {
	OrigClOrdID string
	ClOrdID     string
	Symbol      string
	Side        string
	OrdType     string
	OrderQty    string
	Price       string
}

// ToFixMessage converts OrderCancelReplaceRequest to a *fixmsg.FixMessage.
func (r *OrderCancelReplaceRequest) ToFixMessage() *fixmsg.FixMessage {
	m := fixmsg.NewFixMessage()
	m.Set(fixmsg.TagBeginString, "FIX.4.4")
	m.Set(fixmsg.TagMsgType, "G")
	m.SetOrDelete(41, r.OrigClOrdID)
	m.SetOrDelete(fixmsg.TagClOrdID, r.ClOrdID)
	m.SetOrDelete(fixmsg.TagSymbol, r.Symbol)
	m.SetOrDelete(fixmsg.TagSide, r.Side)
	m.SetOrDelete(fixmsg.TagOrdType, r.OrdType)
	m.SetOrDelete(fixmsg.TagOrderQty, r.OrderQty)
	m.SetOrDelete(fixmsg.TagPrice, r.Price)
	return m
}

// OrderCancelReplaceRequestFromFixMessage parses a *fixmsg.FixMessage into OrderCancelReplaceRequest.
func OrderCancelReplaceRequestFromFixMessage(m *fixmsg.FixMessage) (*OrderCancelReplaceRequest, error) {
	if err := expectMsgType(m, "G"); err != nil {
		return nil, err
	}
	r := &OrderCancelReplaceRequest{}
	r.OrigClOrdID, _ = m.Get(41)
	r.ClOrdID, _ = m.Get(fixmsg.TagClOrdID)
	r.Symbol, _ = m.Get(fixmsg.TagSymbol)
	r.Side, _ = m.Get(fixmsg.TagSide)
	r.OrdType, _ = m.Get(fixmsg.TagOrdType)
	r.OrderQty, _ = m.Get(fixmsg.TagOrderQty)
	r.Price, _ = m.Get(fixmsg.TagPrice)
	return r, nil
}

// OrderCancelReject represents FIX 4.4 MsgType=9.
type OrderCancelReject struct {
	OrderID     string
	ClOrdID     string
	OrigClOrdID string
	OrdStatus   string
	Text        string
}

// ToFixMessage converts OrderCancelReject to a *fixmsg.FixMessage.
func (j *OrderCancelReject) ToFixMessage() *fixmsg.FixMessage {
	m := fixmsg.NewFixMessage()
	m.Set(fixmsg.TagBeginString, "FIX.4.4")
	m.Set(fixmsg.TagMsgType, "9")
	m.SetOrDelete(37, j.OrderID)
	m.SetOrDelete(fixmsg.TagClOrdID, j.ClOrdID)
	m.SetOrDelete(41, j.OrigClOrdID)
	m.SetOrDelete(39, j.OrdStatus)
	m.SetOrDelete(fixmsg.TagText, j.Text)
	return m
}

// OrderCancelRejectFromFixMessage parses a *fixmsg.FixMessage into OrderCancelReject.
func OrderCancelRejectFromFixMessage(m *fixmsg.FixMessage) (*OrderCancelReject, error) {
	if err := expectMsgType(m, "9"); err != nil {
		return nil, err
	}
	j := &OrderCancelReject{}
	j.OrderID, _ = m.Get(37)
	j.ClOrdID, _ = m.Get(fixmsg.TagClOrdID)
	j.OrigClOrdID, _ = m.Get(41)
	j.OrdStatus, _ = m.Get(39)
	j.Text, _ = m.Get(fixmsg.TagText)
	return j, nil
}

func expectMsgType(m *fixmsg.FixMessage, want string) error {
	if m == nil {
		return fmt.Errorf("fix44: nil message")
	}
	got, _ := m.Get(fixmsg.TagMsgType)
	if got != want {
		return fmt.Errorf("fix44: expected MsgType %q, got %q", want, got)
	}
	return nil
}
