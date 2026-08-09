# app

stdlib Ollama RAG chat server.

## Run

```
go run . --rag
go run .
```

- `--rag`: index knowledge/ and save rag.shm dump
- no flag: load dump (or configure from UI)
- `-addr 0.0.0.0:8080`: remote access

Env: OLLAMA_HOST, OLLAMA_MODEL
