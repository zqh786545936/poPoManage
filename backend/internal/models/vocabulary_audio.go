package models

import "time"

const (
	VocabularyAudioTypeWord    = "word_pronunciation"
	VocabularyAudioTypeExample = "example_sentence"

	VocabularyAudioStatusPending    = "pending"
	VocabularyAudioStatusProcessing = "processing"
	VocabularyAudioStatusSuccess    = "success"
	VocabularyAudioStatusFailed     = "failed"
)

type VocabularyAudioAsset struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	EntryID      uint      `gorm:"not null;index" json:"entry_id"`
	ExampleID    *uint     `gorm:"index" json:"example_id"`
	AudioType    string    `gorm:"size:32;not null;index" json:"audio_type"`
	Accent       string    `gorm:"size:16;not null;default:'us';index" json:"accent"`
	VoiceName    string    `gorm:"size:128" json:"voice_name"`
	TextContent  string    `gorm:"type:text;not null" json:"text_content"`
	StoragePath  string    `gorm:"size:500;not null" json:"storage_path"`
	FileFormat   string    `gorm:"size:16;not null;default:'wav'" json:"file_format"`
	DurationMs   int       `gorm:"not null;default:0" json:"duration_ms"`
	Provider     string    `gorm:"size:64;not null" json:"provider"`
	Status       string    `gorm:"size:20;not null;default:'pending';index" json:"status"`
	ErrorMessage string    `gorm:"type:text" json:"error_message"`
	Metadata     JSONB     `gorm:"type:jsonb" json:"metadata"`
	CreatedAt    time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
