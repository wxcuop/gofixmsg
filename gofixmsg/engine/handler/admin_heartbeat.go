package handler

import (
	"github.com/wxcuop/gofixmsg/fixmsg"
)

func handleTestRequest(ctx *HandlerContext, m *fixmsg.FixMessage) error {
	trid, _ := m.Get(112)
	sender, _ := m.Get(56)
	target, _ := m.Get(49)
	hb := NewHeartbeatMessage(sender, target)
	if trid != "" {
		hb.Set(112, trid)
	}
	if ctx.Engine != nil {
		if err := ctx.Engine.SendMessage(hb); err != nil {
			ctx.Engine.GetLogger().Error("failed to send heartbeat response to test request", "error", err)
		}
	}
	return nil
}

func handleHeartbeat(ctx *HandlerContext, m *fixmsg.FixMessage) error {
	return nil
}
