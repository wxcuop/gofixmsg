package store_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/store"
)

func TestFileStore_Contract(t *testing.T) {
	RunStoreContractTests(t, func() store.Store {
		return store.NewFileStore()
	}, func(t *testing.T) string {
		return t.TempDir()
	})
}

func TestFileStore_ReopenPersistence(t *testing.T) {
	dir := t.TempDir()

	fs := store.NewFileStore()
	require.NoError(t, fs.Init(dir))
	require.NoError(t, fs.SaveMessage(&store.Message{
		BeginString:  "FIX.4.4",
		SenderCompID: "CL",
		TargetCompID: "SV",
		MsgSeqNum:    42,
		MsgType:      "D",
		Body:         []byte("8=FIX.4.4\x0135=D\x0134=42\x01"),
		Created:      time.Now().UTC(),
	}))
	require.NoError(t, fs.SaveSessionSeq("CL->SV", 42, 17))
	require.NoError(t, fs.Close())

	fs2 := store.NewFileStore()
	require.NoError(t, fs2.Init(dir))
	defer fs2.Close()

	got, err := fs2.GetMessage("FIX.4.4", "CL", "SV", 42)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, []byte("8=FIX.4.4\x0135=D\x0134=42\x01"), got.Body)

	outSeq, inSeq, err := fs2.GetSessionSeq("CL->SV")
	require.NoError(t, err)
	require.Equal(t, 42, outSeq)
	require.Equal(t, 17, inSeq)
}

func BenchmarkFileStoreSaveMessage(b *testing.B) {
	fs := store.NewFileStore()
	if err := fs.Init(b.TempDir()); err != nil {
		b.Fatal(err)
	}
	defer fs.Close()

	msg := &store.Message{
		BeginString:  "FIX.4.4",
		SenderCompID: "CL",
		TargetCompID: "SV",
		MsgType:      "D",
		Body:         []byte("8=FIX.4.4\x0135=D\x0155=AAPL\x01"),
		Created:      time.Now().UTC(),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		msg.MsgSeqNum = i + 1
		if err := fs.SaveMessage(msg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkSQLiteStoreSaveMessage(b *testing.B) {
	st := store.NewSQLiteStore()
	if err := st.Init(":memory:"); err != nil {
		b.Fatal(err)
	}
	defer st.Close()

	msg := &store.Message{
		BeginString:  "FIX.4.4",
		SenderCompID: "CL",
		TargetCompID: "SV",
		MsgType:      "D",
		Body:         []byte("8=FIX.4.4\x0135=D\x0155=AAPL\x01"),
		Created:      time.Now().UTC(),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		msg.MsgSeqNum = i + 1
		if err := st.SaveMessage(msg); err != nil {
			b.Fatal(err)
		}
	}
}
