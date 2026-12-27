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
