package rag

import (
	"io/fs"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
)

type Chunk struct {
	Path  string   `json:"path"`
	Title string   `json:"title"`
	Text  string   `json:"text"`
	Toks  []string `json:"toks"`
}

type Index struct {
	Chunks []Chunk `json:"chunks"`
}

func Empty() *Index { return &Index{} }

func (idx *Index) Len() int {
	if idx == nil {
		return 0
	}
	return len(idx.Chunks)
}

func Build(root string) (*Index, error) {
	idx := &Index{}
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		text, err := Extract(path)
		if err != nil || strings.TrimSpace(text) == "" {
			return nil
		}
		for i, part := range splitChunks(text, 1200) {
			title := filepath.ToSlash(rel)
			if i > 0 {
				title = title + "#" + itoa(i+1)
			}
			idx.Chunks = append(idx.Chunks, Chunk{
				Path:  filepath.ToSlash(rel),
				Title: title,
				Text:  part,
				Toks:  Tokenize(part),
			})
		}
		return nil
	})
	return idx, err
}

func (idx *Index) Search(query string, topK int) []Chunk {
	if idx == nil || topK <= 0 {
		return nil
	}
	q := Tokenize(query)
	type hit struct {
		c Chunk
		s float64
	}
	var hits []hit
	for _, ch := range idx.Chunks {
		toks := ch.Toks
		if len(toks) == 0 {
			toks = Tokenize(ch.Text)
		}
		s := overlap(q, toks)
		if s > 0 {
			hits = append(hits, hit{ch, s})
		}
	}
	sort.Slice(hits, func(i, j int) bool { return hits[i].s > hits[j].s })
	if len(hits) > topK {
		hits = hits[:topK]
	}
	out := make([]Chunk, len(hits))
	for i := range hits {
		out[i] = hits[i].c
	}
	return out
}

func (idx *Index) ContextFor(query string, topK int) string {
	var b strings.Builder
	for _, h := range idx.Search(query, topK) {
		b.WriteString("### ")
		b.WriteString(h.Title)
		b.WriteString("\n")
		b.WriteString(h.Text)
		b.WriteString("\n\n")
	}
	return b.String()
}

func Tokenize(s string) []string {
	s = strings.ToLower(s)
	var cur strings.Builder
	var out []string
	flush := func() {
		if cur.Len() == 0 {
			return
		}
		t := cur.String()
		cur.Reset()
		if len([]rune(t)) >= 2 {
			out = append(out, t)
		}
	}
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r >= 0xAC00 {
			cur.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
	return out
}

func overlap(q, doc []string) float64 {
	if len(q) == 0 || len(doc) == 0 {
		return 0
	}
	set := map[string]bool{}
	for _, t := range doc {
		set[t] = true
	}
	var hit float64
	for _, t := range q {
		if set[t] {
			hit++
		}
	}
	return hit / float64(len(q))
}

func splitChunks(text string, max int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	var out []string
	for len(text) > 0 {
		if len(text) <= max {
			out = append(out, text)
			break
		}
		cut := max
		if i := strings.LastIndex(text[:max], "\n"); i > max/2 {
			cut = i
		}
		out = append(out, strings.TrimSpace(text[:cut]))
		text = strings.TrimSpace(text[cut:])
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var d []byte
	for n > 0 {
		d = append([]byte{byte('0' + n%10)}, d...)
		n /= 10
	}
	return string(d)
}
