package models

import "time"

const (
	VocabularyEnrichmentAuditStatusStarted = "started"
	VocabularyEnrichmentAuditStatusSuccess = "success"
	VocabularyEnrichmentAuditStatusFailed  = "failed"
)

type VocabularyEnrichmentAudit struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	EntryID        uint      `gorm:"not null;index" json:"entry_id"`
	Provider       string    `gorm:"size:32;not null;index" json:"provider"`
	Model          string    `gorm:"size:128;not null" json:"model"`
	Temperature    float64   `gorm:"not null;default:0" json:"temperature"`
	Status         string    `gorm:"size:20;not null;index" json:"status"`
	DurationMs     int64     `gorm:"not null;default:0" json:"duration_ms"`
	PromptText     string    `gorm:"type:text" json:"prompt_text"`
	RequestPayload JSONB     `gorm:"type:jsonb" json:"request_payload"`
	RawResponse    string    `gorm:"type:text" json:"raw_response"`
	ParsedResponse JSONB     `gorm:"type:jsonb" json:"parsed_response"`
	BeforeSnapshot JSONB     `gorm:"type:jsonb" json:"before_snapshot"`
	AfterSnapshot  JSONB     `gorm:"type:jsonb" json:"after_snapshot"`
	ErrorMessage   string    `gorm:"type:text" json:"error_message"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
