package services

import (
	"testing"

	"exam-assistant-backend/internal/models"
)

func TestShouldAttemptVocabularyEnrichmentPendingOnlyInBatch(t *testing.T) {
	t.Parallel()

	if !shouldAttemptVocabularyEnrichment(models.VocabularyEntry{EnrichmentStatus: models.VocabularyEnrichmentStatusPending}, VocabularyEnrichRequest{}) {
		t.Fatalf("expected pending entry to be attempted")
	}
	if shouldAttemptVocabularyEnrichment(models.VocabularyEntry{EnrichmentStatus: models.VocabularyEnrichmentStatusFailed}, VocabularyEnrichRequest{}) {
		t.Fatalf("expected failed entry to be skipped in batch mode")
	}
	if shouldAttemptVocabularyEnrichment(models.VocabularyEntry{EnrichmentStatus: models.VocabularyEnrichmentStatusSuccess}, VocabularyEnrichRequest{}) {
		t.Fatalf("expected successful entry to be skipped in batch mode")
	}
}

func TestShouldAttemptVocabularyEnrichmentAllowsManualRetry(t *testing.T) {
	t.Parallel()

	if !shouldAttemptVocabularyEnrichment(models.VocabularyEntry{EnrichmentStatus: models.VocabularyEnrichmentStatusFailed}, VocabularyEnrichRequest{
		RetryFailed: true,
	}) {
		t.Fatalf("expected manual retry to attempt failed entry")
	}
}
