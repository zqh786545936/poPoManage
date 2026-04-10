package scanner

import (
	"fmt"
	"sort"
	"strings"

	"exam-assistant-backend/internal/models"
)

type ParsedPaper struct {
	Questions []ParsedQuestion `json:"questions"`
	Sections  []ParsedSection  `json:"sections"`
}

type ParsedSection struct {
	Title            string                `json:"title"`
	Instructions     string                `json:"instructions"`
	QuestionTypeCode string                `json:"question_type_code"`
	Groups           []ParsedQuestionGroup `json:"groups"`
	Questions        []ParsedQuestion      `json:"questions"`
}

type ParsedQuestionGroup struct {
	Title            string                 `json:"title"`
	Instructions     string                 `json:"instructions"`
	QuestionTypeCode string                 `json:"question_type_code"`
	MaterialText     string                 `json:"material_text"`
	MaterialMetadata map[string]interface{} `json:"material_metadata"`
	CoreWords        []string               `json:"core_words"`
	KnowledgePoints  []string               `json:"knowledge_points"`
	Questions        []ParsedQuestion       `json:"questions"`
}

type normalizedParsedSection struct {
	Title            string
	QuestionTypeCode string
	Questions        []ParsedQuestion
}

func normalizeParsedPaper(parsed ParsedPaper) ParsedPaper {
	if len(parsed.Questions) > 0 {
		return normalizeLegacyFlatPaper(parsed.Questions)
	}
	if len(parsed.Sections) > 0 {
		normalized := ParsedPaper{Sections: make([]ParsedSection, 0, len(parsed.Sections))}
		for _, section := range parsed.Sections {
			normalizedSection := ParsedSection{
				Title:            strings.TrimSpace(section.Title),
				Instructions:     strings.TrimSpace(section.Instructions),
				QuestionTypeCode: models.NormalizeQuestionTypeCode(section.QuestionTypeCode),
			}
			if len(section.Groups) > 0 {
				normalizedSection.Groups = make([]ParsedQuestionGroup, 0, len(section.Groups))
				for _, group := range section.Groups {
					normalizedGroup := ParsedQuestionGroup{
						Title:            strings.TrimSpace(group.Title),
						Instructions:     strings.TrimSpace(group.Instructions),
						QuestionTypeCode: models.NormalizeQuestionTypeCode(firstNonEmpty(group.QuestionTypeCode, normalizedSection.QuestionTypeCode)),
						MaterialText:     strings.TrimSpace(group.MaterialText),
						MaterialMetadata: group.MaterialMetadata,
						CoreWords:        dedupePreserveOrder(group.CoreWords),
						KnowledgePoints:  dedupePreserveOrder(group.KnowledgePoints),
						Questions:        normalizeQuestionSlice(group.Questions),
					}
					if normalizedGroup.QuestionTypeCode == "" {
						normalizedGroup.QuestionTypeCode = inferQuestionTypeFromQuestions(normalizedGroup.Questions)
					}
					normalizedSection.Groups = append(normalizedSection.Groups, normalizedGroup)
				}
			}
			if len(section.Questions) > 0 {
				normalizedSection.Questions = normalizeQuestionSlice(section.Questions)
			}
			if normalizedSection.QuestionTypeCode == "" {
				normalizedSection.QuestionTypeCode = inferSectionQuestionType(normalizedSection)
			}
			normalized.Sections = append(normalized.Sections, normalizedSection)
		}
		return normalized
	}

	return ParsedPaper{}
}

func normalizeLegacyFlatPaper(questions []ParsedQuestion) ParsedPaper {
	normalizedQuestions := normalizeQuestionSlice(questions)
	buckets := make(map[string]*normalizedParsedSection)
	order := make([]string, 0)
	for _, question := range normalizedQuestions {
		typeCode := models.NormalizeQuestionTypeCode(question.Type)
		if typeCode == "" {
			typeCode = models.QuestionTypeSingleChoice
			question.Type = typeCode
		}
		bucket, ok := buckets[typeCode]
		if !ok {
			bucket = &normalizedParsedSection{
				Title:            defaultSectionTitle(typeCode),
				QuestionTypeCode: typeCode,
			}
			buckets[typeCode] = bucket
			order = append(order, typeCode)
		}
		bucket.Questions = append(bucket.Questions, question)
	}

	result := ParsedPaper{Sections: make([]ParsedSection, 0, len(order))}
	sort.SliceStable(order, func(i, j int) bool {
		return questionTypeSortOrder(order[i]) < questionTypeSortOrder(order[j])
	})
	for _, typeCode := range order {
		bucket := buckets[typeCode]
		result.Sections = append(result.Sections, ParsedSection{
			Title:            bucket.Title,
			QuestionTypeCode: bucket.QuestionTypeCode,
			Questions:        bucket.Questions,
		})
	}
	return result
}

func normalizeQuestionSlice(questions []ParsedQuestion) []ParsedQuestion {
	result := make([]ParsedQuestion, 0, len(questions))
	for _, question := range questions {
		question.Type = models.NormalizeQuestionTypeCode(question.Type)
		question.Stem = strings.TrimSpace(question.Stem)
		question.Answer = strings.TrimSpace(question.Answer)
		question.Solution = strings.TrimSpace(question.Solution)
		question.CoreWords = dedupePreserveOrder(question.CoreWords)
		question.KnowledgePoints = dedupePreserveOrder(question.KnowledgePoints)
		result = append(result, question)
	}
	return result
}

func inferSectionQuestionType(section ParsedSection) string {
	if section.QuestionTypeCode != "" {
		return section.QuestionTypeCode
	}
	for _, group := range section.Groups {
		if group.QuestionTypeCode != "" {
			return group.QuestionTypeCode
		}
	}
	for _, question := range section.Questions {
		if normalized := models.NormalizeQuestionTypeCode(question.Type); normalized != "" {
			return normalized
		}
	}
	return models.QuestionTypeSingleChoice
}

func inferQuestionTypeFromQuestions(questions []ParsedQuestion) string {
	for _, question := range questions {
		if normalized := models.NormalizeQuestionTypeCode(question.Type); normalized != "" {
			return normalized
		}
	}
	return models.QuestionTypeSingleChoice
}

func defaultSectionTitle(questionTypeCode string) string {
	for _, item := range models.DefaultQuestionTypeSeeds() {
		if item.Code == questionTypeCode {
			return item.DisplayName
		}
	}
	return fmt.Sprintf("%s题", questionTypeCode)
}

func questionTypeSortOrder(questionTypeCode string) int {
	for _, item := range models.DefaultQuestionTypeSeeds() {
		if item.Code == questionTypeCode {
			return item.SortOrder
		}
	}
	return 9999
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}
