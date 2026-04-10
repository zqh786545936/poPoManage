package scanner

import (
	"regexp"
	"strings"

	"exam-assistant-backend/internal/models"
)

var leadingQuestionNoPattern = regexp.MustCompile(`^\s*(?:第\s*)?(\d{1,3})\s*(?:题|[.．、\)）])\s*`)
var answerSplitPattern = regexp.MustCompile(`[,，;/、]+`)
var blankParenPattern = regexp.MustCompile(`[（(]\s*[_＿\s]{0,12}\s*[)）]`)
var blankUnderlinePattern = regexp.MustCompile(`[_＿]{2,}`)
var blankDashPattern = regexp.MustCompile(`[—-]{3,}`)
var blankWhitespacePattern = regexp.MustCompile(`(?i)([A-Za-z0-9,.!?;:'"”’)\]])\s{3,}([A-Za-z(“"'‘\[])`)

func buildQuestionRecord(sectionID *uint, groupID *uint, sourceOrder int, parsed ParsedQuestion, usedNumbers map[int]struct{}) models.ExamQuestion {
	questionNo, cleanedStem := extractQuestionNo(parsed.Stem)
	if questionNo <= 0 || hasQuestionNumber(usedNumbers, questionNo) {
		questionNo = nextAvailableQuestionNo(usedNumbers, sourceOrder)
	}
	usedNumbers[questionNo] = struct{}{}

	questionTypeCode := models.NormalizeQuestionTypeCode(parsed.Type)
	if questionTypeCode == "" {
		questionTypeCode = models.QuestionTypeSingleChoice
	}

	return models.ExamQuestion{
		SectionID:        sectionID,
		GroupID:          groupID,
		QuestionNo:       questionNo,
		SubQuestionNo:    0,
		SourceOrder:      sourceOrder,
		QuestionTypeCode: questionTypeCode,
		QuestionStem:     normalizeQuestionStemForStorage(cleanedStem),
		CorrectAnswer:    strings.TrimSpace(parsed.Answer),
		SolutionThought:  strings.TrimSpace(parsed.Solution),
		ErrorAnalysis:    models.JSONB(parsed.ErrorAnalysis),
	}
}

func buildQuestionOptions(questionID uint, parsed ParsedQuestion) []models.QuestionOption {
	options := make([]models.QuestionOption, 0, len(parsed.Options))
	for index, option := range parsed.Options {
		sourceKey := normalizeOptionKey(option.Key)
		options = append(options, models.QuestionOption{
			QuestionID:  questionID,
			SourceKey:   sourceKey,
			OptionText:  strings.TrimSpace(option.Text),
			SourceOrder: index + 1,
			IsCorrect:   isCorrectOption(sourceKey, option.Text, parsed.Answer),
		})
	}
	return options
}

func buildQuestionAnswers(questionID uint, parsed ParsedQuestion) []models.QuestionAnswer {
	questionTypeCode := models.NormalizeQuestionTypeCode(parsed.Type)
	if models.QuestionTypeUsesOptionAnswer(questionTypeCode) && len(parsed.Options) > 0 {
		return nil
	}

	rawAnswers := splitAnswerValues(parsed.Answer)
	answers := make([]models.QuestionAnswer, 0, len(rawAnswers))
	for index, answer := range rawAnswers {
		normalized := models.NormalizeLookupToken(answer)
		if normalized == "" {
			continue
		}
		answers = append(answers, models.QuestionAnswer{
			QuestionID:       questionID,
			AnswerText:       answer,
			NormalizedAnswer: normalized,
			AnswerOrder:      index + 1,
		})
	}
	return answers
}

func buildQuestionCoreWords(questionID uint, parsed ParsedQuestion) []models.QuestionCoreWord {
	values := dedupePreserveOrder(parsed.CoreWords)
	words := make([]models.QuestionCoreWord, 0, len(values))
	for index, word := range values {
		normalized := models.NormalizeLookupToken(word)
		if normalized == "" {
			continue
		}
		words = append(words, models.QuestionCoreWord{
			QuestionID:     questionID,
			Word:           word,
			NormalizedWord: normalized,
			SortOrder:      index + 1,
		})
	}
	return words
}

func buildKnowledgePoints(questionID uint, parsed ParsedQuestion) []models.QuestionKnowledgePoint {
	values := dedupePreserveOrder(parsed.KnowledgePoints)
	points := make([]models.QuestionKnowledgePoint, 0, len(values))
	for index, point := range values {
		normalized := models.NormalizeLookupToken(point)
		if normalized == "" {
			continue
		}
		points = append(points, models.QuestionKnowledgePoint{
			QuestionID:      questionID,
			KnowledgePoint:  point,
			NormalizedPoint: normalized,
			SortOrder:       index + 1,
		})
	}
	return points
}

func extractQuestionNo(stem string) (int, string) {
	stem = strings.TrimSpace(stem)
	matches := leadingQuestionNoPattern.FindStringSubmatch(stem)
	if len(matches) < 2 {
		return 0, stem
	}

	questionNo := atoiOrZero(matches[1])
	cleaned := strings.TrimSpace(leadingQuestionNoPattern.ReplaceAllString(stem, ""))
	if cleaned == "" {
		cleaned = stem
	}
	return questionNo, cleaned
}

func splitAnswerValues(raw string) []string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}

	parts := answerSplitPattern.Split(raw, -1)
	seen := make(map[string]struct{}, len(parts))
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		normalized := models.NormalizeLookupToken(value)
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, value)
	}
	if len(result) == 0 {
		return []string{raw}
	}
	return result
}

func dedupePreserveOrder(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		cleaned := strings.TrimSpace(value)
		if cleaned == "" {
			continue
		}
		normalized := models.NormalizeLookupToken(cleaned)
		if _, ok := seen[normalized]; ok {
			continue
		}
		seen[normalized] = struct{}{}
		result = append(result, cleaned)
	}
	return result
}

func isCorrectOption(sourceKey string, optionText string, answer string) bool {
	normalizedAnswer := normalizeOptionKey(answer)
	if normalizedAnswer != "" && normalizedAnswer == sourceKey {
		return true
	}
	return models.NormalizeLookupToken(optionText) != "" &&
		models.NormalizeLookupToken(optionText) == models.NormalizeLookupToken(answer)
}

func normalizeOptionKey(raw string) string {
	value := strings.TrimSpace(strings.ToUpper(raw))
	value = strings.Trim(value, ".．、:：()（） ")
	if len(value) == 1 && value[0] >= 'A' && value[0] <= 'Z' {
		return value
	}
	return value
}

func hasQuestionNumber(used map[int]struct{}, questionNo int) bool {
	_, ok := used[questionNo]
	return ok
}

func nextAvailableQuestionNo(used map[int]struct{}, fallback int) int {
	if fallback <= 0 {
		fallback = 1
	}
	for current := fallback; ; current++ {
		if _, ok := used[current]; !ok {
			return current
		}
	}
}

func buildSectionRecord(sourceOrder int, parsed ParsedSection) models.PaperSection {
	questionTypeCode := models.NormalizeQuestionTypeCode(parsed.QuestionTypeCode)
	if questionTypeCode == "" {
		questionTypeCode = inferSectionQuestionType(parsed)
	}

	return models.PaperSection{
		SectionCode:      questionTypeCode,
		SectionName:      strings.TrimSpace(firstNonEmpty(parsed.Title, defaultSectionTitle(questionTypeCode))),
		QuestionTypeCode: questionTypeCode,
		Instructions:     strings.TrimSpace(parsed.Instructions),
		SourceOrder:      sourceOrder,
	}
}

func buildQuestionGroupRecord(sectionID *uint, sourceOrder int, groupNo int, parsed ParsedQuestionGroup) models.QuestionGroup {
	questionTypeCode := models.NormalizeQuestionTypeCode(parsed.QuestionTypeCode)
	if questionTypeCode == "" {
		questionTypeCode = inferQuestionTypeFromQuestions(parsed.Questions)
	}

	requiresMaterialFirst := len(strings.TrimSpace(parsed.MaterialText)) > 0
	displayMode := "question_only"
	for _, item := range models.DefaultQuestionTypeSeeds() {
		if item.Code == questionTypeCode {
			if item.RequiresMaterialFirst {
				requiresMaterialFirst = true
			}
			break
		}
	}
	if requiresMaterialFirst {
		displayMode = "material_then_questions"
	}

	return models.QuestionGroup{
		SectionID:             sectionID,
		GroupNo:               groupNo,
		SourceOrder:           sourceOrder,
		QuestionTypeCode:      questionTypeCode,
		Title:                 strings.TrimSpace(parsed.Title),
		Instructions:          strings.TrimSpace(parsed.Instructions),
		MaterialText:          strings.TrimSpace(parsed.MaterialText),
		MaterialMetadata:      models.JSONB(parsed.MaterialMetadata),
		RequiresMaterialFirst: requiresMaterialFirst,
		DisplayMode:           displayMode,
	}
}

func mergeGroupCoreWords(parsed ParsedQuestionGroup, question ParsedQuestion) []string {
	values := append([]string{}, parsed.CoreWords...)
	values = append(values, question.CoreWords...)
	return dedupePreserveOrder(values)
}

func mergeGroupKnowledgePoints(parsed ParsedQuestionGroup, question ParsedQuestion) []string {
	values := append([]string{}, parsed.KnowledgePoints...)
	values = append(values, question.KnowledgePoints...)
	return dedupePreserveOrder(values)
}

func atoiOrZero(raw string) int {
	result := 0
	for _, char := range raw {
		if char < '0' || char > '9' {
			return 0
		}
		result = result*10 + int(char-'0')
	}
	return result
}

func normalizeQuestionStemForStorage(stem string) string {
	normalized := strings.TrimSpace(stem)
	if normalized == "" {
		return normalized
	}

	normalized = blankParenPattern.ReplaceAllString(normalized, "_____")
	normalized = blankUnderlinePattern.ReplaceAllString(normalized, "_____")
	normalized = blankDashPattern.ReplaceAllString(normalized, "_____")
	normalized = blankWhitespacePattern.ReplaceAllString(normalized, "${1} _____ ${2}")
	normalized = strings.Join(strings.Fields(normalized), " ")
	normalized = strings.ReplaceAll(normalized, "_____ .", "_____.")
	normalized = strings.ReplaceAll(normalized, "_____ ,", "_____,")
	normalized = strings.ReplaceAll(normalized, "_____ ?", "_____?")
	normalized = strings.ReplaceAll(normalized, "_____ !", "_____!")
	return normalized
}
