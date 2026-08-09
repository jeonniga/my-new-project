# chatterbox

Ollama RAG chat server with a file-backed shared-memory (mmap) index.

## Build / Run

```
go build -o chatterbox.exe .
chatterbox.exe --rag
chatterbox.exe
```

- `--rag`: recursively index knowledge/ (.docx/.pptx/.xlsx/.pdf and text), create rag.shm, and keep it memory-mapped
- no flag: memory-map the existing dump for fast startup
- no dump: start empty and use the Web UI RAG rebuild action
- `-addr 0.0.0.0:8080`: remote network access

Env: OLLAMA_HOST, OLLAMA_MODEL
