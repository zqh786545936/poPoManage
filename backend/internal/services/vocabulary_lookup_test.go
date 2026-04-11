package services

import (
	"testing"

	"exam-assistant-backend/internal/models"
)

func TestSelectVocabularyEntryByLemmaPrefersExactLemma(t *testing.T) {
	t.Parallel()

	entries := []models.VocabularyEntry{
		{ID: 1, Lemma: "test", NormalizedLemma: "test", EntryType: models.VocabularyEntryTypeWord},
		{ID: 2, Lemma: "Test", NormalizedLemma: "test", EntryType: models.VocabularyEntryTypeWord},
	}

	entry, ok := selectVocabularyEntryByLemma(entries, "Test", "test")
	if !ok {
		t.Fatalf("expected entry to be selected")
	}
	if entry.ID != 2 {
		t.Fatalf("expected exact lemma match to win, got %d", entry.ID)
	}
}

func TestSelectVocabularyEntryByLemmaFallsBackToNormalizedLemma(t *testing.T) {
	t.Parallel()

	entries := []models.VocabularyEntry{
		{ID: 3, Lemma: "test", NormalizedLemma: "test", EntryType: models.VocabularyEntryTypeWord},
	}

	entry, ok := selectVocabularyEntryByLemma(entries, "  TEST  ", "test")
	if !ok {
		t.Fatalf("expected normalized lemma match to be selected")
	}
	if entry.ID != 3 {
		t.Fatalf("expected normalized lemma match, got %d", entry.ID)
	}
}

func TestSelectVocabularyEntryByLemmaReturnsFalseWhenMissing(t *testing.T) {
	t.Parallel()

	_, ok := selectVocabularyEntryByLemma([]models.VocabularyEntry{
		{ID: 4, Lemma: "record", NormalizedLemma: "record", EntryType: models.VocabularyEntryTypeWord},
	}, "play", "play")
	if ok {
		t.Fatalf("expected no match")
	}
}
