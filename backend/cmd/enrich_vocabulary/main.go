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

	db.InitDB()

	limit := 200
	if len(os.Args) > 1 {
		if parsed, err := strconv.Atoi(os.Args[1]); err == nil && parsed > 0 {
			limit = parsed
		}
	}

	updated, failed, err := services.EnrichPendingVocabulary(context.Background(), limit)
	if err != nil {
		log.Fatalf("enrich vocabulary failed: %v", err)
	}

	fmt.Printf("vocabulary enrichment completed updated=%d failed=%d limit=%d\n", updated, failed, limit)
}
