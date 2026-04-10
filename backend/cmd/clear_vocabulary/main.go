package main

import (
	"log"

	"exam-assistant-backend/internal/db"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables.")
	}

	db.InitDB()

	if err := db.DB.Exec(`
		TRUNCATE TABLE
			vocabulary_relations,
			vocabulary_forms,
			vocabulary_examples,
			vocabulary_senses,
			vocabulary_entries
		RESTART IDENTITY CASCADE
	`).Error; err != nil {
		log.Fatalf("clear vocabulary failed: %v", err)
	}

	log.Println("Vocabulary tables cleared successfully.")
}
