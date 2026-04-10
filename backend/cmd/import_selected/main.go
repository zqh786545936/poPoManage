package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"exam-assistant-backend/internal/ai"
	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/scanner"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables.")
	}
	runtimeConfig := ai.LoadRuntimeConfig()
	log.Printf("AI runtime configured: %s", runtimeConfig.Summary())
	if err := runtimeConfig.ValidateLLM(); err != nil {
		log.Printf("AI runtime warning: %v", err)
	}
	if err := runtimeConfig.ValidateOCR(); err != nil {
		log.Printf("OCR runtime warning: %v", err)
	}

	if len(os.Args) < 2 {
		log.Fatalf("usage: go run ./cmd/import_selected <file-path> [file-path...]")
	}

	db.InitDB()
	ctx := context.Background()

	for _, filePath := range os.Args[1:] {
		log.Printf("import start path=%s", filePath)
		paper, questionCount, err := scanner.ImportFile(ctx, filePath)
		if err != nil {
			log.Printf("import failed path=%s err=%v", filePath, err)
			continue
		}

		fmt.Printf("imported paper_id=%d status=%s questions=%d file=%s display=%s\n",
			paper.ID, paper.Status, questionCount, paper.OriginalFileName, paper.ParsedDisplayName)
	}
}
