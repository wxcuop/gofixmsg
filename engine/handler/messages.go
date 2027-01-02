package handler

import (
	"strconv"

	"github.com/wxcuop/gofixmsg/fixmsg"
)

// NewLogonMessage creates a minimal FIX Logon message (MsgType=A).
func NewLogonMessage(sender, target string) *fixmsg.FixMessage {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "A",
		49: sender,
		56: target,
	})
	m.SetLenAndChecksum()
	return m
}

// NewLogoutMessage creates a minimal FIX Logout message (MsgType=5).
func NewLogoutMessage(sender, target string) *fixmsg.FixMessage {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "5",
		49: sender,
		56: target,
	})
	m.SetLenAndChecksum()
	return m
}

// NewHeartbeatMessage creates a minimal FIX Heartbeat message (MsgType=0).
func NewHeartbeatMessage(sender, target string) *fixmsg.FixMessage {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "0",
		49: sender,
		56: target,
	})
	m.SetLenAndChecksum()
	return m
}

// NewSequenceResetMessage creates a SequenceReset message (MsgType=4).
func NewSequenceResetMessage(sender, target string, newSeq int, gapFill bool) *fixmsg.FixMessage {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "4",
		49: sender,
		56: target,
		36: strconv.Itoa(newSeq),
	})
	if gapFill {
		m.Set(123, "Y")
	}
	m.SetLenAndChecksum()
	return m
}

// NewResendRequestMessage creates a ResendRequest message (MsgType=2).
func NewResendRequestMessage(sender, target string, beginSeq, endSeq int) *fixmsg.FixMessage {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "2",
		49: sender,
		56: target,
		7:  strconv.Itoa(beginSeq),
		16: strconv.Itoa(endSeq),
	})
	m.SetLenAndChecksum()
	return m
}

// NewRejectMessage creates a Session Reject message (MsgType=3).
func NewRejectMessage(sender, target string, refSeqNum, refTagID int, refMsgType string, rejectReason int, text string) *fixmsg.FixMessage {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "3",
		49: sender,
		56: target,
	})
	if refSeqNum > 0 {
		m.Set(45, strconv.Itoa(refSeqNum))
	}
	if refTagID > 0 {
		m.Set(371, strconv.Itoa(refTagID))
	}
	if refMsgType != "" {
		m.Set(372, refMsgType)
	}
	if rejectReason >= 0 {
		m.Set(373, strconv.Itoa(rejectReason))
	}
	if text != "" {
		m.Set(58, text)
	}
	m.SetLenAndChecksum()
	return m
}

// NewBusinessMessageRejectMessage creates a BusinessMessageReject message (MsgType=j).
func NewBusinessMessageRejectMessage(sender, target string, refSeqNum int, refMsgType string, rejectReason int, text string) *fixmsg.FixMessage {
	m := fixmsg.NewFixMessageFromMap(map[int]string{
		8:  "FIX.4.4",
		35: "j",
		49: sender,
		56: target,
	})
	if refSeqNum > 0 {
		m.Set(45, strconv.Itoa(refSeqNum))
	}
	if refMsgType != "" {
		m.Set(372, refMsgType)
	}
	if rejectReason >= 0 {
		m.Set(380, strconv.Itoa(rejectReason))
	}
	if text != "" {
		m.Set(58, text)
	}
	m.SetLenAndChecksum()
	return m
}
