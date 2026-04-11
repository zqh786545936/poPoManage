package services

import (
	"regexp"
	"sort"
	"strings"

	"exam-assistant-backend/internal/models"
)

var genericVocabularyTokenPattern = regexp.MustCompile(`(?i)[A-Za-z]+(?:['-][A-Za-z]+)*`)

var genericVocabularyStopWords = map[string]struct{}{
	"a": {}, "an": {}, "and": {}, "are": {}, "as": {}, "at": {}, "be": {}, "been": {}, "but": {}, "by": {},
	"for": {}, "from": {}, "had": {}, "has": {}, "have": {}, "he": {}, "her": {}, "him": {}, "his": {}, "i": {},
	"in": {}, "into": {}, "is": {}, "it": {}, "its": {}, "me": {}, "my": {}, "of": {}, "on": {}, "or": {}, "our": {},
	"she": {}, "that": {}, "the": {}, "their": {}, "them": {}, "they": {}, "this": {}, "to": {}, "us": {}, "was": {},
	"we": {}, "were": {}, "will": {}, "with": {}, "you": {}, "your": {},
}

func parseVocabularyText(text string, schoolStage string) []parsedVocabularyEntry {
	dictEntries := parseDictionaryText(text, schoolStage)
	genericEntries := parseGenericVocabularyText(text, schoolStage)

	if len(dictEntries) == 0 {
		return genericEntries
	}
	if len(genericEntries) == 0 {
		return dictEntries
	}
	return mergeParsedVocabularyEntries(dictEntries, genericEntries)
}

func parseGenericVocabularyText(text string, schoolStage string) []parsedVocabularyEntry {
	lines := normalizeDictionaryLines(text)
	entriesByLemma := make(map[string]parsedVocabularyEntry)

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		tokens := genericVocabularyTokenPattern.FindAllString(line, -1)
		for _, token := range tokens {
			lemma := normalizeGenericLemma(token)
			if lemma == "" {
				continue
			}

			normalized := models.NormalizeLookupToken(lemma)
			if _, exists := entriesByLemma[normalized]; exists {
				continue
			}

			entriesByLemma[normalized] = parsedVocabularyEntry{
				Lemma:           lemma,
				NormalizedLemma: normalized,
				EntryType:       models.VocabularyEntryTypeWord,
				SchoolStage:     schoolStage,
				RawContent:      line,
			}
		}
	}

	if len(entriesByLemma) == 0 {
		return nil
	}

	keys := make([]string, 0, len(entriesByLemma))
	for key := range entriesByLemma {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	entries := make([]parsedVocabularyEntry, 0, len(keys))
	for _, key := range keys {
		entries = append(entries, entriesByLemma[key])
	}
	return entries
}

func mergeParsedVocabularyEntries(primary []parsedVocabularyEntry, fallback []parsedVocabularyEntry) []parsedVocabularyEntry {
	merged := make([]parsedVocabularyEntry, 0, len(primary)+len(fallback))
	seen := make(map[string]struct{}, len(primary)+len(fallback))

	for _, item := range append(primary, fallback...) {
		if item.NormalizedLemma == "" {
			continue
		}
		if _, exists := seen[item.NormalizedLemma]; exists {
			continue
		}
		seen[item.NormalizedLemma] = struct{}{}
		merged = append(merged, item)
	}
	return merged
}

func normalizeGenericLemma(value string) string {
	value = strings.TrimSpace(value)
	value = strings.Trim(value, ".,;:!?\"“”‘’()[]{}<>")
	value = strings.TrimSuffix(value, "'s")
	value = strings.TrimSuffix(value, "’s")
	value = strings.ToLower(strings.TrimSpace(value))
	if len(value) < 2 || len(value) > 40 {
		return ""
	}
	if _, skip := genericVocabularyStopWords[value]; skip {
		return ""
	}
	if strings.ContainsAny(value, "0123456789") {
		return ""
	}
	if strings.Count(value, "-") > 2 || strings.Count(value, "'") > 2 {
		return ""
	}
	return value
}
