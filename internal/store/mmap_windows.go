//go:build windows

package store

import (
	"fmt"
	"os"
	"syscall"
	"unsafe"
)

type Mapping struct {
	Data   []byte
	file   *os.File
	handle syscall.Handle
	addr   uintptr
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
	size := info.Size()
	if size <= 0 {
		f.Close()
		return nil, fmt.Errorf("empty shared-memory dump")
	}
	h, err := syscall.CreateFileMapping(syscall.Handle(f.Fd()), nil, syscall.PAGE_READONLY, 0, 0, nil)
	if err != nil {
		f.Close()
		return nil, err
	}
	addr, err := syscall.MapViewOfFile(h, syscall.FILE_MAP_READ, 0, 0, uintptr(size))
	if err != nil {
		syscall.CloseHandle(h)
		f.Close()
		return nil, err
	}
	data := unsafe.Slice((*byte)(unsafe.Pointer(addr)), int(size))
	return &Mapping{Data: data, file: f, handle: h, addr: addr}, nil
}

func (m *Mapping) Close() error {
	if m == nil {
		return nil
	}
	m.Data = nil
	if m.addr != 0 {
		_ = syscall.UnmapViewOfFile(m.addr)
		m.addr = 0
	}
	if m.handle != 0 {
		_ = syscall.CloseHandle(m.handle)
		m.handle = 0
	}
	if m.file != nil {
		err := m.file.Close()
		m.file = nil
		return err
	}
	return nil
}
