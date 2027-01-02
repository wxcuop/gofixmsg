package engine

import "sync/atomic"

// Metrics defines observability hooks for FixEngine and MultiSessionEngine.
type Metrics interface {
	IncMessagesSent(sessionID, msgType string)
	IncMessagesReceived(sessionID, msgType string)
	IncRejects(sessionID, reason string)
	IncResendRequests(sessionID string)
	IncReconnects(sessionID string)
}

// NoOpMetrics is the default zero-overhead Metrics implementation.
type NoOpMetrics struct{}

func (NoOpMetrics) IncMessagesSent(string, string)     {}
func (NoOpMetrics) IncMessagesReceived(string, string) {}
func (NoOpMetrics) IncRejects(string, string)          {}
func (NoOpMetrics) IncResendRequests(string)           {}
func (NoOpMetrics) IncReconnects(string)               {}

// MetricsSnapshot holds a point-in-time copy of AtomicMetrics counters.
type MetricsSnapshot struct {
	MessagesSent     int64
	MessagesReceived int64
	Rejects          int64
	ResendRequests   int64
	Reconnects       int64
}

// AtomicMetrics is a thread-safe in-memory Metrics implementation backed by atomic counters.
type AtomicMetrics struct {
	MessagesSent     atomic.Int64
	MessagesReceived atomic.Int64
	Rejects          atomic.Int64
	ResendRequests   atomic.Int64
	Reconnects       atomic.Int64
}

func (a *AtomicMetrics) IncMessagesSent(string, string)     { a.MessagesSent.Add(1) }
func (a *AtomicMetrics) IncMessagesReceived(string, string) { a.MessagesReceived.Add(1) }
func (a *AtomicMetrics) IncRejects(string, string)          { a.Rejects.Add(1) }
func (a *AtomicMetrics) IncResendRequests(string)           { a.ResendRequests.Add(1) }
func (a *AtomicMetrics) IncReconnects(string)               { a.Reconnects.Add(1) }

// Snapshot returns a point-in-time copy of all counters.
func (a *AtomicMetrics) Snapshot() MetricsSnapshot {
	return MetricsSnapshot{
		MessagesSent:     a.MessagesSent.Load(),
		MessagesReceived: a.MessagesReceived.Load(),
		Rejects:          a.Rejects.Load(),
		ResendRequests:   a.ResendRequests.Load(),
		Reconnects:       a.Reconnects.Load(),
	}
}
