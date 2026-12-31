package fixtags

import (
	"sort"

	"github.com/wxcuop/gofixmsg/fixmsg"
)

var names = map[int]string{
	8:   "BeginString",
	9:   "BodyLength",
	10:  "CheckSum",
	11:  "ClOrdID",
	16:  "EndSeqNo",
	34:  "MsgSeqNum",
	35:  "MsgType",
	36:  "NewSeqNo",
	40:  "OrdType",
	43:  "PossDupFlag",
	44:  "Price",
	45:  "RefSeqNum",
	49:  "SenderCompID",
	50:  "SenderSubID",
	52:  "SendingTime",
	54:  "Side",
	55:  "Symbol",
	56:  "TargetCompID",
	57:  "TargetSubID",
	58:  "Text",
	108: "HeartBtInt",
	112: "TestReqID",
	115: "OnBehalfOf",
	122: "OrigSendTime",
	128: "DeliverTo",
	141: "ResetSeqNumFlag",
	143: "XmlData",
	145: "SecDataLen",
	212: "XmlDataLen",
	372: "RefMsgType",
	373: "SessionRejectReason",
}

// TagName returns the human-readable name for a FIX tag, or fallback if unknown.
func TagName(tag int, fallback string) string {
	if name, ok := names[tag]; ok {
		return name
	}
	return fallback
}

// SortedTags returns the tag numbers present in msg in ascending numeric order.
func SortedTags(msg *fixmsg.FixMessage) []int {
	tags := make([]int, 0, len(msg.FixFragment))
	for tag := range msg.FixFragment {
		tags = append(tags, tag)
	}
	sort.Ints(tags)
	return tags
}
