package store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wxcuop/gofixmsg/store"
)

// RunStoreContractTests verifies that any Store implementation satisfies the
// Liskov Substitution contract documented on store.Store.
func RunStoreContractTests(t *testing.T, newStore func() store.Store, initArg func(t *testing.T) string) {
	t.Helper()

	t.Run("uninitialized store returns error", func(t *testing.T) {
		st := newStore()
		require.Error(t, st.SaveMessage(&store.Message{BeginString: "FIX.4.4", SenderCompID: "S", TargetCompID: "T", MsgSeqNum: 1}))
		_, err := st.GetMessage("FIX.4.4", "S", "T", 1)
		require.Error(t, err)
		require.Error(t, st.SaveSessionSeq("sid", 1, 1))
		_, _, err = st.GetSessionSeq("sid")
		require.Error(t, err)
	})

	t.Run("message save and get round-trip", func(t *testing.T) {
		st := newStore()
		require.NoError(t, st.Init(initArg(t)))
		defer func() { _ = st.Close() }()

		msg := &store.Message{
			BeginString:  "FIX.4.4",
			SenderCompID: "SENDER",
			TargetCompID: "TARGET",
			MsgSeqNum:    7,
			MsgType:      "D",
			Body:         []byte("8=FIX.4.4\x0135=D\x01"),
			Created:      time.Now().UTC().Truncate(time.Second),
		}
		require.NoError(t, st.SaveMessage(msg))

		got, err := st.GetMessage("FIX.4.4", "SENDER", "TARGET", 7)
		require.NoError(t, err)
		require.NotNil(t, got)
		require.Equal(t, msg.MsgType, got.MsgType)
		require.Equal(t, msg.Body, got.Body)

		missing, err := st.GetMessage("FIX.4.4", "SENDER", "TARGET", 999)
		require.NoError(t, err)
		require.Nil(t, missing)
	})

	t.Run("session seq save and get round-trip", func(t *testing.T) {
		st := newStore()
		require.NoError(t, st.Init(initArg(t)))
		defer func() { _ = st.Close() }()

		out, in, err := st.GetSessionSeq("unknown")
		require.NoError(t, err)
		require.Equal(t, 0, out)
		require.Equal(t, 0, in)

		require.NoError(t, st.SaveSessionSeq("S-T", 12, 34))
		out, in, err = st.GetSessionSeq("S-T")
		require.NoError(t, err)
		require.Equal(t, 12, out)
		require.Equal(t, 34, in)

		require.NoError(t, st.SaveSessionSeq("S-T", 15, 40))
		out, in, err = st.GetSessionSeq("S-T")
		require.NoError(t, err)
		require.Equal(t, 15, out)
		require.Equal(t, 40, in)
	})
}

func TestSQLiteStore_Contract(t *testing.T) {
	RunStoreContractTests(t,
		func() store.Store { return store.NewSQLiteStore() },
		func(t *testing.T) string { return ":memory:" },
	)
}
