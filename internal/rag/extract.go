package rag

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func Extract(path string) (string, error) {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".txt", ".md", ".markdown", ".csv", ".log", ".htm", ".html":
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		return string(b), nil
	case ".docx", ".pptx", ".xlsx":
		return extractOfficeXML(path)
	case ".pdf":
		return extractPDFRough(path)
	default:
		b, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if utf8.Valid(b) && looksText(b) {
			return string(b), nil
		}
		return "", nil
	}
}

func looksText(b []byte) bool {
	if len(b) == 0 {
		return false
	}
	n := len(b)
	if n > 512 {
		n = 512
	}
	var bad int
	for _, c := range b[:n] {
		if c == 0 {
			return false
		}
		if c < 9 || (c > 13 && c < 32) {
			bad++
		}
	}
	return bad*10 < n
}

func extractOfficeXML(path string) (string, error) {
	r, err := zip.OpenReader(path)
	if err != nil {
		return "", err
	}
	defer r.Close()
	var parts []string
	for _, f := range r.File {
		name := strings.ToLower(f.Name)
		if !strings.HasSuffix(name, ".xml") {
			continue
		}
		if !(strings.Contains(name, "document") || strings.Contains(name, "slide") ||
			strings.Contains(name, "sharedstrings") || strings.Contains(name, "sheet")) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		data, _ := io.ReadAll(rc)
		rc.Close()
		parts = append(parts, stripXMLTags(string(data)))
	}
	return strings.TrimSpace(strings.Join(parts, "\n")), nil
}

func stripXMLTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
			b.WriteByte(' ')
		case !in:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

func extractPDFRough(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for {
		i := bytes.IndexByte(b, '(')
		if i < 0 {
			break
		}
		b = b[i+1:]
		j := bytes.IndexByte(b, ')')
		if j < 0 {
			break
		}
		frag := b[:j]
		b = b[j+1:]
		if len(frag) >= 2 && utf8.Valid(frag) && looksText(frag) {
			out.Write(frag)
			out.WriteByte(' ')
		}
	}
	return strings.TrimSpace(out.String()), nil
}
