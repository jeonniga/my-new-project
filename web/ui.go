package web

import (
	"encoding/json"
	"net/http"
	"sync"

	"chatterbox/internal/ollama"
	"chatterbox/internal/rag"
	"chatterbox/internal/store"
)

type Server struct {
	mu       sync.RWMutex
	idx      *rag.Index
	ollama   *ollama.Client
	knowDir  string
	dumpFile string
	mapping  *store.Mapping
}

func New(idx *rag.Index, mapping *store.Mapping, oc *ollama.Client, knowDir, dumpFile string) *Server {
	if idx == nil {
		idx = rag.Empty()
	}
	return &Server{idx: idx, mapping: mapping, ollama: oc, knowDir: knowDir, dumpFile: dumpFile}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(staticFS())))
	mux.HandleFunc("/api/models", s.handleModels)
	mux.HandleFunc("/api/status", s.handleStatus)
	mux.HandleFunc("/api/chat", s.handleChat)
	mux.HandleFunc("/api/rag/rebuild", s.handleRebuild)
	return mux
}

func (s *Server) handleModels(w http.ResponseWriter, r *http.Request) {
	models, err := s.ollama.ListModels()
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"models": models})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	n := s.idx.Len()
	s.mu.RUnlock()
	writeJSON(w, map[string]any{
		"chunks":   n,
		"dump":     s.dumpFile,
		"knowledge": s.knowDir,
		"hasDump":  store.Exists(s.dumpFile),
		"sharedMemory": s.mapping != nil,
	})
}

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", 405)
		return
	}
	var body struct {
		Message string `json:"message"`
		Model   string `json:"model"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s.mu.RLock()
	ctx := s.idx.ContextFor(body.Message, 6)
	s.mu.RUnlock()
	system := "You are a company policy assistant. Answer using the RAG context when present. If context is empty, say so. Reply in the user's language.\n\nRAG context:\n" + ctx
	answer, err := s.ollama.Chat(body.Model, system, body.Message)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	writeJSON(w, map[string]any{"answer": answer, "contextUsed": ctx != ""})
}

func (s *Server) handleRebuild(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "POST only", 405)
		return
	}
	idx, err := rag.Build(s.knowDir)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	s.mu.Lock()
	old := s.mapping
	s.mapping = nil
	if old != nil {
		_ = old.Close()
	}
	if err := store.Save(s.dumpFile, idx); err != nil {
		s.idx = idx
		s.mu.Unlock()
		http.Error(w, err.Error(), 500)
		return
	}
	loaded, mapping, err := store.Open(s.dumpFile)
	if err != nil {
		s.idx = idx
		s.mu.Unlock()
		http.Error(w, err.Error(), 500)
		return
	}
	s.idx = loaded
	s.mapping = mapping
	s.mu.Unlock()
	writeJSON(w, map[string]any{"ok": true, "chunks": loaded.Len(), "sharedMemory": true})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}
