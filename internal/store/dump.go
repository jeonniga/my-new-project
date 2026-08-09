package store

import (
	"encoding/json"
	"os"

	"app/internal/rag"
)

func Exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func Save(path string, idx *rag.Index) error {
	b, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func Load(path string) (*rag.Index, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var idx rag.Index
	if err := json.Unmarshal(b, &idx); err != nil {
		return nil, err
	}
	for i := range idx.Chunks {
		if len(idx.Chunks[i].Toks) == 0 {
			idx.Chunks[i].Toks = rag.Tokenize(idx.Chunks[i].Text)
		}
	}
	return &idx, nil
}
