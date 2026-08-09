// initRAG initializes RAG from the 'knowledge' folder and stores it in shared memory.
package rag

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"github.com/ollama/go-ollama"
)

var knowledgePath = "./knowledge"
var sharedMemory *ollama.RAG
var once sync.Once

func initRAG() {
	once.Do(func() {
		ctx := context.Background()
		rag, err := ollama.New(ctx, ollama.WithModel(ollama.ModelName))
		if err != nil {
			log.Fatalf("Failed to create RAG: %v", err)
		}

		// Extract documents from the 'knowledge' folder
		docs, err := extractDocuments(knowledgePath)
		if err != nil {
			log.Fatalf("Failed to extract documents: %v", err)
		}

		// Train RAG with the extracted documents
		if err := rag.Train(ctx, docs); err != nil {
			log.Fatalf("Failed to train RAG: %v", err)
		}

		sharedMemory = rag
	})
}

func extractDocuments(path string) ([]*ollama.Document, error) {
	docs := []*ollama.Document{}
	err := filepath.Walk(path, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() && (strings.HasSuffix(info.Name(), ".txt") || strings.HasSuffix(info.Name(), ".pdf") || strings.HasSuffix(info.Name(), ".docx") || strings.HasSuffix(info.Name(), ".pptx")) {
			doc, err := ollama.NewDocument(p)
			if err != nil {
				return err
			}
			docs = append(docs, doc)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return docs, nil
}
