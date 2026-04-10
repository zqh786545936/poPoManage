package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/services"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables.")
	}

	db.InitDB()

	request := services.VocabularyImportRequest{}
	if len(os.Args) > 1 {
		request.Dir = os.Args[1]
	}
	if len(os.Args) > 2 {
		request.SchoolStage = os.Args[2]
	}

	summary, err := services.ImportVocabularyFromDict(context.Background(), request)
	if err != nil {
		log.Fatalf("import dict failed: %v", err)
	}

	fmt.Printf("dict import completed files=%d skipped=%d parsed=%d words=%d phrases=%d duplicate_words=%d duplicate_phrases=%d enriched=%d enrichment_failures=%d\n",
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
