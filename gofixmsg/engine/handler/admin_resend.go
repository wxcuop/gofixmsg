package handler

import (
	"fmt"
	"strconv"
	"time"

	"github.com/wxcuop/gofixmsg/fixmsg"
)

func handleResendRequest(ctx *HandlerContext, m *fixmsg.FixMessage) error {
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		if err := ctx.Engine.GetApp().FromAdmin(m, ctx.Engine.GetSessionID()); err != nil {
			ctx.Engine.GetApp().OnReject(m, fmt.Sprintf("FromAdmin rejected: %v", err), ctx.Engine.GetSessionID())
			return err
		}
	}
	b, _ := m.Get(7)
	e, _ := m.Get(16)
	if b == "" {
		return fmt.Errorf("ResendRequest missing BeginSeqNo")
	}
	bi, _ := strconv.Atoi(b)
	ei := 0
	if e != "" {
		ei, _ = strconv.Atoi(e)
	}
	if ei == 0 && ctx.Engine != nil && ctx.Engine.GetSeqMgr() != nil {
		ei = ctx.Engine.GetSeqMgr().Outgoing()
	}
	if ctx == nil || ctx.Store == nil || ctx.Engine == nil {
		return nil
	}

	sender, _ := m.Get(56)
	target, _ := m.Get(49)
	for seq := bi; seq <= ei; seq++ {
		msg, err := ctx.Store.GetMessage("FIX.4.4", sender, target, seq)
		if err == nil && msg != nil {
			parsedMsg := fixmsg.NewFixMessage()
			if parseErr := parsedMsg.LoadFix(msg.Body); parseErr == nil {
				msgType, _ := parsedMsg.Get(35)
				if msgType == "A" || msgType == "5" || msgType == "2" || msgType == "0" || msgType == "1" || msgType == "4" {
					sendGapFill(ctx, target, sender, seq, true)
					continue
				}
				parsedMsg.Set(43, "Y")
				if origTime, ok := parsedMsg.Get(52); ok && !parsedMsg.Contains(122) {
					parsedMsg.Set(122, origTime)
				}
				parsedMsg.Set(52, time.Now().UTC().Format("20060102-15:04:05.000"))
				if wire, werr := parsedMsg.ToWire(); werr == nil {
					if serr := ctx.Engine.SessionSend(wire); serr != nil {
						ctx.Engine.GetLogger().Error("failed to send replayed message", "error", serr, "seqNum", seq)
					}
				} else {
					ctx.Engine.GetLogger().Error("failed to serialize message during resend", "error", werr, "seqNum", seq)
				}
			} else {
				ctx.Engine.GetLogger().Error("failed to parse message during resend", "error", parseErr, "seqNum", seq)
				sendGapFill(ctx, target, sender, seq, false)
			}
		} else {
			sendGapFill(ctx, target, sender, seq, true)
		}
	}
	return nil
}

func sendGapFill(ctx *HandlerContext, sender, target string, seq int, callToAdmin bool) {
	sr := NewSequenceResetMessage(sender, target, seq+1, true)
	sr.Set(34, strconv.Itoa(seq))
	sr.Set(43, "Y")
	if callToAdmin && ctx.Engine.GetApp() != nil {
		if err := ctx.Engine.GetApp().ToAdmin(sr, ctx.Engine.GetSessionID()); err != nil {
			ctx.Engine.GetApp().OnReject(sr, fmt.Sprintf("ToAdmin rejected: %v", err), ctx.Engine.GetSessionID())
			return
		}
	}
	wire, err := sr.ToWire()
	if err != nil {
		ctx.Engine.GetLogger().Error("failed to serialize gapfill during resend", "error", err)
		return
	}
	if err := ctx.Engine.SessionSend(wire); err != nil {
		ctx.Engine.GetLogger().Error("failed to send gapfill during resend", "error", err)
	}
}

func handleSequenceReset(ctx *HandlerContext, m *fixmsg.FixMessage) error {
	if ctx.Engine != nil && ctx.Engine.GetApp() != nil {
		if err := ctx.Engine.GetApp().FromAdmin(m, ctx.Engine.GetSessionID()); err != nil {
			ctx.Engine.GetApp().OnReject(m, fmt.Sprintf("FromAdmin rejected: %v", err), ctx.Engine.GetSessionID())
			return err
		}
	}
	if v, _ := m.Get(36); v != "" {
		n, _ := strconv.Atoi(v)
		if ctx.Engine != nil && ctx.Engine.GetSeqMgr() != nil {
			if err := ctx.Engine.GetSeqMgr().SetOutgoing(n - 1); err != nil {
				ctx.Engine.GetLogger().Error("failed to set outgoing seq num from sequence reset", "error", err)
			}
		}
	}
	return nil
}
