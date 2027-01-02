package engine

import (
	"strconv"

	"github.com/wxcuop/gofixmsg/engine/handler"
	"github.com/wxcuop/gofixmsg/fixmsg"
)

func (e *FixEngine) handleSequenceGap(expected, seq int) {
	e.resendMu.Lock()
	if e.resendEnd >= seq {
		e.resendMu.Unlock()
		return
	}
	endSeq := 0
	if e.ResendRequestChunkSize > 0 {
		endSeq = expected + e.ResendRequestChunkSize - 1
	}
	e.resendEnd = seq
	e.resendMu.Unlock()

	sender, target := e.CompIDs()
	if sender == "" {
		sender = "S"
	}
	if target == "" {
		target = "T"
	}
	rr := handler.NewResendRequestMessage(sender, target, expected, endSeq)
	e.metrics().IncResendRequests(e.GetSessionID())
	_ = e.SendMessage(rr)
}

func (e *FixEngine) clearResendIfCovered(seq int) {
	e.resendMu.Lock()
	if e.resendEnd > 0 && seq >= e.resendEnd {
		e.resendEnd = 0
	}
	e.resendMu.Unlock()
}

func (e *FixEngine) handleLogonNextExpected(m *fixmsg.FixMessage) {
	if !e.EnableNextExpectedMsgSeqNum || e.SeqMgr == nil || e.Proc == nil {
		return
	}
	v, ok := m.Get(fixmsg.TagNextExpectedMsgSeqNum)
	if !ok || v == "" {
		return
	}
	nextExp, err := strconv.Atoi(v)
	if err != nil || nextExp <= 0 {
		return
	}
	out := e.SeqMgr.Outgoing()
	if nextExp <= out {
		sender, target := e.CompIDs()
		if sender == "" {
			sender = "S"
		}
		if target == "" {
			target = "T"
		}
		rr := handler.NewResendRequestMessage(target, sender, nextExp, out)
		if bs, ok := m.Get(fixmsg.TagBeginString); ok && bs != "" {
			rr.Set(fixmsg.TagBeginString, bs)
		}
		_ = e.Proc.Process(rr)
	}
}
