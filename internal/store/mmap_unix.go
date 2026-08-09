//go:build !windows

package store

import (
	"fmt"
	"os"
	"syscall"
)

type Mapping struct {
	Data []byte
	file *os.File
}

func openMapping(path string) (*Mapping, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	size := int(info.Size())
	if size <= 0 {
		f.Close()
		return nil, fmt.Errorf("empty shared-memory dump")
	}
	data, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ, syscall.MAP_SHARED)
	if err != nil {
		f.Close()
		return nil, err
	}
	return &Mapping{Data: data, file: f}, nil
}

func (m *Mapping) Close() error {
	if m == nil {
		return nil
	}
	if m.Data != nil {
		_ = syscall.Munmap(m.Data)
		m.Data = nil
	}
	if m.file != nil {
		err := m.file.Close()
		m.file = nil
		return err
	}
	return nil
}
