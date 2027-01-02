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

// IncMessagesSent is a no-op.
func (NoOpMetrics) IncMessagesSent(string, string) {}

// IncMessagesReceived is a no-op.
func (NoOpMetrics) IncMessagesReceived(string, string) {}

// IncRejects is a no-op.
func (NoOpMetrics) IncRejects(string, string) {}

// IncResendRequests is a no-op.
func (NoOpMetrics) IncResendRequests(string) {}

// IncReconnects is a no-op.
func (NoOpMetrics) IncReconnects(string) {}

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

// IncMessagesSent increments the sent-message counter.
func (a *AtomicMetrics) IncMessagesSent(string, string) { a.MessagesSent.Add(1) }

// IncMessagesReceived increments the received-message counter.
func (a *AtomicMetrics) IncMessagesReceived(string, string) { a.MessagesReceived.Add(1) }

// IncRejects increments the reject counter.
func (a *AtomicMetrics) IncRejects(string, string) { a.Rejects.Add(1) }

// IncResendRequests increments the resend-request counter.
func (a *AtomicMetrics) IncResendRequests(string) { a.ResendRequests.Add(1) }

// IncReconnects increments the reconnect counter.
func (a *AtomicMetrics) IncReconnects(string) { a.Reconnects.Add(1) }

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
