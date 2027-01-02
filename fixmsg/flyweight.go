package fixmsg

import (
	"bytes"
	"fmt"
	"strconv"
)

const encoderHeadroom = 32

// MessageView is a zero-allocation flyweight view over raw FIX wire bytes.
// All returned []byte slices alias the underlying buffer.
type MessageView struct {
	raw []byte
}

// ParseView wraps raw FIX wire bytes in a zero-allocation MessageView.
func ParseView(raw []byte) MessageView {
	return MessageView{raw: raw}
}

// Raw returns the underlying wire-format byte slice.
func (v MessageView) Raw() []byte {
	return v.raw
}

// ForEach iterates over every tag/value pair in v without heap allocations.
// Supports binary DATA/LENGTH fields containing embedded SOH (0x01) bytes.
// Iteration stops early if fn returns false.
func (v MessageView) ForEach(fn func(tag int, val []byte) bool) error {
	buf := v.raw
	pos := 0
	expectDataTag := 0
	expectDataLen := 0
	for pos < len(buf) {
		if expectDataTag != 0 {
			eq := bytes.IndexByte(buf[pos:], '=')
			if eq >= 0 {
				tag, ok := parseTagBytes(buf[pos : pos+eq])
				if ok && tag == expectDataTag && pos+eq+1+expectDataLen <= len(buf) {
					valStart := pos + eq + 1
					val := buf[valStart : valStart+expectDataLen]
					pos = valStart + expectDataLen
					if pos < len(buf) && buf[pos] == '\x01' {
						pos++
					}
					expectDataTag = 0
					expectDataLen = 0
					if !fn(tag, val) {
						return nil
					}
					continue
				}
			}
			expectDataTag = 0
			expectDataLen = 0
		}

		end := bytes.IndexByte(buf[pos:], '\x01')
		var field []byte
		if end < 0 {
			field = buf[pos:]
			pos = len(buf)
		} else {
			field = buf[pos : pos+end]
			pos += end + 1
		}
		if len(field) == 0 {
			continue
		}
		eq := bytes.IndexByte(field, '=')
		if eq < 0 {
			return fmt.Errorf("fixmsg: malformed field (no '=')")
		}
		tag, ok := parseTagBytes(field[:eq])
		if !ok {
			continue
		}
		val := field[eq+1:]
		if dataTag, isLen := LengthDataPairs[tag]; isLen {
			if n, nOk := parseTagBytes(val); nOk {
				expectDataTag = dataTag
				expectDataLen = n
			}
		}
		if !fn(tag, val) {
			return nil
		}
	}
	return nil
}

// Get returns the zero-copy []byte value for tag, or (nil, false) if absent.
func (v MessageView) Get(tag int) ([]byte, bool) {
	var found []byte
	var ok bool
	_ = v.ForEach(func(t int, val []byte) bool {
		if t == tag {
			found = val
			ok = true
			return false
		}
		return true
	})
	return found, ok
}

// MsgType returns the MsgType (tag 35) bytes, or nil if absent.
func (v MessageView) MsgType() []byte {
	b, _ := v.Get(TagMsgType)
	return b
}

// SeqNum returns the parsed MsgSeqNum (tag 34), or (0, false) if absent/invalid.
func (v MessageView) SeqNum() (int, bool) {
	b, ok := v.Get(TagMsgSeqNum)
	if !ok {
		return 0, false
	}
	return parseTagBytes(b)
}

// VerifyChecksum validates the FIX CheckSum (tag 10) without heap allocations.
func (v MessageView) VerifyChecksum() bool {
	idx := bytes.LastIndex(v.raw, []byte("\x0110="))
	if idx < 0 || idx+8 > len(v.raw) || v.raw[idx+7] != '\x01' {
		return false
	}
	sum := 0
	for _, b := range v.raw[:idx+1] {
		sum += int(b)
	}
	chk := sum % 256
	return v.raw[idx+4] == '0'+byte(chk/100) &&
		v.raw[idx+5] == '0'+byte((chk/10)%10) &&
		v.raw[idx+6] == '0'+byte(chk%10)
}

// WireEncoder is a reusable zero-allocation FIX wire-format encoder.
// Call Reset, Add* methods, and Finish to obtain the framed wire slice.
type WireEncoder struct {
	buf         []byte
	beginString string
}

// NewWireEncoder returns a WireEncoder pre-allocated to initialCap bytes.
func NewWireEncoder(initialCap int) *WireEncoder {
	if initialCap < encoderHeadroom+64 {
		initialCap = encoderHeadroom + 256
	}
	return &WireEncoder{
		buf: make([]byte, encoderHeadroom, initialCap),
	}
}

// Reset prepares the encoder for a new message with BeginString (8) and MsgType (35).
func (e *WireEncoder) Reset(beginString, msgType string) {
	if cap(e.buf) < encoderHeadroom+64 {
		e.buf = make([]byte, encoderHeadroom, encoderHeadroom+256)
	} else {
		e.buf = e.buf[:encoderHeadroom]
	}
	e.beginString = beginString
	e.AddString(TagMsgType, msgType)
}

// AddString appends "<tag>=<val>\x01" to the message body.
func (e *WireEncoder) AddString(tag int, val string) {
	e.buf = strconv.AppendInt(e.buf, int64(tag), 10)
	e.buf = append(e.buf, '=')
	e.buf = append(e.buf, val...)
	e.buf = append(e.buf, '\x01')
}

// AddBytes appends "<tag>=<val>\x01" to the message body.
func (e *WireEncoder) AddBytes(tag int, val []byte) {
	e.buf = strconv.AppendInt(e.buf, int64(tag), 10)
	e.buf = append(e.buf, '=')
	e.buf = append(e.buf, val...)
	e.buf = append(e.buf, '\x01')
}

// AddInt appends "<tag>=<val>\x01" to the message body.
func (e *WireEncoder) AddInt(tag int, val int64) {
	e.buf = strconv.AppendInt(e.buf, int64(tag), 10)
	e.buf = append(e.buf, '=')
	e.buf = strconv.AppendInt(e.buf, val, 10)
	e.buf = append(e.buf, '\x01')
}

// AddRawData appends "<lenTag>=<len(data)>\x01<dataTag>=<data>\x01" to the body.
func (e *WireEncoder) AddRawData(lenTag, dataTag int, data []byte) {
	e.AddInt(lenTag, int64(len(data)))
	e.AddBytes(dataTag, data)
}

// Finish prepends "8=<BeginString>\x019=<BodyLength>\x01", appends "10=<CheckSum>\x01",
// and returns the complete framed FIX wire slice aliasing the encoder's buffer.
func (e *WireEncoder) Finish() []byte {
	bodyLen := len(e.buf) - encoderHeadroom
	var pfx [encoderHeadroom]byte
	p := pfx[:0]
	p = append(p, '8', '=')
	p = append(p, e.beginString...)
	p = append(p, '\x01', '9', '=')
	p = strconv.AppendInt(p, int64(bodyLen), 10)
	p = append(p, '\x01')

	start := encoderHeadroom - len(p)
	copy(e.buf[start:encoderHeadroom], p)

	chk := 0
	for _, b := range e.buf[start:] {
		chk += int(b)
	}
	chkMod := chk % 256
	e.buf = append(e.buf,
		'1', '0', '=',
		'0'+byte(chkMod/100),
		'0'+byte((chkMod/10)%10),
		'0'+byte(chkMod%10),
		'\x01',
	)
	return e.buf[start:]
}
