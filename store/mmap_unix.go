//go:build unix

package store

import (
	"os"
	"syscall"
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
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	size := int(info.Size())
	if size < initialSize {
		size = initialSize
		if err := f.Truncate(int64(size)); err != nil {
			_ = f.Close()
			return nil, err
		}
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return &mmapRegion{f: f, data: data}, nil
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
	if err := syscall.Munmap(r.data); err != nil {
		return err
	}
	r.data = nil
	if err := r.f.Truncate(int64(newSize)); err != nil {
		return err
	}
	data, err := syscall.Mmap(int(r.f.Fd()), 0, newSize, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return err
	}
	r.data = data
	return nil
}

func (r *mmapRegion) writeAt(off int, p []byte) error {
	if off+len(p) > len(r.data) {
		if err := r.grow(off + len(p)); err != nil {
			return err
		}
	}
	copy(r.data[off:], p)
	return nil
}

// flush is a no-op on Unix: MAP_SHARED writes reach the page cache directly.
func (r *mmapRegion) flush(off, n int) error {
	return nil
}

func (r *mmapRegion) bytes() []byte {
	return r.data
}

func (r *mmapRegion) close() error {
	var err error
	if r.data != nil {
		err = syscall.Munmap(r.data)
		r.data = nil
	}
	if r.f != nil {
		if cerr := r.f.Close(); err == nil {
			err = cerr
		}
		r.f = nil
	}
	return err
}
