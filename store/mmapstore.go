package store

import (
	"encoding/binary"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	mmapMagic      uint32 = 0x4649584D // "FIXM"
	mmapHeaderSize        = 32
	mmapInitMsgCap        = 4 * 1024 * 1024
	mmapInitSeqCap        = 64 * 1024
)

// MmapStore is a high-throughput binary memory-mapped Store implementation.
// Messages are stored in messages.bin with a 32-byte binary header and indexed
// by offset; sequence numbers are stored in fixed 256-byte slots in seqnums.bin.
type MmapStore struct {
	mu        sync.RWMutex
	dir       string
	msgRegion *mmapRegion
	seqRegion *mmapRegion
	writeOff  int
	offsets   map[fileMsgKey]int
	seqs      map[string]fileSeqPair
	seqSlots  map[string]int
	inited    bool
}

// NewMmapStore returns an uninitialized MmapStore. Call Init(dir) before use.
func NewMmapStore() *MmapStore {
	return &MmapStore{}
}

// Init opens or creates messages.bin and seqnums.bin in dir and rebuilds in-memory indexes.
func (m *MmapStore) Init(dir string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if dir == "" {
		return errors.New("mmapstore: empty directory path")
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}

	msgReg, err := openMmapRegion(filepath.Join(dir, "messages.bin"), mmapInitMsgCap)
	if err != nil {
		return err
	}
	seqReg, err := openMmapRegion(filepath.Join(dir, "seqnums.bin"), mmapInitSeqCap)
	if err != nil {
		_ = msgReg.close()
		return err
	}

	offsets, writeOff := scanMmapMessages(msgReg.bytes())
	seqs, seqSlots := scanMmapSeqs(seqReg.bytes())

	m.dir = dir
	m.msgRegion = msgReg
	m.seqRegion = seqReg
	m.writeOff = writeOff
	m.offsets = offsets
	m.seqs = seqs
	m.seqSlots = seqSlots
	m.inited = true
	return nil
}

func scanMmapMessages(buf []byte) (map[fileMsgKey]int, int) {
	offsets := make(map[fileMsgKey]int)
	off := 0
	for off+mmapHeaderSize <= len(buf) {
		magic := binary.LittleEndian.Uint32(buf[off : off+4])
		if magic != mmapMagic {
			break
		}
		seqNum := int(binary.LittleEndian.Uint32(buf[off+4 : off+8]))
		bLen := int(binary.LittleEndian.Uint16(buf[off+8 : off+10]))
		sLen := int(binary.LittleEndian.Uint16(buf[off+10 : off+12]))
		tLen := int(binary.LittleEndian.Uint16(buf[off+12 : off+14]))
		mtLen := int(binary.LittleEndian.Uint16(buf[off+14 : off+16]))
		bodyLen := int(binary.LittleEndian.Uint32(buf[off+16 : off+20]))
		total := mmapHeaderSize + bLen + sLen + tLen + mtLen + bodyLen
		if off+total > len(buf) {
			break
		}
		p := off + mmapHeaderSize
		key := fileMsgKey{
			BeginString:  string(buf[p : p+bLen]),
			SenderCompID: string(buf[p+bLen : p+bLen+sLen]),
			TargetCompID: string(buf[p+bLen+sLen : p+bLen+sLen+tLen]),
			MsgSeqNum:    seqNum,
		}
		offsets[key] = off
		off += total
	}
	return offsets, off
}

func scanMmapSeqs(buf []byte) (map[string]fileSeqPair, map[string]int) {
	seqs := make(map[string]fileSeqPair)
	slots := make(map[string]int)
	for slot := 0; (slot+1)*seqRecordSize <= len(buf); slot++ {
		rec := buf[slot*seqRecordSize : (slot+1)*seqRecordSize]
		if rec[255] != '\n' {
			continue
		}
		outSeq, err1 := strconv.Atoi(strings.TrimSpace(string(rec[0:10])))
		inSeq, err2 := strconv.Atoi(strings.TrimSpace(string(rec[11:21])))
		sid := strings.TrimRight(string(rec[22:255]), " \x00")
		if err1 == nil && err2 == nil && sid != "" {
			seqs[sid] = fileSeqPair{OutSeq: outSeq, InSeq: inSeq}
			slots[sid] = slot
		}
	}
	return seqs, slots
}

// SaveMessage writes msg into the memory-mapped messages.bin region.
func (m *MmapStore) SaveMessage(msg *Message) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.inited || m.msgRegion == nil {
		return errors.New("mmapstore: not initialized")
	}
	if msg == nil {
		return errors.New("mmapstore: nil message")
	}
	created := msg.Created
	if created.IsZero() {
		created = time.Now().UTC()
	}

	bLen := len(msg.BeginString)
	sLen := len(msg.SenderCompID)
	tLen := len(msg.TargetCompID)
	mtLen := len(msg.MsgType)
	bodyLen := len(msg.Body)
	total := mmapHeaderSize + bLen + sLen + tLen + mtLen + bodyLen

	off := m.writeOff
	if off+total > len(m.msgRegion.bytes()) {
		if err := m.msgRegion.grow(off + total); err != nil {
			return err
		}
	}

	buf := m.msgRegion.bytes()
	p := off + mmapHeaderSize
	copy(buf[p:], msg.BeginString)
	p += bLen
	copy(buf[p:], msg.SenderCompID)
	p += sLen
	copy(buf[p:], msg.TargetCompID)
	p += tLen
	copy(buf[p:], msg.MsgType)
	p += mtLen
	copy(buf[p:], msg.Body)

	binary.LittleEndian.PutUint32(buf[off+4:off+8], uint32(msg.MsgSeqNum))
	binary.LittleEndian.PutUint16(buf[off+8:off+10], uint16(bLen))
	binary.LittleEndian.PutUint16(buf[off+10:off+12], uint16(sLen))
	binary.LittleEndian.PutUint16(buf[off+12:off+14], uint16(tLen))
	binary.LittleEndian.PutUint16(buf[off+14:off+16], uint16(mtLen))
	binary.LittleEndian.PutUint32(buf[off+16:off+20], uint32(bodyLen))
	binary.LittleEndian.PutUint64(buf[off+20:off+28], uint64(created.UnixNano()))
	binary.LittleEndian.PutUint32(buf[off+28:off+32], 0)
	// Write magic last so incomplete writes are ignored on recovery.
	binary.LittleEndian.PutUint32(buf[off:off+4], mmapMagic)
	if err := m.msgRegion.flush(off, total); err != nil {
		return err
	}

	key := fileMsgKey{
		BeginString:  msg.BeginString,
		SenderCompID: msg.SenderCompID,
		TargetCompID: msg.TargetCompID,
		MsgSeqNum:    msg.MsgSeqNum,
	}
	m.offsets[key] = off
	m.writeOff = off + total
	return nil
}

// GetMessage retrieves a previously saved message by (begin, sender, target, seq).
func (m *MmapStore) GetMessage(begin, sender, target string, seq int) (*Message, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if !m.inited || m.msgRegion == nil {
		return nil, errors.New("mmapstore: not initialized")
	}
	key := fileMsgKey{
		BeginString:  begin,
		SenderCompID: sender,
		TargetCompID: target,
		MsgSeqNum:    seq,
	}
	off, ok := m.offsets[key]
	if !ok {
		return nil, nil
	}
	buf := m.msgRegion.bytes()
	bLen := int(binary.LittleEndian.Uint16(buf[off+8 : off+10]))
	sLen := int(binary.LittleEndian.Uint16(buf[off+10 : off+12]))
	tLen := int(binary.LittleEndian.Uint16(buf[off+12 : off+14]))
	mtLen := int(binary.LittleEndian.Uint16(buf[off+14 : off+16]))
	bodyLen := int(binary.LittleEndian.Uint32(buf[off+16 : off+20]))
	tsNano := int64(binary.LittleEndian.Uint64(buf[off+20 : off+28]))

	p := off + mmapHeaderSize
	out := &Message{
		BeginString:  string(buf[p : p+bLen]),
		SenderCompID: string(buf[p+bLen : p+bLen+sLen]),
		TargetCompID: string(buf[p+bLen+sLen : p+bLen+sLen+tLen]),
		MsgSeqNum:    seq,
		MsgType:      string(buf[p+bLen+sLen+tLen : p+bLen+sLen+tLen+mtLen]),
		Body:         append([]byte(nil), buf[p+bLen+sLen+tLen+mtLen:p+bLen+sLen+tLen+mtLen+bodyLen]...),
		Created:      time.Unix(0, tsNano).UTC(),
	}
	return out, nil
}

// SaveSessionSeq persists sequence numbers into seqnums.bin with zero syscalls on Unix.
func (m *MmapStore) SaveSessionSeq(sessionID string, outSeq int, inSeq int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.inited || m.seqRegion == nil {
		return errors.New("mmapstore: not initialized")
	}
	m.seqs[sessionID] = fileSeqPair{OutSeq: outSeq, InSeq: inSeq}
	slot, ok := m.seqSlots[sessionID]
	if !ok {
		slot = len(m.seqSlots)
		m.seqSlots[sessionID] = slot
	}

	var rec [seqRecordSize]byte
	for i := range rec {
		rec[i] = ' '
	}
	format10Digits(rec[0:10], outSeq)
	format10Digits(rec[11:21], inSeq)
	sidBytes := sessionID
	if len(sidBytes) > 233 {
		sidBytes = sidBytes[:233]
	}
	copy(rec[22:255], sidBytes)
	rec[255] = '\n'

	return m.seqRegion.writeAt(slot*seqRecordSize, rec[:])
}

// GetSessionSeq returns the last stored sequence numbers for sessionID (0, 0, nil if absent).
func (m *MmapStore) GetSessionSeq(sessionID string) (int, int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if !m.inited {
		return 0, 0, errors.New("mmapstore: not initialized")
	}
	pair, ok := m.seqs[sessionID]
	if !ok {
		return 0, 0, nil
	}
	return pair.OutSeq, pair.InSeq, nil
}

// Close unmaps and closes both memory-mapped files.
func (m *MmapStore) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if !m.inited {
		return nil
	}
	m.inited = false
	var err error
	if m.msgRegion != nil {
		err = m.msgRegion.close()
		m.msgRegion = nil
	}
	if m.seqRegion != nil {
		if serr := m.seqRegion.close(); err == nil {
			err = serr
		}
		m.seqRegion = nil
	}
	return err
}
