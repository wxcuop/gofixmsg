package engine

import (
	"github.com/wxcuop/gofixmsg/engine/handler"
	"github.com/wxcuop/gofixmsg/fixmsg"
)

// LifecycleHooks, AdminCallbacks, AppCallbacks, and Application are aliased
// to engine/handler so both packages share one canonical interface definition.
type (
	LifecycleHooks = handler.LifecycleHooks
	AdminCallbacks = handler.AdminCallbacks
	AppCallbacks   = handler.AppCallbacks
	Application    = handler.Application
)

// NoOpApplication is a default implementation of Application that does nothing.
// Use this when you don't need application callbacks.
type NoOpApplication struct{}

func (n *NoOpApplication) OnCreate(sessionID string)                                        {}
func (n *NoOpApplication) OnLogon(sessionID string)                                         {}
func (n *NoOpApplication) OnLogout(sessionID string)                                        {}
func (n *NoOpApplication) ToAdmin(msg *fixmsg.FixMessage, sessionID string) error           { return nil }
func (n *NoOpApplication) FromAdmin(msg *fixmsg.FixMessage, sessionID string) error         { return nil }
func (n *NoOpApplication) ToApp(msg *fixmsg.FixMessage, sessionID string) error             { return nil }
func (n *NoOpApplication) FromApp(msg *fixmsg.FixMessage, sessionID string) error           { return nil }
func (n *NoOpApplication) OnMessage(msg *fixmsg.FixMessage, sessionID string)               {}
func (n *NoOpApplication) OnReject(msg *fixmsg.FixMessage, reason string, sessionID string) {}

// Compile-time check that NoOpApplication implements Application.
var _ Application = (*NoOpApplication)(nil)
