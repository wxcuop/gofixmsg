// Package handler provides FIX message routing and default admin message handlers.
package handler

import (
	"log/slog"

	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/store"
)

// LifecycleHooks defines session lifecycle callbacks.
type LifecycleHooks interface {
	OnCreate(sessionID string)
	OnLogon(sessionID string)
	OnLogout(sessionID string)
}

// AdminCallbacks defines admin-level message callbacks.
type AdminCallbacks interface {
	ToAdmin(msg *fixmsg.FixMessage, sessionID string) error
	FromAdmin(msg *fixmsg.FixMessage, sessionID string) error
}

// AppCallbacks defines application-level message and rejection callbacks.
type AppCallbacks interface {
	ToApp(msg *fixmsg.FixMessage, sessionID string) error
	FromApp(msg *fixmsg.FixMessage, sessionID string) error
	OnMessage(msg *fixmsg.FixMessage, sessionID string)
	OnReject(msg *fixmsg.FixMessage, reason string, sessionID string)
}

// Application defines callbacks for FIX session lifecycle and message events.
// This is copied here to avoid circular imports between engine and handler packages.
type Application interface {
	LifecycleHooks
	AdminCallbacks
	AppCallbacks
}

// EngineI defines the interface for engine operations that handlers need.
// This avoids circular dependencies between engine and handler packages.
type EngineI interface {
	SendMessage(*fixmsg.FixMessage) error
	SessionSend([]byte) error
	GetApp() Application
	GetSessionID() string
	GetSeqMgr() SeqMgrI
	GetLogger() *slog.Logger
}

// SeqMgrI defines the interface for sequence manager.
type SeqMgrI interface {
	Incoming() int
	Outgoing() int
	SetIncoming(int) error
	SetOutgoing(int) error
	IncrementIncoming() (int, error)
	IncrementOutgoing() (int, error)
}

// IsAdminMessageType checks if a message is an admin message based on MsgType (tag 35).
func IsAdminMessageType(msgType string) bool {
	switch msgType {
	case "A", "5", "0", "1", "2", "3", "4":
		return true
	default:
		return false
	}
}

// StateMachineI defines the minimal state machine operations needed by handlers.
type StateMachineI interface {
	State() string
	OnEvent(event string) (string, error)
}

// HandlerContext provides engine components to admin message handlers.
type HandlerContext struct {
	SM              StateMachineI
	Store           store.Store
	Engine          EngineI
	AcceptorMode    bool
	OnLogonIdentify func(beginStr, senderCompID, targetCompID string)
}

// RegisterDefaultHandlers registers Logon, Logout, ResendRequest,
// SequenceReset, TestRequest, and Heartbeat admin handlers.
func RegisterDefaultHandlers(p *Processor, ctx *HandlerContext) {
	p.Register("A", func(m *fixmsg.FixMessage) error { return handleLogon(ctx, m) })
	p.Register("5", func(m *fixmsg.FixMessage) error { return handleLogout(ctx, m) })
	p.Register("2", func(m *fixmsg.FixMessage) error { return handleResendRequest(ctx, m) })
	p.Register("4", func(m *fixmsg.FixMessage) error { return handleSequenceReset(ctx, m) })
	p.Register("1", func(m *fixmsg.FixMessage) error { return handleTestRequest(ctx, m) })
	p.Register("0", func(m *fixmsg.FixMessage) error { return handleHeartbeat(ctx, m) })
}
