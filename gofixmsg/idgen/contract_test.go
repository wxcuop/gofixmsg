package idgen_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/wxcuop/gofixmsg/idgen"
)

// RunClOrdIDGeneratorContractTests verifies that any ClOrdIDGenerator
// implementation round-trips Encode/Decode and rejects invalid inputs.
func RunClOrdIDGeneratorContractTests(t *testing.T, gen idgen.ClOrdIDGenerator) {
	t.Helper()

	t.Run("encode decode round-trip", func(t *testing.T) {
		for _, n := range []int{0, 1, 42, 12345, 999999} {
			encoded := gen.Encode(n)
			require.NotEmpty(t, encoded)
			decoded, err := gen.Decode(encoded)
			require.NoError(t, err)
			require.Equal(t, n, decoded)
		}
	})

	t.Run("invalid input returns error", func(t *testing.T) {
		_, err := gen.Decode("not-a-valid-id")
		require.Error(t, err)
	})
}

func TestClOrdIDGenerators_Contract(t *testing.T) {
	t.Run("NumericGenerator", func(t *testing.T) {
		RunClOrdIDGeneratorContractTests(t, idgen.NewNumericGenerator())
	})
	t.Run("YMDGenerator", func(t *testing.T) {
		fixed := time.Date(2026, time.December, 26, 0, 0, 0, 0, time.UTC)
		RunClOrdIDGeneratorContractTests(t, idgen.NewYMDGenerator(func() time.Time { return fixed }))
	})
	t.Run("YMDGenerator nil Now", func(t *testing.T) {
		g := &idgen.YMDGenerator{Width: 6}
		RunClOrdIDGeneratorContractTests(t, g)
	})
}
