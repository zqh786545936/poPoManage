package services

import "testing"

func TestParseVocabularyTextExtractsGenericWordList(t *testing.T) {
	t.Parallel()

	text := `
apple
banana
development
The quick brown fox jumps over the lazy dog.
`

	entries := parseVocabularyText(text, "junior")
	if len(entries) < 5 {
		t.Fatalf("expected at least 5 entries, got %d", len(entries))
	}

	assertContainsLemma(t, entries, "apple")
	assertContainsLemma(t, entries, "banana")
	assertContainsLemma(t, entries, "development")
	assertContainsLemma(t, entries, "quick")
}

func TestNormalizeGenericLemmaFiltersStopWords(t *testing.T) {
	t.Parallel()

	if value := normalizeGenericLemma("the"); value != "" {
		t.Fatalf("expected stop word to be filtered, got %q", value)
	}
	if value := normalizeGenericLemma("Teacher's"); value != "teacher" {
		t.Fatalf("expected possessive to be normalized, got %q", value)
	}
}

func assertContainsLemma(t *testing.T, entries []parsedVocabularyEntry, lemma string) {
	t.Helper()

	for _, entry := range entries {
		if entry.Lemma == lemma {
			return
		}
	}
	t.Fatalf("expected lemma %q to exist", lemma)
}
