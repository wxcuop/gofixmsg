package handler

import (
	"fmt"

	"github.com/wxcuop/gofixmsg/fixmsg"
)

func handleTestRequest(ctx *HandlerContext, m *fixmsg.FixMessage) error {
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		if err := ctx.Engine.GetApp().FromAdmin(m, ctx.Engine.GetSessionID()); err != nil {
			ctx.Engine.GetApp().OnReject(m, fmt.Sprintf("FromAdmin rejected: %v", err), ctx.Engine.GetSessionID())
			return err
		}
	}
	trid, _ := m.Get(112)
	sender, _ := m.Get(56)
	target, _ := m.Get(49)
	hb := NewHeartbeatMessage(sender, target)
	if trid != "" {
		hb.Set(112, trid)
	}
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		if err := ctx.Engine.GetApp().ToAdmin(hb, ctx.Engine.GetSessionID()); err != nil {
			ctx.Engine.GetApp().OnReject(hb, fmt.Sprintf("ToAdmin rejected: %v", err), ctx.Engine.GetSessionID())
			return err
		}
	}
	if ctx.Engine != nil {
		if err := ctx.Engine.SendMessage(hb); err != nil {
			ctx.Engine.GetLogger().Error("failed to send heartbeat response to test request", "error", err)
		}
	}
	return nil
}

func handleHeartbeat(ctx *HandlerContext, m *fixmsg.FixMessage) error {
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		if err := ctx.Engine.GetApp().FromAdmin(m, ctx.Engine.GetSessionID()); err != nil {
			ctx.Engine.GetApp().OnReject(m, fmt.Sprintf("FromAdmin rejected: %v", err), ctx.Engine.GetSessionID())
			return err
		}
	}
	return nil
}
