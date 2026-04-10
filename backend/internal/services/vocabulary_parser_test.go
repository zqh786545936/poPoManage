package services

import (
	"testing"

	"exam-assistant-backend/internal/models"
)

func TestParseDictionaryBlock(t *testing.T) {
	t.Parallel()

	block := `about prep. 对于，关于；大约；在……周围
短语：1. be about to 即将
e.g. We were about to go when it suddenly rained.
我们正要出发，突然天下雨了。
注意：about 常用于日常口语。`

	entry, ok := parseDictionaryBlock(block, "junior")
	if !ok {
		t.Fatalf("expected block to parse")
	}
	if entry.Lemma != "about" {
		t.Fatalf("unexpected lemma: %s", entry.Lemma)
	}
	if entry.EntryType != models.VocabularyEntryTypeWord {
		t.Fatalf("unexpected entry type: %s", entry.EntryType)
	}
	if len(entry.Senses) == 0 {
		t.Fatalf("expected senses to be parsed")
	}
	if len(entry.Phrases) != 1 || entry.Phrases[0].Lemma != "be about to" {
		t.Fatalf("unexpected phrases: %#v", entry.Phrases)
	}
	if len(entry.Examples) != 1 {
		t.Fatalf("unexpected example count: %d", len(entry.Examples))
	}
	if entry.Examples[0].ChineseTranslation == "" {
		t.Fatalf("expected chinese translation to be captured")
	}
}

func TestParseDictionaryTextSkipsNonEntries(t *testing.T) {
	t.Parallel()

	text := `中考1600词汇详解
A
ability n. 能力；才干
able adj. 有能力的`

	entries := parseDictionaryText(text, "junior")
	if len(entries) != 2 {
		t.Fatalf("unexpected entry count: %d", len(entries))
	}
}

func TestParsePhraseLine(t *testing.T) {
	t.Parallel()

	phrase := parsePhraseLine("1. a man of ability 有能力的人")
	if phrase == nil {
		t.Fatalf("expected phrase to parse")
	}
	if phrase.Lemma != "a man of ability" {
		t.Fatalf("unexpected phrase lemma: %s", phrase.Lemma)
	}
	if phrase.DefinitionSummary != "有能力的人" {
		t.Fatalf("unexpected phrase meaning: %s", phrase.DefinitionSummary)
	}
}
