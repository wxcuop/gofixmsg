package engine_test

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/engine"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
	"github.com/wxcuop/gofixmsg/network"
	"github.com/wxcuop/gofixmsg/state"
	"github.com/wxcuop/gofixmsg/store"
)

func TestEngineConnect(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	defer ln.Close()
	addr := ln.Addr().String()
	// accept in background
	go func() {
		c, err := ln.Accept()
		if err != nil {
			return
		}
		defer c.Close()
		// wait a bit
		time.Sleep(10 * time.Millisecond)
	}()
	init := network.NewInitiator(addr)
	e := engine.NewFixEngine(init)
	require.NoError(t, e.Connect())
	defer e.Close()
}

func TestEngineSendMessagePersistsToStore(t *testing.T) {
	local, peer := net.Pipe()
	defer local.Close()
	defer peer.Close()

	go func() {
		buf := make([]byte, 4096)
		_, _ = peer.Read(buf)
	}()

	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()

	e := engine.NewFixEngine(nil)
	e.SenderCompID = "CL"
	e.TargetCompID = "SV"
	e.Conn = local
	e.Store = st

	m := fixmsg.NewFixMessageFromMap(map[int]string{
		fixmsg.TagBeginString: "FIX.4.4",
		fixmsg.TagMsgType:     "D",
		fixmsg.TagMsgSeqNum:   "7",
	})
	require.NoError(t, e.SendMessage(m))

	got, err := st.GetMessage("FIX.4.4", "CL", "SV", 7)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, "D", got.MsgType)
	require.Contains(t, string(got.Body), "34=7\x01")
}

func TestEngineSetSpecWiresCodecAndValidator(t *testing.T) {
	xmlSpec := []byte(`
<fix major="4" minor="4" type="FIX">
  <messages>
    <message name="Heartbeat" msgtype="0">
      <field name="TestReqID" required="N"/>
    </message>
  </messages>
  <components></components>
  <fields>
    <field number="8" name="BeginString" type="STRING"/>
    <field number="9" name="BodyLength" type="LENGTH"/>
    <field number="10" name="CheckSum" type="STRING"/>
    <field number="34" name="MsgSeqNum" type="SEQNUM"/>
    <field number="35" name="MsgType" type="STRING"/>
    <field number="49" name="SenderCompID" type="STRING"/>
    <field number="52" name="SendingTime" type="UTCTIMESTAMP"/>
    <field number="56" name="TargetCompID" type="STRING"/>
    <field number="112" name="TestReqID" type="STRING"/>
  </fields>
</fix>`)
	s, err := spec.LoadBytes(xmlSpec)
	require.NoError(t, err)

	st := store.NewSQLiteStore()
	require.NoError(t, st.Init(":memory:"))
	defer st.Close()

	e := engine.NewFixEngine(nil)
	e.SetupComponents(state.NewStateMachine(), st)
	e.SetSpec(s)

	// Missing mandatory tags should fail validation once SetSpec wired ValidateMessage
	bad := fixmsg.NewFixMessageFromMap(map[int]string{fixmsg.TagMsgType: "0"})
	require.Error(t, e.HandleIncoming(bad))
}
