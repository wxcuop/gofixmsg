package codec_test

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/codec"
)

// RunCodecContractTests verifies that any fixmsg.Codec implementation
// satisfies the Serialise/Parse round-trip and error contracts.
func RunCodecContractTests(t *testing.T, c fixmsg.Codec) {
	t.Helper()

	t.Run("round-trip scalar fields", func(t *testing.T) {
		msg := fixmsg.NewFixMessageFromMap(map[int]string{
			fixmsg.TagBeginString:  "FIX.4.4",
			fixmsg.TagMsgType:      "D",
			fixmsg.TagSenderCompID: "SENDER",
			fixmsg.TagTargetCompID: "TARGET",
			fixmsg.TagMsgSeqNum:    "1",
			fixmsg.TagSymbol:       "AAPL",
		})
		msg.SetLenAndChecksum()

		wire, err := c.Serialise(msg)
		require.NoError(t, err)

		parsed, err := c.Parse(wire)
		require.NoError(t, err)
		for _, tag := range []int{fixmsg.TagBeginString, fixmsg.TagMsgType, fixmsg.TagSenderCompID, fixmsg.TagTargetCompID, fixmsg.TagSymbol} {
			want, _ := msg.Get(tag)
			got, ok := parsed.Get(tag)
			require.True(t, ok, "missing tag %d", tag)
			require.Equal(t, want, got)
		}
	})

	t.Run("empty buffer parses cleanly", func(t *testing.T) {
		parsed, err := c.Parse(nil)
		require.NoError(t, err)
		require.NotNil(t, parsed)
	})

	t.Run("malformed field returns error", func(t *testing.T) {
		_, err := c.Parse([]byte("8=FIX.4.4\x01BADFIELD\x01"))
		require.Error(t, err)
	})
}

func TestCodecs_Contract(t *testing.T) {
	t.Run("New(nil)", func(t *testing.T) {
		RunCodecContractTests(t, codec.New(nil))
	})
	t.Run("NewNoGroups()", func(t *testing.T) {
		RunCodecContractTests(t, codec.NewNoGroups())
	})
}
