package handler

import (
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/state"
)

func handleLogon(ctx *HandlerContext, m *fixmsg.FixMessage) error {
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
	if ctx.AcceptorMode && ctx.Engine != nil {
		beginStr, _ := m.Get(fixmsg.TagBeginString)
		sender, _ := m.Get(fixmsg.TagTargetCompID)
		target, _ := m.Get(fixmsg.TagSenderCompID)
		if ctx.OnLogonIdentify != nil {
			ctx.OnLogonIdentify(beginStr, sender, target)
		}
		reply := NewLogonMessage(sender, target)
		if beginStr != "" {
			reply.Set(fixmsg.TagBeginString, beginStr)
		}
		if hb, ok := m.Get(fixmsg.TagHeartBtInt); ok {
			reply.Set(fixmsg.TagHeartBtInt, hb)
		}
		if rst, ok := m.Get(fixmsg.TagResetSeqNumFlag); ok {
			reply.Set(fixmsg.TagResetSeqNumFlag, rst)
		}
		if applVer, ok := m.Get(1137); ok {
			reply.Set(1137, applVer)
		}
		if err := ctx.Engine.SendMessage(reply); err != nil {
			ctx.Engine.GetLogger().Error("failed to send acceptor logon reply", "error", err)
		}
	}
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		ctx.Engine.GetApp().OnLogon(ctx.Engine.GetSessionID())
	}
	return nil
}

func handleLogout(ctx *HandlerContext, m *fixmsg.FixMessage) error {
	if ctx.Engine != nil && (ctx.SM == nil || ctx.SM.State() != state.StateLogoutInProgress) {
		sender, _ := m.Get(56)
		target, _ := m.Get(49)
		out := NewLogoutMessage(sender, target)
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
