// Package fix44 provides strongly-typed FIX 4.4 enums and core order/execution structs.
package fix44

// Side (tag 54) enum values.
const (
	SideBuy  = "1"
	SideSell = "2"
)

// OrdType (tag 40) enum values.
const (
	OrdTypeMarket = "1"
	OrdTypeLimit  = "2"
)

// TimeInForce (tag 59) enum values.
const (
	TimeInForceDay = "0"
	TimeInForceGTC = "1"
	TimeInForceIOC = "3"
)

// ExecType (tag 150) enum values.
const (
	ExecTypeNew      = "0"
	ExecTypeFill     = "2"
	ExecTypeCanceled = "4"
)

// OrdStatus (tag 39) enum values.
const (
	OrdStatusNew      = "0"
	OrdStatusFilled   = "2"
	OrdStatusCanceled = "4"
)
