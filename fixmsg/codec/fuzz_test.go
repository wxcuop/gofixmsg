package codec_test

import (
	"testing"

	"github.com/wxcuop/gofixmsg/fixmsg/codec"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
)

func FuzzCodecParse(f *testing.F) {
	seeds := [][]byte{
		[]byte("8=FIX.4.4\x0135=D\x0149=CL\x0156=SV\x0134=1\x01453=2\x01448=A\x01447=D\x01452=1\x01448=B\x01447=D\x01452=3\x0110=000\x01"),
		[]byte("8=FIX.4.4\x0135=D\x01453=-1\x0110=000\x01"),
		[]byte("8=FIX.4.4\x0135=D\x01453=999999999\x01448=A\x0110=000\x01"),
		[]byte("missing_equals"),
		[]byte(""),
		[]byte("\x01\x01=\x01"),
	}
	for _, s := range seeds {
		f.Add(s)
	}

	testSpec := &spec.FixSpec{
		MessagesByType: map[string]*spec.MessageSpec{
			"D": {
				MsgType: "D",
				Groups: map[int]*spec.GroupSpec{
					453: {
						NumberTag: 453,
						FirstTag:  448,
						Tags:      map[int]struct{}{448: {}, 447: {}, 452: {}},
					},
				},
			},
		},
	}

	cNoGrp := codec.NewNoGroups()
	cSpec := codec.New(testSpec)

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 16*1024 {
			return
		}
		if m1, err := cNoGrp.Parse(data); err == nil && m1 != nil {
			_, _ = cNoGrp.Serialise(m1)
		}
		if m2, err := cSpec.Parse(data); err == nil && m2 != nil {
			_, _ = cSpec.Serialise(m2)
		}
	})
}
