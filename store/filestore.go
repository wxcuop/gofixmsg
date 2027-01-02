package store

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"
)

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
// sequence numbers are persisted atomically to seqnums.json.
type FileStore struct {
	mu      sync.RWMutex
	dir     string
	msgFile *os.File
	msgs    map[fileMsgKey]*Message
	seqs    map[string]fileSeqPair
	inited  bool
}

// NewFileStore returns an uninitialized FileStore. Call Init(dir) before use.
func NewFileStore() *FileStore {
	return &FileStore{}
}

// Init opens or creates the store directory, replays messages.jsonl, and loads seqnums.json.
func (f *FileStore) Init(dir string) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if dir == "" {
		return errors.New("filestore: empty directory path")
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return err
	}

	msgs := make(map[fileMsgKey]*Message)
	msgPath := filepath.Join(dir, "messages.jsonl")
	if rf, err := os.Open(msgPath); err == nil {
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
		_ = rf.Close()
		if serr := scanner.Err(); serr != nil {
			return serr
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	seqs := make(map[string]fileSeqPair)
	seqPath := filepath.Join(dir, "seqnums.json")
	if data, err := os.ReadFile(seqPath); err == nil {
		if len(data) > 0 {
			if uerr := json.Unmarshal(data, &seqs); uerr != nil {
				return uerr
			}
		}
	} else if !os.IsNotExist(err) {
		return err
	}

	mf, err := os.OpenFile(msgPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}

	f.dir = dir
	f.msgFile = mf
	f.msgs = msgs
	f.seqs = seqs
	f.inited = true
	return nil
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

// SaveSessionSeq atomically persists the sequence numbers for sessionID.
func (f *FileStore) SaveSessionSeq(sessionID string, outSeq int, inSeq int) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.inited {
		return errors.New("filestore: not initialized")
	}
	f.seqs[sessionID] = fileSeqPair{OutSeq: outSeq, InSeq: inSeq}
	data, err := json.Marshal(f.seqs)
	if err != nil {
		return err
	}
	tmpPath := filepath.Join(f.dir, "seqnums.json.tmp")
	seqPath := filepath.Join(f.dir, "seqnums.json")
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmpPath, seqPath)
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

// Close closes the underlying message file handle.
func (f *FileStore) Close() error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if !f.inited {
		return nil
	}
	f.inited = false
	if f.msgFile != nil {
		err := f.msgFile.Close()
		f.msgFile = nil
		return err
	}
	return nil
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

	data, err := json.Marshal(f.seqs)
	if err != nil {
		return err
	}
	tmpPath := filepath.Join(f.dir, "seqnums.json.tmp")
	seqPath := filepath.Join(f.dir, "seqnums.json")
	if err := os.WriteFile(tmpPath, data, 0600); err != nil {
		return err
	}
	return os.Rename(tmpPath, seqPath)
}
