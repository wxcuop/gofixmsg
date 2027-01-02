package fixmsg

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Codec is the interface that bridges [FixMessage] to its wire-format
// implementation in [fixmsg/codec]. Defining it here lets codec import fixmsg
// without creating a circular dependency.
type Codec interface {
	// Serialise converts msg to its FIX wire-format bytes.
	// The caller should call [FixMessage.SetLenAndChecksum] first.
	Serialise(msg *FixMessage) ([]byte, error)
	// Parse creates a new FixMessage from FIX wire-format bytes.
	Parse(buf []byte) (*FixMessage, error)
}

// FixMessage is the top-level FIX message type.
//
// It embeds [FixFragment] for tag storage and carries a [Codec] reference for
// wire-format operations. When Codec is nil a simple built-in serialiser is
// used that does not support repeating groups.
type FixMessage struct {
	FixFragment

	// Codec handles serialise/parse; nil uses the built-in default.
	Codec Codec

	// Time is when the message was created or received. Defaults to UTC now.
	Time time.Time
	// Direction: 0=inbound, 1=outbound, -1=unknown.
	Direction int
	// RawMessage holds the original wire bytes when parsed via LoadFix.
	RawMessage []byte
}

// NewFixMessage returns an empty FixMessage with Time set to now (UTC).
func NewFixMessage() *FixMessage {
	return &FixMessage{
		FixFragment: make(FixFragment),
		Time:        time.Now().UTC(),
		Direction:   -1,
	}
}

// NewFixMessageFromMap returns a FixMessage pre-populated from fields.
func NewFixMessageFromMap(fields map[int]string) *FixMessage {
	m := NewFixMessage()
	for k, v := range fields {
		m.Set(k, v)
	}
	return m
}

// ToWire serialises the message to FIX wire-format bytes.
// SetLenAndChecksum is called internally before serialisation.
func (m *FixMessage) ToWire() ([]byte, error) {
	if m.Codec != nil {
		m.SetLenAndChecksum()
		return m.Codec.Serialise(m)
	}
	body, err := buildBodyChecked(m)
	if err != nil {
		return nil, err
	}
	beginStr, _ := m.Get(TagBeginString)
	bodyLen := len(body)

	// Build "8=<BeginString>\x019=<BodyLength>\x01"
	prefix := make([]byte, 0, len(beginStr)+24)
	prefix = strconv.AppendInt(prefix, int64(TagBeginString), 10)
	prefix = append(prefix, '=')
	prefix = append(prefix, beginStr...)
	prefix = append(prefix, '\x01')
	prefix = strconv.AppendInt(prefix, int64(TagBodyLength), 10)
	prefix = append(prefix, '=')
	prefix = strconv.AppendInt(prefix, int64(bodyLen), 10)
	prefix = append(prefix, '\x01')

	chk := 0
	for _, b := range prefix {
		chk += int(b)
	}
	for _, b := range body {
		chk += int(b)
	}
	chkMod := chk % 256
	chkBytes := [3]byte{
		'0' + byte(chkMod/100),
		'0' + byte((chkMod/10)%10),
		'0' + byte(chkMod%10),
	}

	m.Set(TagBodyLength, strconv.Itoa(bodyLen))
	m.Set(TagCheckSum, string(chkBytes[:]))

	out := make([]byte, 0, len(prefix)+len(body)+7)
	out = append(out, prefix...)
	out = append(out, body...)
	out = append(out, '1', '0', '=')
	out = append(out, chkBytes[:]...)
	out = append(out, '\x01')
	return out, nil
}

// Reset clears all tags and resets metadata so m can be reused without reallocating.
func (m *FixMessage) Reset() {
	clear(m.FixFragment)
	m.RawMessage = m.RawMessage[:0]
	m.Direction = -1
}

// LoadFix parses buf into m, replacing any existing tags.
// Uses m.Codec when set, otherwise the built-in default (no repeating groups).
func (m *FixMessage) LoadFix(buf []byte) error {
	if m.Codec == nil {
		clear(m.FixFragment)
		if err := defaultParseInto(m, buf); err != nil {
			return fmt.Errorf("fixmsg: LoadFix: %w", err)
		}
		m.RawMessage = append(m.RawMessage[:0], buf...)
		return nil
	}
	parsed, err := m.Codec.Parse(buf)
	if err != nil {
		return fmt.Errorf("fixmsg: LoadFix: %w", err)
	}
	clear(m.FixFragment)
	for k, v := range parsed.FixFragment {
		m.FixFragment[k] = v
	}
	m.RawMessage = append(m.RawMessage[:0], buf...)
	return nil
}

// SetLenAndChecksum computes BodyLength (tag 9) and CheckSum (tag 10) and
// stores them in the message. It must be called before ToWire.
//
// Algorithm (FIX standard):
//  1. Build body bytes = all fields except tags 8, 9, 10 in canonical order.
//  2. BodyLength  = len(body bytes).
//  3. prefix      = "8=<BeginString>\x019=<BodyLength>\x01"
//  4. CheckSum    = (sum of all bytes in prefix + body) mod 256, zero-padded to 3 digits.
func (m *FixMessage) SetLenAndChecksum() {
	body := buildBody(m)

	beginStr, _ := m.Get(TagBeginString)
	bodyLen := len(body)

	prefix := make([]byte, 0, len(beginStr)+24)
	prefix = strconv.AppendInt(prefix, int64(TagBeginString), 10)
	prefix = append(prefix, '=')
	prefix = append(prefix, beginStr...)
	prefix = append(prefix, '\x01')
	prefix = strconv.AppendInt(prefix, int64(TagBodyLength), 10)
	prefix = append(prefix, '=')
	prefix = strconv.AppendInt(prefix, int64(bodyLen), 10)
	prefix = append(prefix, '\x01')

	chk := 0
	for _, b := range prefix {
		chk += int(b)
	}
	for _, b := range body {
		chk += int(b)
	}
	chkMod := chk % 256
	chkBytes := [3]byte{
		'0' + byte(chkMod/100),
		'0' + byte((chkMod/10)%10),
		'0' + byte(chkMod%10),
	}
	m.Set(TagBodyLength, strconv.Itoa(bodyLen))
	m.Set(TagCheckSum, string(chkBytes[:]))
}

// Length returns the body byte count (tag 9). Calls SetLenAndChecksum if needed.
func (m *FixMessage) Length() int {
	if v, ok := m.Get(TagBodyLength); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return len(buildBody(m))
}

// Checksum returns the three-digit checksum string (tag 10).
// Calls SetLenAndChecksum if tag 10 is not already set.
func (m *FixMessage) Checksum() string {
	if v, ok := m.Get(TagCheckSum); ok {
		return v
	}
	m.SetLenAndChecksum()
	v, _ := m.Get(TagCheckSum)
	return v
}

// TagExact returns true if the string value of tag equals value.
func (m *FixMessage) TagExact(tag int, value string, caseInsensitive bool) bool {
	mine, ok := m.Get(tag)
	if !ok {
		return false
	}
	if caseInsensitive {
		return strings.EqualFold(mine, value)
	}
	return mine == value
}

// TagContains returns true if the string value of tag contains value.
func (m *FixMessage) TagContains(tag int, value string, caseInsensitive bool) bool {
	mine, ok := m.Get(tag)
	if !ok {
		return false
	}
	if caseInsensitive {
		return strings.Contains(strings.ToLower(mine), strings.ToLower(value))
	}
	return strings.Contains(mine, value)
}

// SetOrDelete sets tag to value, or removes the tag if value is empty.
func (m *FixMessage) SetOrDelete(tag int, value string) {
	if value == "" {
		delete(m.FixFragment, tag)
	} else {
		m.Set(tag, value)
	}
}

// ---- built-in (no-spec) serialiser / parser ----

// appendField appends "tag=val\x01" to dst.
func appendField(dst []byte, tag int, val any) ([]byte, error) {
	switch v := val.(type) {
	case string:
		dst = strconv.AppendInt(dst, int64(tag), 10)
		dst = append(dst, '=')
		dst = append(dst, v...)
		dst = append(dst, '\x01')
	case *RepeatingGroup:
		dst = strconv.AppendInt(dst, int64(tag), 10)
		dst = append(dst, '=')
		dst = strconv.AppendInt(dst, int64(v.Len()), 10)
		dst = append(dst, '\x01')
		for _, member := range v.Members {
			var err error
			if v.FirstTag != 0 {
				if fv, ok := member[v.FirstTag]; ok {
					dst, err = appendField(dst, v.FirstTag, fv)
					if err != nil {
						return nil, err
					}
				}
			}
			for _, mt := range sortedTags(member) {
				if mt == v.FirstTag {
					continue
				}
				dst, err = appendField(dst, mt, member[mt])
				if err != nil {
					return nil, err
				}
			}
		}
	default:
		return nil, fmt.Errorf("fixmsg: unsupported value type for tag %d: %T", tag, val)
	}
	return dst, nil
}

// defaultParse parses a SOH-delimited FIX buffer without repeating group support.
func defaultParse(buf []byte) (*FixMessage, error) {
	m := NewFixMessage()
	if err := defaultParseInto(m, buf); err != nil {
		return nil, err
	}
	return m, nil
}

func defaultParseInto(m *FixMessage, buf []byte) error {
	if len(buf) == 0 {
		return nil
	}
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
					m.Set(tag, string(buf[valStart:valStart+expectDataLen]))
					pos = valStart + expectDataLen
					if pos < len(buf) && buf[pos] == '\x01' {
						pos++
					}
					expectDataTag = 0
					expectDataLen = 0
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
			return fmt.Errorf("fixmsg: malformed field (no '='): %q", string(field))
		}
		tag, ok := parseTagBytes(field[:eq])
		if !ok {
			// Non-integer tag; skip (spec-less parser limitation).
			continue
		}
		val := string(field[eq+1:])
		m.Set(tag, val)
		if dataTag, isLen := LengthDataPairs[tag]; isLen {
			if n, err := strconv.Atoi(val); err == nil && n >= 0 {
				expectDataTag = dataTag
				expectDataLen = n
			}
		}
	}
	return nil
}

func parseTagBytes(b []byte) (int, bool) {
	if len(b) == 0 {
		return 0, false
	}
	n := 0
	for _, c := range b {
		if c < '0' || c > '9' {
			return 0, false
		}
		n = n*10 + int(c-'0')
	}
	return n, true
}

// buildBody returns wire bytes for all fields EXCEPT tags 8, 9, 10 in
// canonical FIX order. Used for BodyLength and CheckSum calculation.
func buildBody(m *FixMessage) []byte {
	b, _ := buildBodyChecked(m)
	return b
}

func buildBodyChecked(m *FixMessage) ([]byte, error) {
	buf := make([]byte, 0, len(m.FixFragment)*16)
	var err error
	for _, tag := range sortedTags(m.FixFragment) {
		if tag == TagBeginString || tag == TagBodyLength || tag == TagCheckSum {
			continue
		}
		buf, err = appendField(buf, tag, m.FixFragment[tag])
		if err != nil {
			return nil, err
		}
	}
	return buf, nil
}

// sortedTags returns the tag numbers of f sorted in canonical FIX order.
func sortedTags(f FixFragment) []int {
	tags := make([]int, 0, len(f))
	for t := range f {
		tags = append(tags, t)
	}
	sort.Slice(tags, func(i, j int) bool {
		return tagSortKey(tags[i]) < tagSortKey(tags[j])
	})
	return tags
}
