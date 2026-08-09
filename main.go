package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"chatterbox/internal/ollama"
	"chatterbox/internal/rag"
	"chatterbox/internal/store"
	"chatterbox/web"
)

func main() {
	ragFlag := flag.Bool("rag", false, "build RAG from knowledge and save shared-memory dump")
	addr := flag.String("addr", "0.0.0.0:8080", "HTTP listen address")
	dumpPath := flag.String("dump", "rag.shm", "dump file path")
	knowledge := flag.String("knowledge", "knowledge", "documents root")
	selfTest := flag.Bool("selftest", false, "verify dump/shared-memory startup and exit")
	flag.Parse()

	root, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}
	knowDir := filepath.Join(root, *knowledge)
	dumpFile := filepath.Join(root, *dumpPath)

	var idx *rag.Index
	var mapping *store.Mapping
	if *ragFlag {
		log.Println("indexing", knowDir)
		idx, err = rag.Build(knowDir)
		if err != nil {
			log.Fatal(err)
		}
		if err := store.Save(dumpFile, idx); err != nil {
			log.Fatal(err)
		}
		idx, mapping, err = store.Open(dumpFile)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("dump saved %s (%d chunks)", dumpFile, idx.Len())
	} else if store.Exists(dumpFile) {
		idx, mapping, err = store.Open(dumpFile)
		if err != nil {
			log.Fatal(err)
		}
		log.Printf("dump loaded %s (%d chunks)", dumpFile, idx.Len())
	} else {
		idx = rag.Empty()
		log.Println("no dump — use UI to build RAG")
	}

	oc := ollama.New(os.Getenv("OLLAMA_HOST"))
	if *selfTest {
		fmt.Printf("selftest ok chunks=%d sharedMemory=%t\n", idx.Len(), mapping != nil)
		return
	}
	srv := web.New(idx, mapping, oc, knowDir, dumpFile)
	fmt.Println("listening on http://" + *addr)
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
}
