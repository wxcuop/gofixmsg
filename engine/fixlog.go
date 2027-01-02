package engine

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// MessageLog records raw inbound/outbound FIX wire messages and session events.
type MessageLog interface {
	OnIncoming(raw []byte)
	OnOutgoing(raw []byte)
	OnEvent(event string)
	Close() error
}

// FileMessageLog writes raw FIX wire messages to messages.log and events to event.log.
type FileMessageLog struct {
	mu      sync.Mutex
	msgFile *os.File
	evtFile *os.File
}

// NewFileMessageLog creates or appends to <prefix>messages.log and <prefix>event.log in dir.
func NewFileMessageLog(dir, prefix string) (*FileMessageLog, error) {
	if err := os.MkdirAll(dir, 0750); err != nil {
		return nil, err
	}
	mf, err := os.OpenFile(filepath.Join(dir, prefix+"messages.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return nil, err
	}
	ef, err := os.OpenFile(filepath.Join(dir, prefix+"event.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		_ = mf.Close()
		return nil, err
	}
	return &FileMessageLog{msgFile: mf, evtFile: ef}, nil
}

// OnIncoming logs an inbound raw FIX message.
func (l *FileMessageLog) OnIncoming(raw []byte) {
	l.writeMsg("IN ", raw)
}

// OnOutgoing logs an outbound raw FIX message.
func (l *FileMessageLog) OnOutgoing(raw []byte) {
	l.writeMsg("OUT", raw)
}

func (l *FileMessageLog) writeMsg(dir string, raw []byte) {
	if len(raw) == 0 {
		return
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.msgFile != nil {
		_, _ = fmt.Fprintf(l.msgFile, "%s %s %s\n", time.Now().UTC().Format("20060102-15:04:05.000"), dir, string(raw))
	}
}

// OnEvent logs a session event line.
func (l *FileMessageLog) OnEvent(event string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.evtFile != nil {
		_, _ = fmt.Fprintf(l.evtFile, "%s %s\n", time.Now().UTC().Format("20060102-15:04:05.000"), event)
	}
}

// Close closes both log files.
func (l *FileMessageLog) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	var err error
	if l.msgFile != nil {
		err = l.msgFile.Close()
		l.msgFile = nil
	}
	if l.evtFile != nil {
		if cerr := l.evtFile.Close(); err == nil {
			err = cerr
		}
		l.evtFile = nil
	}
	return err
}
