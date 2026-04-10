package services

import (
	"regexp"
	"strings"
	"unicode"

	"exam-assistant-backend/internal/models"
)

var (
	dictHeadwordPattern     = regexp.MustCompile(`(?i)^([A-Za-z][A-Za-z0-9'()\/\-. ]{0,80}?)\s+((?:(?:n|v|vt|vi|adj|adv|prep|pron|conj|int|num|art|aux|modal|phr)\.\s*)+)(.+)$`)
	dictExamplePattern      = regexp.MustCompile(`(?i)^e\.g\.\s*(.+)$`)
	dictPhraseItemPattern   = regexp.MustCompile(`^\d+\.\s*(.+)$`)
	dictChineseSplitPattern = regexp.MustCompile(`^(.+?)(\p{Han}.+)$`)
)

type parsedVocabularyEntry struct {
	Lemma             string
	NormalizedLemma   string
	EntryType         string
	SchoolStage       string
	PrimaryPOS        string
	DefinitionSummary string
	Senses            []models.VocabularySense
	Examples          []models.VocabularyExample
	Phrases           []parsedPhrase
	Notes             string
	RawContent        string
}

type parsedPhrase struct {
	Lemma             string
	NormalizedLemma   string
	DefinitionSummary string
}

func parseDictionaryText(text string, schoolStage string) []parsedVocabularyEntry {
	lines := normalizeDictionaryLines(text)
	blocks := splitDictionaryBlocks(lines)

	entries := make([]parsedVocabularyEntry, 0, len(blocks))
	for _, block := range blocks {
		entry, ok := parseDictionaryBlock(block, schoolStage)
		if !ok {
			continue
		}
		entries = append(entries, entry)
	}
	return entries
}

func normalizeDictionaryLines(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	rawLines := strings.Split(text, "\n")
	lines := make([]string, 0, len(rawLines))
	for _, rawLine := range rawLines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			lines = append(lines, "")
			continue
		}
		line = strings.Join(strings.Fields(line), " ")
		lines = append(lines, line)
	}
	return lines
}

func splitDictionaryBlocks(lines []string) []string {
	blocks := make([]string, 0)
	current := make([]string, 0, 8)
	for _, line := range lines {
		if isDictionaryHeadwordLine(line) {
			if len(current) > 0 {
				blocks = append(blocks, strings.Join(current, "\n"))
			}
			current = []string{line}
			continue
		}
		if len(current) == 0 {
			continue
		}
		if line == "" && len(current) > 0 && current[len(current)-1] == "" {
			continue
		}
		current = append(current, line)
	}
	if len(current) > 0 {
		blocks = append(blocks, strings.Join(current, "\n"))
	}
	return blocks
}

func parseDictionaryBlock(block string, schoolStage string) (parsedVocabularyEntry, bool) {
	lines := strings.Split(block, "\n")
	if len(lines) == 0 {
		return parsedVocabularyEntry{}, false
	}

	lemma, posTokens, meaning, ok := parseDictionaryHeadwordLine(lines[0])
	if !ok {
		return parsedVocabularyEntry{}, false
	}

	entry := parsedVocabularyEntry{
		Lemma:             lemma,
		NormalizedLemma:   models.NormalizeLookupToken(lemma),
		EntryType:         models.VocabularyEntryTypeWord,
		SchoolStage:       schoolStage,
		PrimaryPOS:        firstNonEmptyString(posTokens...),
		DefinitionSummary: strings.TrimSpace(meaning),
		RawContent:        strings.TrimSpace(block),
	}
	entry.Senses = buildLocalSenses(posTokens, meaning)

	inPhraseSection := false
	lines = lines[1:]
	for index := 0; index < len(lines); index++ {
		line := strings.TrimSpace(lines[index])
		if line == "" {
			inPhraseSection = false
			continue
		}

		if strings.HasPrefix(line, "短语：") || strings.HasPrefix(strings.ToLower(line), "phrase:") {
			inPhraseSection = true
			line = strings.TrimSpace(strings.TrimPrefix(line, "短语："))
			line = strings.TrimSpace(strings.TrimPrefix(line, "phrase:"))
			if line == "" {
				continue
			}
		}

		if match := dictExamplePattern.FindStringSubmatch(line); len(match) > 1 {
			example := models.VocabularyExample{
				EnglishSentence: strings.TrimSpace(match[1]),
				ExampleType:     "dictionary",
				ExampleOrder:    len(entry.Examples) + 1,
			}
			if index+1 < len(lines) {
				nextLine := strings.TrimSpace(lines[index+1])
				if containsChinese(nextLine) {
					example.ChineseTranslation = nextLine
					index++
				}
			}
			entry.Examples = append(entry.Examples, example)
			inPhraseSection = false
			continue
		}

		if strings.HasPrefix(line, "注意：") || strings.HasPrefix(line, "注：") {
			note := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(line, "注意："), "注："))
			entry.Notes = appendJoinedText(entry.Notes, note)
			inPhraseSection = false
			continue
		}

		if item := parsePhraseLine(line); item != nil && (inPhraseSection || strings.HasPrefix(line, "1.") || strings.HasPrefix(line, "2.")) {
			entry.Phrases = append(entry.Phrases, *item)
			continue
		}
	}

	return entry, true
}

func isDictionaryHeadwordLine(line string) bool {
	if len(line) < 3 || !startsWithLatinLetter(line) {
		return false
	}
	return dictHeadwordPattern.MatchString(line)
}

func parseDictionaryHeadwordLine(line string) (string, []string, string, bool) {
	matches := dictHeadwordPattern.FindStringSubmatch(line)
	if len(matches) != 4 {
		return "", nil, "", false
	}

	lemma := strings.TrimSpace(matches[1])
	posRaw := strings.TrimSpace(matches[2])
	meaning := strings.TrimSpace(matches[3])
	if lemma == "" || meaning == "" {
		return "", nil, "", false
	}

	posTokens := strings.Fields(posRaw)
	return lemma, posTokens, meaning, true
}

func buildLocalSenses(posTokens []string, meaning string) []models.VocabularySense {
	parts := splitMeaningParts(meaning)
	senses := make([]models.VocabularySense, 0, len(parts))
	if len(posTokens) == 0 {
		posTokens = []string{""}
	}

	switch {
	case len(posTokens) == 1:
		for index, part := range parts {
			senses = append(senses, models.VocabularySense{
				PartOfSpeech: strings.TrimSpace(posTokens[0]),
				MeaningZh:    part,
				SenseOrder:   index + 1,
			})
		}
	default:
		for index, pos := range posTokens {
			meaningPart := ""
			if index < len(parts) {
				meaningPart = parts[index]
			} else if len(parts) > 0 {
				meaningPart = parts[len(parts)-1]
			}
			if meaningPart == "" {
				continue
			}
			senses = append(senses, models.VocabularySense{
				PartOfSpeech: strings.TrimSpace(pos),
				MeaningZh:    meaningPart,
				SenseOrder:   index + 1,
			})
		}
	}

	if len(senses) == 0 && meaning != "" {
		senses = append(senses, models.VocabularySense{
			PartOfSpeech: strings.TrimSpace(firstNonEmptyString(posTokens...)),
			MeaningZh:    strings.TrimSpace(meaning),
			SenseOrder:   1,
		})
	}
	return senses
}

func splitMeaningParts(meaning string) []string {
	rawParts := strings.FieldsFunc(meaning, func(r rune) bool {
		return r == '；' || r == ';'
	})
	parts := make([]string, 0, len(rawParts))
	for _, rawPart := range rawParts {
		part := strings.TrimSpace(rawPart)
		if part == "" {
			continue
		}
		parts = append(parts, part)
	}
	if len(parts) == 0 && strings.TrimSpace(meaning) != "" {
		return []string{strings.TrimSpace(meaning)}
	}
	return parts
}

func parsePhraseLine(line string) *parsedPhrase {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" {
		return nil
	}
	if matches := dictPhraseItemPattern.FindStringSubmatch(trimmed); len(matches) > 1 {
		trimmed = strings.TrimSpace(matches[1])
	}
	if !startsWithLatinLetter(trimmed) {
		return nil
	}

	phrase := trimmed
	definition := ""
	if matches := dictChineseSplitPattern.FindStringSubmatch(trimmed); len(matches) == 3 {
		phrase = strings.TrimSpace(matches[1])
		definition = strings.TrimSpace(matches[2])
	}

	phrase = strings.TrimSpace(strings.TrimSuffix(phrase, "："))
	if phrase == "" {
		return nil
	}

	return &parsedPhrase{
		Lemma:             phrase,
		NormalizedLemma:   models.NormalizeLookupToken(phrase),
		DefinitionSummary: definition,
	}
}

func containsChinese(value string) bool {
	for _, r := range value {
		if unicode.Is(unicode.Han, r) {
			return true
		}
	}
	return false
}

func startsWithLatinLetter(value string) bool {
	for _, r := range strings.TrimSpace(value) {
		return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z')
	}
	return false
}

func appendJoinedText(base string, next string) string {
	base = strings.TrimSpace(base)
	next = strings.TrimSpace(next)
	if next == "" {
		return base
	}
	if base == "" {
		return next
	}
	return base + "\n" + next
}

func firstNonEmptyString(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
