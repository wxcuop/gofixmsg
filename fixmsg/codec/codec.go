// Package codec implements the FIX wire-format codec.
//
// Use [New] to create a [Codec] with or without a spec.
// Without a spec, repeating groups are not parsed.
package codec

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"

	"github.com/wxcuop/gofixmsg/fixmsg"
	"github.com/wxcuop/gofixmsg/fixmsg/spec"
)

const (
	// SOH is the standard FIX field separator (ASCII 0x01).
	SOH = '\x01'
	// Delimiter separates tag from value within a field.
	Delimiter = '='
)

// Codec parses and serialises FIX messages.
// It implements [fixmsg.Codec] and can be stored in [fixmsg.FixMessage.Codec].
type Codec struct {
	Spec      *spec.FixSpec
	Separator byte
	noGroups  bool
}

// New returns a Codec using the provided spec (may be nil).
func New(s *spec.FixSpec) *Codec {
	return &Codec{Spec: s, Separator: SOH}
}

// NewNoGroups returns a Codec that never parses repeating groups.
func NewNoGroups() *Codec {
	return &Codec{Separator: SOH, noGroups: true}
}

// WithSeparator returns a copy of c that uses sep instead of SOH.
func (c *Codec) WithSeparator(sep byte) *Codec {
	cp := *c
	cp.Separator = sep
	return &cp
}

// Parse creates a [fixmsg.FixMessage] from FIX wire-format bytes.
func (c *Codec) Parse(buf []byte) (*fixmsg.FixMessage, error) {
	sep := c.Separator
	if sep == 0 {
		sep = SOH
	}
	var stackBuf [32]rawField
	pairs, err := tokeniseInto(stackBuf[:0], buf, Delimiter, sep)
	if err != nil {
		return nil, fmt.Errorf("codec: parse: %w", err)
	}
	if len(pairs) == 0 {
		return fixmsg.NewFixMessage(), nil
	}

	var msgSpec *spec.MessageSpec
	if !c.noGroups && c.Spec != nil {
		limit := len(pairs)
		if limit > 6 {
			limit = 6
		}
		for _, p := range pairs[:limit] {
			if p.validTag && p.tag == 35 {
				msgSpec = c.Spec.MessageByType(p.val)
				break
			}
		}
	}

	msg := fixmsg.NewFixMessage()
	msg.FixFragment = make(fixmsg.FixFragment, len(pairs))
	if msgSpec == nil || c.noGroups {
		for _, p := range pairs {
			if !p.validTag {
				continue
			}
			msg.Set(p.tag, p.val)
		}
		return msg, nil
	}

	i := 0
	for i < len(pairs) {
		if !pairs[i].validTag {
			i++
			continue
		}
		tag := pairs[i].tag
		value := pairs[i].val
		if grpSpec, ok := msgSpec.Groups[tag]; ok {
			count, err := strconv.Atoi(value)
			if err != nil {
				return nil, fmt.Errorf("codec: parse group %d count: %w", tag, err)
			}
			rg := fixmsg.NewRepeatingGroup(tag)
			rg.FirstTag = grpSpec.FirstTag
			i++
			var errGrp error
			i, _, errGrp = parseGroup(pairs, i, rg, grpSpec, count)
			if errGrp != nil {
				return nil, errGrp
			}
			msg.SetGroup(tag, rg)
		} else {
			msg.Set(tag, value)
			i++
		}
	}
	return msg, nil
}

func parseGroup(pairs []rawField, offset int, rg *fixmsg.RepeatingGroup, grpSpec *spec.GroupSpec, count int) (int, int, error) {
	if count < 0 {
		return offset, 0, fmt.Errorf("codec: negative group %d count: %d", rg.NumberTag, count)
	}
	if count == 0 {
		return offset, 0, nil
	}
	firstTag := grpSpec.FirstTag
	var current fixmsg.FixFragment
	for offset < len(pairs) {
		if !pairs[offset].validTag {
			break
		}
		tag := pairs[offset].tag
		value := pairs[offset].val
		if tag == firstTag {
			if current != nil {
				rg.Members = append(rg.Members, current)
				current = nil
			}
			if rg.Len() >= count {
				break
			}
			current = make(fixmsg.FixFragment)
			current.Set(tag, value)
			offset++
			continue
		}
		if current == nil {
			break
		}
		if _, inGroup := grpSpec.Tags[tag]; !inGroup {
			break
		}
		if subSpec, ok := grpSpec.NestedGroups[tag]; ok {
			subCount, err := strconv.Atoi(value)
			if err != nil {
				return offset, rg.Len(), fmt.Errorf("codec: parse sub-group %d count: %w", tag, err)
			}
			subRG := fixmsg.NewRepeatingGroup(tag)
			subRG.FirstTag = subSpec.FirstTag
			offset++
			var errSub error
			offset, _, errSub = parseGroup(pairs, offset, subRG, subSpec, subCount)
			if errSub != nil {
				return offset, rg.Len(), errSub
			}
			current.SetGroup(tag, subRG)
		} else {
			current.Set(tag, value)
			offset++
		}
	}
	if current != nil {
		rg.Members = append(rg.Members, current)
	}
	return offset, rg.Len(), nil
}

// Serialise converts msg to FIX wire-format bytes.
func (c *Codec) Serialise(msg *fixmsg.FixMessage) ([]byte, error) {
	sep := c.Separator
	if sep == 0 {
		sep = SOH
	}
	buf := make([]byte, 0, len(msg.FixFragment)*16)
	var err error
	for _, tag := range sortedTagsOf(msg.FixFragment) {
		buf, err = appendVal(buf, tag, msg.FixFragment[tag], sep)
		if err != nil {
			return nil, fmt.Errorf("codec: serialise tag %d: %w", tag, err)
		}
	}
	return buf, nil
}

func appendVal(dst []byte, tag int, val any, sep byte) ([]byte, error) {
	switch v := val.(type) {
	case string:
		dst = strconv.AppendInt(dst, int64(tag), 10)
		dst = append(dst, Delimiter)
		dst = append(dst, v...)
		dst = append(dst, sep)
	case *fixmsg.RepeatingGroup:
		dst = strconv.AppendInt(dst, int64(tag), 10)
		dst = append(dst, Delimiter)
		dst = strconv.AppendInt(dst, int64(v.Len()), 10)
		dst = append(dst, sep)
		for _, member := range v.Members {
			var err error
			if v.FirstTag != 0 {
				if fv, ok := member[v.FirstTag]; ok {
					dst, err = appendVal(dst, v.FirstTag, fv, sep)
					if err != nil {
						return nil, err
					}
				}
			}
			for _, mt := range sortedTagsOf(member) {
				if mt == v.FirstTag {
					continue
				}
				dst, err = appendVal(dst, mt, member[mt], sep)
				if err != nil {
					return nil, err
				}
			}
		}
	default:
		return nil, fmt.Errorf("unsupported value type %T for tag %d", val, tag)
	}
	return dst, nil
}

type rawField struct {
	tag      int
	val      string
	validTag bool
}

func tokeniseInto(pairs []rawField, buf []byte, delimiter, separator byte) ([]rawField, error) {
	if len(buf) == 0 {
		return pairs, nil
	}
	pos := 0
	expectDataTag := 0
	expectDataLen := 0
	for pos < len(buf) {
		if expectDataTag != 0 {
			eq := bytes.IndexByte(buf[pos:], delimiter)
			if eq >= 0 {
				tag, ok := parseTagBytes(buf[pos : pos+eq])
				if ok && tag == expectDataTag && pos+eq+1+expectDataLen <= len(buf) {
					valStart := pos + eq + 1
					pairs = append(pairs, rawField{
						tag:      tag,
						val:      string(buf[valStart : valStart+expectDataLen]),
						validTag: true,
					})
					pos = valStart + expectDataLen
					if pos < len(buf) && buf[pos] == separator {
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
		end := bytes.IndexByte(buf[pos:], separator)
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
		eq := bytes.IndexByte(field, delimiter)
		if eq < 0 {
			return nil, fmt.Errorf("malformed field (no %q): %q", delimiter, string(field))
		}
		tag, ok := parseTagBytes(field[:eq])
		val := string(field[eq+1:])
		pairs = append(pairs, rawField{
			tag:      tag,
			val:      val,
			validTag: ok,
		})
		if ok {
			if dataTag, isLen := fixmsg.LengthDataPairs[tag]; isLen {
				if n, err := strconv.Atoi(val); err == nil && n >= 0 {
					expectDataTag = dataTag
					expectDataLen = n
				}
			}
		}
	}
	return pairs, nil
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

func sortedTagsOf(f fixmsg.FixFragment) []int {
	tags := f.AllTags()
	sort.Slice(tags, func(i, j int) bool {
		return tagKey(tags[i]) < tagKey(tags[j])
	})
	return tags
}

var trailerOrder = map[int]int{93: 1<<30 - 3, 89: 1<<30 - 2, 10: 1<<30 - 1}

func tagKey(t int) int {
	if k, ok := trailerOrder[t]; ok {
		return k
	}
	if k, ok := fixmsg.HeaderSortMap[t]; ok {
		return k
	}
	return len(fixmsg.HeaderTags) + t
}
