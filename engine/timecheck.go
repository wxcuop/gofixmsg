package engine

import (
	"fmt"
	"strconv"
	"time"

	"github.com/wxcuop/gofixmsg/engine/handler"
	"github.com/wxcuop/gofixmsg/fixmsg"
)

// SetMaxSendingTimeDrift configures the maximum allowed clock skew for SendingTime (52).
// A duration <= 0 disables SendingTime and PossDupFlag/OrigSendingTime checks.
func (e *FixEngine) SetMaxSendingTimeDrift(d time.Duration) {
	e.MaxSendingTimeDrift = d
}

// CheckSendingTime validates SendingTime (52) against MaxSendingTimeDrift and,
// when PossDupFlag (43) == "Y", validates OrigSendingTime (122) <= SendingTime (52).
func (e *FixEngine) CheckSendingTime(m *fixmsg.FixMessage) error {
	stStr, ok := m.Get(fixmsg.TagSendingTime)
	if !ok || stStr == "" {
		e.sendSessionReject(m, 1, "missing SendingTime (52)")
		return fmt.Errorf("missing SendingTime (52)")
	}
	st, err := parseFIXTimestamp(stStr)
	if err != nil {
		e.sendSessionReject(m, 10, fmt.Sprintf("invalid SendingTime (52): %v", err))
		return fmt.Errorf("invalid SendingTime (52): %w", err)
	}
	drift := time.Now().UTC().Sub(st)
	if drift < 0 {
		drift = -drift
	}
	if drift > e.MaxSendingTimeDrift {
		reason := fmt.Sprintf("SendingTime accuracy problem (drift %s > %s)", drift.Round(time.Millisecond), e.MaxSendingTimeDrift)
		e.sendSessionReject(m, 10, reason)
		return fmt.Errorf("%s", reason)
	}

	if pd, _ := m.Get(fixmsg.TagPossDupFlag); pd == "Y" && !e.DisableRequireOrigSendingTime {
		origStr, hasOrig := m.Get(122)
		if !hasOrig || origStr == "" {
			e.sendSessionReject(m, 1, "missing OrigSendingTime (122) for PossDupFlag=Y")
			return fmt.Errorf("missing OrigSendingTime (122) for PossDupFlag=Y")
		}
		orig, oerr := parseFIXTimestamp(origStr)
		if oerr != nil {
			e.sendSessionReject(m, 10, fmt.Sprintf("invalid OrigSendingTime (122): %v", oerr))
			return fmt.Errorf("invalid OrigSendingTime (122): %w", oerr)
		}
		if orig.After(st) {
			e.sendSessionReject(m, 10, "OrigSendingTime (122) after SendingTime (52)")
			return fmt.Errorf("OrigSendingTime (122) after SendingTime (52)")
		}
	}
	return nil
}

func (e *FixEngine) sendSessionReject(m *fixmsg.FixMessage, rejectReason int, text string) {
	mt, _ := m.Get(fixmsg.TagMsgType)
	if mt == "3" {
		return
	}
	e.attachMu.Lock()
	hasTransport := e.Session != nil || e.Conn != nil
	e.attachMu.Unlock()
	if !hasTransport {
		return
	}
	refSeq := 0
	if s, ok := m.Get(fixmsg.TagMsgSeqNum); ok {
		if n, err := strconv.Atoi(s); err == nil && n > 0 {
			refSeq = n
		}
	}
	sender, target := e.CompIDs()
	if sender == "" {
		sender = "S"
	}
	if target == "" {
		target = "T"
	}
	rej := handler.NewRejectMessage(sender, target, refSeq, 0, mt, rejectReason, text)
	e.metrics().IncRejects(e.GetSessionID(), text)
	_ = e.SendMessage(rej)
}

func parseFIXTimestamp(v string) (time.Time, error) {
	switch len(v) {
	case 17:
		return time.Parse("20060102-15:04:05", v)
	case 21:
		return time.Parse("20060102-15:04:05.000", v)
	case 24:
		return time.Parse("20060102-15:04:05.000000", v)
	default:
		return time.Time{}, fmt.Errorf("unsupported timestamp format %q", v)
	}
}
