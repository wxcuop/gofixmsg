package handler

import (
	"fmt"

	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/state"
)

func handleLogon(ctx *HandlerContext, m *fixmsg.FixMessage) error {
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		if err := ctx.Engine.GetApp().FromAdmin(m, ctx.Engine.GetSessionID()); err != nil {
			ctx.Engine.GetApp().OnReject(m, fmt.Sprintf("FromAdmin rejected: %v", err), ctx.Engine.GetSessionID())
			return err
		}
	}
	if v, _ := m.Get(141); v == "Y" {
		if ctx.Engine != nil && ctx.Store != nil {
			if err := ctx.Engine.GetSeqMgr().SetOutgoing(1); err != nil {
				ctx.Engine.GetLogger().Error("failed to reset outgoing seq num", "error", err)
			}
			_ = ctx.Engine.GetSeqMgr().SetIncoming(1)
		}
	}
	if _, err := ctx.SM.OnEvent("logon_received"); err != nil {
		if ctx.Engine != nil {
			ctx.Engine.GetLogger().Error("state machine error", "event", "logon_received", "error", err)
		}
	}
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		ctx.Engine.GetApp().OnLogon(ctx.Engine.GetSessionID())
	}
	return nil
}

func handleLogout(ctx *HandlerContext, m *fixmsg.FixMessage) error {
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		if err := ctx.Engine.GetApp().FromAdmin(m, ctx.Engine.GetSessionID()); err != nil {
			ctx.Engine.GetApp().OnReject(m, fmt.Sprintf("FromAdmin rejected: %v", err), ctx.Engine.GetSessionID())
			return err
		}
	}
	if ctx.Engine != nil && (ctx.SM == nil || ctx.SM.State() != state.StateLogoutInProgress) {
		sender, _ := m.Get(56)
		target, _ := m.Get(49)
		out := NewLogoutMessage(sender, target)
		if ctx.Engine.GetApp() != nil {
			if err := ctx.Engine.GetApp().ToAdmin(out, ctx.Engine.GetSessionID()); err != nil {
				ctx.Engine.GetApp().OnReject(out, fmt.Sprintf("ToAdmin rejected: %v", err), ctx.Engine.GetSessionID())
				return err
			}
		}
		if err := ctx.Engine.SendMessage(out); err != nil {
			ctx.Engine.GetLogger().Error("failed to send logout reply", "error", err)
		}
	}
	if _, err := ctx.SM.OnEvent("logout_received"); err != nil {
		if ctx.Engine != nil {
			ctx.Engine.GetLogger().Error("state machine error", "event", "logout_received", "error", err)
		}
	}
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		ctx.Engine.GetApp().OnLogout(ctx.Engine.GetSessionID())
	}
	return nil
}
