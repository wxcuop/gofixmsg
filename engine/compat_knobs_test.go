package engine_test

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

func TestExchangeCompatKnobs(t *testing.T) {
	c1, c2 := net.Pipe()
	defer c1.Close()
	defer c2.Close()

	go func() {
		buf := make([]byte, 4096)
		for {
			if _, err := c2.Read(buf); err != nil {
				return
			}
		}
	}()

	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()

	eng := engine.NewFixEngine(nil)
	eng.SenderCompID = "CL"
	eng.TargetCompID = "SV"
	eng.EnableLastMsgSeqNumProcessed = true
	eng.DisablePersistMessages = true
	eng.DisableRequireOrigSendingTime = true
	eng.CheckCompID = true
	eng.SetMaxSendingTimeDrift(time.Minute)
	eng.SetupComponents(state.NewStateMachine(), st)
	eng.Conn = c1

	require.NoError(t, eng.SeqMgr.SetIncoming(4))

	// EnableLastMsgSeqNumProcessed stamps 369=4; DisablePersistMessages skips store
	msg := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType: "0",
	})
	require.NoError(t, eng.SendMessage(msg))
	v369, ok := msg.Get(fixmsg.TagLastMsgSeqNumProcessed)
	require.True(t, ok)
	require.Equal(t, "4", v369)

	saved, err := st.GetMessage("FIX.4.4", "CL", "SV", 1)
	require.NoError(t, err)
	require.Nil(t, saved)

	// DisableRequireOrigSendingTime allows PossDupFlag=Y without tag 122
	require.NoError(t, eng.CheckSendingTime(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagSendingTime: time.Now().UTC().Format("20060102-15:04:05.000"),
		fixmsg.TagPossDupFlag: "Y",
	})))

	// CheckCompID rejects mismatched 49/56
	err = eng.HandleIncoming(fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagMsgType:      "0",
		fixmsg.TagSenderCompID: "WRONG",
		fixmsg.TagTargetCompID: "CL",
	}))
	require.Error(t, err)
	require.Contains(t, err.Error(), "CompID mismatch")
}
