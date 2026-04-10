package main

import (
	"fmt"
	"log"

	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/models"

	"github.com/joho/godotenv"
)

type entryCount struct {
	EntryType string
	Count     int64
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables.")
	}

	db.InitDB()

	var counts []entryCount
	if err := db.DB.Model(&models.VocabularyEntry{}).
		Select("entry_type, count(*) as count").
		Group("entry_type").
		Order("entry_type ASC").
		Scan(&counts).Error; err != nil {
		log.Fatalf("query counts failed: %v", err)
	}

	var pendingWords int64
	if err := db.DB.Model(&models.VocabularyEntry{}).
		Where("last_analyzed_at IS NULL OR COALESCE(difficulty_code, '') = '' OR COALESCE(curriculum_scope_code, '') = ''").
		Count(&pendingWords).Error; err != nil {
		log.Fatalf("query pending failed: %v", err)
	}

	for _, item := range counts {
		fmt.Printf("%s=%d\n", item.EntryType, item.Count)
	}
	fmt.Printf("pending_words=%d\n", pendingWords)
}
