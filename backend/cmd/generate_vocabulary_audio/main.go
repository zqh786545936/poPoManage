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

	limit := 10
	if len(os.Args) > 1 {
		if parsed, err := strconv.Atoi(os.Args[1]); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	includeExamples := true
	if len(os.Args) > 2 {
		if parsed, err := strconv.ParseBool(os.Args[2]); err == nil {
			includeExamples = parsed
		}
	}

	db.InitDB()

	summary, err := services.GenerateVocabularyAudio(context.Background(), services.VocabularyAudioGenerateRequest{
		Limit:            limit,
		Accent:           "us",
		IncludeExamples:  includeExamples,
		OnlyMissingAudio: true,
	})
	if err != nil {
		log.Fatalf("generate vocabulary audio failed: %v", err)
	}

	fmt.Printf("vocabulary audio completed entries=%d word_audio=%d example_audio=%d skipped=%d failed=%d\n",
		summary.EntriesSelected,
		summary.WordAudioGenerated,
		summary.ExampleAudioGenerated,
		summary.Skipped,
		summary.Failed,
	)
}
