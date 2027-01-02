package store_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/wxcuop/gofixmsg/store"
)

func TestMmapStore_Contract(t *testing.T) {
	RunStoreContractTests(t, func() store.Store {
		return store.NewMmapStore()
	}, func(t *testing.T) string {
		return t.TempDir()
	})
}

func TestMmapStore_ReopenAndGrow(t *testing.T) {
	dir := t.TempDir()
	ms := store.NewMmapStore()
	require.NoError(t, ms.Init(dir))

	payload := bytes.Repeat([]byte("A"), 64*1024)
	for i := 1; i <= 80; i++ {
		require.NoError(t, ms.SaveMessage(&store.Message{
			BeginString:  "FIX.4.4",
			SenderCompID: "CL",
			TargetCompID: "SV",
			MsgSeqNum:    i,
			MsgType:      "D",
			Body:         payload,
			Created:      time.Now().UTC(),
		}))
	}
	require.NoError(t, ms.SaveSessionSeq("CL->SV", 80, 12))
	require.NoError(t, ms.Close())

	ms2 := store.NewMmapStore()
	require.NoError(t, ms2.Init(dir))
	defer ms2.Close()

	got, err := ms2.GetMessage("FIX.4.4", "CL", "SV", 80)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Len(t, got.Body, 64*1024)

	outSeq, inSeq, err := ms2.GetSessionSeq("CL->SV")
	require.NoError(t, err)
	require.Equal(t, 80, outSeq)
	require.Equal(t, 12, inSeq)
}

func BenchmarkMmapStoreSaveMessage(b *testing.B) {
	ms := store.NewMmapStore()
	if err := ms.Init(b.TempDir()); err != nil {
		b.Fatal(err)
	}
	defer ms.Close()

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
		if err := ms.SaveMessage(msg); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMmapStoreSaveSessionSeq(b *testing.B) {
	ms := store.NewMmapStore()
	if err := ms.Init(b.TempDir()); err != nil {
		b.Fatal(err)
	}
	defer ms.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := ms.SaveSessionSeq("FIX.4.4:CL:SV", i+1, i); err != nil {
			b.Fatal(err)
		}
	}
}
