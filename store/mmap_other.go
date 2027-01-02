//go:build !unix

package store

import (
	"io"
	"os"
)

type mmapRegion struct {
	f    *os.File
	data []byte
}

func openMmapRegion(path string, initialSize int) (*mmapRegion, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(f)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if len(raw) < initialSize {
		buf := make([]byte, initialSize)
		copy(buf, raw)
		raw = buf
		if err := f.Truncate(int64(initialSize)); err != nil {
			_ = f.Close()
			return nil, err
		}
	}
	return &mmapRegion{f: f, data: raw}, nil
}

func (r *mmapRegion) grow(minSize int) error {
	if len(r.data) >= minSize {
		return nil
	}
	newSize := len(r.data)
	if newSize == 0 {
		newSize = 4096
	}
	for newSize < minSize {
		newSize *= 2
	}
	buf := make([]byte, newSize)
	copy(buf, r.data)
	r.data = buf
	return r.f.Truncate(int64(newSize))
}

func (r *mmapRegion) writeAt(off int, p []byte) error {
	if off+len(p) > len(r.data) {
		if err := r.grow(off + len(p)); err != nil {
			return err
		}
	}
	copy(r.data[off:], p)
	_, err := r.f.WriteAt(p, int64(off))
	return err
}

// flush persists data[off:off+n] to the backing file (mmap-less fallback).
func (r *mmapRegion) flush(off, n int) error {
	_, err := r.f.WriteAt(r.data[off:off+n], int64(off))
	return err
}

func (r *mmapRegion) bytes() []byte {
	return r.data
}

func (r *mmapRegion) close() error {
	if r.f != nil {
		err := r.f.Close()
		r.f = nil
		return err
	}
	return nil
}
