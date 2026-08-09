package store

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"os"
	"unsafe"

	"chatterbox/internal/rag"
)

var magic = []byte("CBRAG01\n")

func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func Save(path string, idx *rag.Index) error {
	var payload bytes.Buffer
	_ = binary.Write(&payload, binary.LittleEndian, uint32(idx.Len()))
	for _, chunk := range idx.Chunks {
		for _, value := range []string{chunk.Path, chunk.Title, chunk.Text} {
			if len(value) > int(^uint32(0)) {
				return fmt.Errorf("RAG field too large")
			}
			_ = binary.Write(&payload, binary.LittleEndian, uint32(len(value)))
			_, _ = payload.WriteString(value)
		}
	}
	data := append(append([]byte{}, magic...), payload.Bytes()...)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func Open(path string) (*rag.Index, *Mapping, error) {
	m, err := openMapping(path)
	if err != nil {
		return nil, nil, err
	}
	if len(m.Data) <= len(magic) || !bytes.Equal(m.Data[:len(magic)], magic) {
		m.Close()
		return nil, nil, fmt.Errorf("invalid shared-memory dump")
	}
	data := m.Data[len(magic):]
	if len(data) < 4 {
		m.Close()
		return nil, nil, fmt.Errorf("truncated shared-memory dump")
	}
	count := int(binary.LittleEndian.Uint32(data[:4]))
	offset := 4
	idx := &rag.Index{Chunks: make([]rag.Chunk, 0, count)}
	readString := func() (string, error) {
		if offset+4 > len(data) {
			return "", fmt.Errorf("truncated shared-memory field")
		}
		n := int(binary.LittleEndian.Uint32(data[offset : offset+4]))
		offset += 4
		if n < 0 || offset+n > len(data) {
			return "", fmt.Errorf("invalid shared-memory field length")
		}
		var value string
		if n > 0 {
			value = unsafe.String(&data[offset], n)
		}
		offset += n
		return value, nil
	}
	for i := 0; i < count; i++ {
		p, err := readString()
		if err != nil { m.Close(); return nil, nil, err }
		title, err := readString()
		if err != nil { m.Close(); return nil, nil, err }
		text, err := readString()
		if err != nil { m.Close(); return nil, nil, err }
		idx.Chunks = append(idx.Chunks, rag.Chunk{
			Path: p, Title: title, Text: text, Toks: rag.Tokenize(text),
		})
	}
	return idx, m, nil
}
