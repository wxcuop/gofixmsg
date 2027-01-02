package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

const seqRecordSize = 256

type fileMsgKey struct {
	BeginString  string
	SenderCompID string
	TargetCompID string
	MsgSeqNum    int
}

type fileSeqPair struct {
	OutSeq int `json:"out_seq"`
	InSeq  int `json:"in_seq"`
}

// FileStore is a high-throughput append-only file-backed Store implementation.
// Messages are appended to messages.jsonl and indexed in memory for O(1) lookup;
// sequence numbers are persisted via fixed-width 256-byte WriteAt records in seqnums.dat.
type FileStore struct {
	mu       sync.RWMutex
	dir      string
	msgFile  *os.File
	seqFile  *os.File
	msgs     map[fileMsgKey]*Message
	seqs     map[string]fileSeqPair
	seqSlots map[string]int
	inited   bool
}

// NewFileStore returns an uninitialized FileStore. Call Init(dir) before use.
func NewFileStore() *FileStore {
	return &FileStore{}
}

// Init opens or creates the store directory, replays messages.jsonl, and loads seqnums.dat.
func (f *FileStore) Init(dir string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if dir == "" {
		return errors.New("filestore: empty directory path")
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}

	msgs, err := loadMessagesJSONL(filepath.Join(dir, "messages.jsonl"))
	if err != nil {
		return err
	}

	seqDatPath := filepath.Join(dir, "seqnums.dat")
	sf, err := os.OpenFile(seqDatPath, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return err
	}

	seqs, seqSlots, err := loadSeqDat(sf)
	if err != nil {
		_ = sf.Close()
		return err
	}

	if len(seqs) == 0 {
		seqJSONPath := filepath.Join(dir, "seqnums.json")
		if data, rerr := os.ReadFile(seqJSONPath); rerr == nil && len(data) > 0 {
			_ = json.Unmarshal(data, &seqs)
		}
	}

	mf, err := os.OpenFile(filepath.Join(dir, "messages.jsonl"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		_ = sf.Close()
		return err
	}

	f.dir = dir
	f.msgFile = mf
	f.seqFile = sf
	f.msgs = msgs
	f.seqs = seqs
	f.seqSlots = seqSlots
	f.inited = true
	return nil
}

func loadMessagesJSONL(msgPath string) (map[fileMsgKey]*Message, error) {
	msgs := make(map[fileMsgKey]*Message)
	rf, err := os.Open(msgPath)
	if err != nil {
		if os.IsNotExist(err) {
			return msgs, nil
		}
		return nil, err
	}
	defer rf.Close()

	scanner := bufio.NewScanner(rf)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var m Message
		if uerr := json.Unmarshal(line, &m); uerr == nil {
			key := fileMsgKey{
				BeginString:  m.BeginString,
				SenderCompID: m.SenderCompID,
				TargetCompID: m.TargetCompID,
				MsgSeqNum:    m.MsgSeqNum,
			}
			cp := m
			cp.Body = append([]byte(nil), m.Body...)
			msgs[key] = &cp
		}
	}
	return msgs, scanner.Err()
}

func loadSeqDat(sf *os.File) (map[string]fileSeqPair, map[string]int, error) {
	seqs := make(map[string]fileSeqPair)
	slots := make(map[string]int)
	var rec [seqRecordSize]byte
	slot := 0
	for {
		n, err := io.ReadFull(sf, rec[:])
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return nil, nil, err
		}
		if n == seqRecordSize {
			outSeq, err1 := strconv.Atoi(strings.TrimSpace(string(rec[0:10])))
			inSeq, err2 := strconv.Atoi(strings.TrimSpace(string(rec[11:21])))
			sid := strings.TrimRight(string(rec[22:255]), " \x00")
			if err1 == nil && err2 == nil && sid != "" {
				seqs[sid] = fileSeqPair{OutSeq: outSeq, InSeq: inSeq}
				slots[sid] = slot
			}
		}
		slot++
	}
	return seqs, slots, nil
}

// SaveMessage appends m to messages.jsonl and updates the in-memory index.
func (f *FileStore) SaveMessage(m *Message) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.inited || f.msgFile == nil {
		return errors.New("filestore: not initialized")
	}
	if m == nil {
		return errors.New("filestore: nil message")
	}
	cp := *m
	if cp.Created.IsZero() {
		cp.Created = time.Now().UTC()
	}
	cp.Body = append([]byte(nil), m.Body...)

	line, err := json.Marshal(&cp)
	if err != nil {
		return err
	}
	line = append(line, '\n')
	if _, err := f.msgFile.Write(line); err != nil {
		return err
	}
	key := fileMsgKey{
		BeginString:  cp.BeginString,
		SenderCompID: cp.SenderCompID,
		TargetCompID: cp.TargetCompID,
		MsgSeqNum:    cp.MsgSeqNum,
	}
	f.msgs[key] = &cp
	return nil
}

// GetMessage retrieves a previously saved message by (begin, sender, target, seq).
func (f *FileStore) GetMessage(begin, sender, target string, seq int) (*Message, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	if !f.inited {
		return nil, errors.New("filestore: not initialized")
	}
	key := fileMsgKey{
		BeginString:  begin,
		SenderCompID: sender,
		TargetCompID: target,
		MsgSeqNum:    seq,
	}
	m, ok := f.msgs[key]
	if !ok {
		return nil, nil
	}
	cp := *m
	cp.Body = append([]byte(nil), m.Body...)
	return &cp, nil
}

// SaveSessionSeq persists the sequence numbers for sessionID via a single WriteAt syscall.
func (f *FileStore) SaveSessionSeq(sessionID string, outSeq int, inSeq int) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.inited || f.seqFile == nil {
		return errors.New("filestore: not initialized")
	}
	f.seqs[sessionID] = fileSeqPair{OutSeq: outSeq, InSeq: inSeq}
	slot, ok := f.seqSlots[sessionID]
	if !ok {
		slot = len(f.seqSlots)
		f.seqSlots[sessionID] = slot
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

	_, err := f.seqFile.WriteAt(rec[:], int64(slot)*seqRecordSize)
	return err
}

func format10Digits(dst []byte, n int) {
	if n < 0 {
		n = 0
	}
	for i := 9; i >= 0; i-- {
		dst[i] = byte('0' + n%10)
		n /= 10
	}
}

// GetSessionSeq returns the last stored sequence numbers for sessionID (0, 0, nil if absent).
func (f *FileStore) GetSessionSeq(sessionID string) (int, int, error) {
	f.mu.RLock()
	defer f.mu.RUnlock()

	if !f.inited {
		return 0, 0, errors.New("filestore: not initialized")
	}
	pair, ok := f.seqs[sessionID]
	if !ok {
		return 0, 0, nil
	}
	return pair.OutSeq, pair.InSeq, nil
}

// Close closes the underlying message and sequence file handles.
func (f *FileStore) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.inited {
		return nil
	}
	f.inited = false
	var err error
	if f.msgFile != nil {
		err = f.msgFile.Close()
		f.msgFile = nil
	}
	if f.seqFile != nil {
		if serr := f.seqFile.Close(); err == nil {
			err = serr
		}
		f.seqFile = nil
	}
	return err
}

// Rotate archives the active messages.jsonl to a timestamped file, opens a fresh
// messages.jsonl, and resets in-memory messages and sequence numbers.
func (f *FileStore) Rotate() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.inited {
		return errors.New("filestore: not initialized")
	}
	if f.msgFile != nil {
		if err := f.msgFile.Close(); err != nil {
			return err
		}
		f.msgFile = nil
	}
	msgPath := filepath.Join(f.dir, "messages.jsonl")
	archivePath := filepath.Join(f.dir, "messages."+time.Now().UTC().Format("20060102-150405.000000")+".jsonl")
	if _, err := os.Stat(msgPath); err == nil {
		if err := os.Rename(msgPath, archivePath); err != nil {
			return err
		}
	}
	mf, err := os.OpenFile(msgPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	f.msgFile = mf
	f.msgs = make(map[fileMsgKey]*Message)
	f.seqs = make(map[string]fileSeqPair)
	f.seqSlots = make(map[string]int)

	if f.seqFile != nil {
		return f.seqFile.Truncate(0)
	}
	return nil
}
