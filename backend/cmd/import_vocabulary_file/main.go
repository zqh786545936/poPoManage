package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"

	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/services"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables.")
	}
	if len(os.Args) < 2 {
		log.Fatalf("usage: go run ./cmd/import_vocabulary_file <file-path> [school-stage] [enable-enrichment:true|false]")
	}

	request := services.VocabularyImportRequest{
		FilePath:         os.Args[1],
		EnableEnrichment: true,
	}
	if len(os.Args) > 2 {
		request.SchoolStage = os.Args[2]
	}
	if len(os.Args) > 3 {
		enabled, err := strconv.ParseBool(os.Args[3])
		if err == nil {
			request.EnableEnrichment = enabled
		}
	}

	db.InitDB()

	summary, err := services.ImportVocabularyFromFile(context.Background(), request)
	if err != nil {
		log.Fatalf("import vocabulary file failed: %v", err)
	}

	fmt.Printf("vocabulary file import completed files=%d skipped=%d parsed=%d words=%d phrases=%d duplicate_words=%d duplicate_phrases=%d enriched=%d enrichment_failures=%d\n",
		summary.FilesScanned,
		summary.FilesSkipped,
		summary.EntriesParsed,
		summary.NewWordsSaved,
		summary.NewPhrasesSaved,
		summary.DuplicateWords,
		summary.DuplicatePhrases,
		summary.EnrichedByModel,
		summary.EnrichmentFailures,
	)
}
