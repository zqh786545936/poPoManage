package services

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"exam-assistant-backend/internal/ai"
	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/models"
	"exam-assistant-backend/internal/scanner"

	"gorm.io/gorm"
)

type VocabularyImportRequest struct {
	Dir              string `json:"dir"`
	SchoolStage      string `json:"school_stage"`
	EnableEnrichment bool   `json:"enable_enrichment"`
}

type VocabularyImportSummary struct {
	FilesScanned       int `json:"files_scanned"`
	FilesSkipped       int `json:"files_skipped"`
	EntriesParsed      int `json:"entries_parsed"`
	NewWordsSaved      int `json:"new_words_saved"`
	NewPhrasesSaved    int `json:"new_phrases_saved"`
	DuplicateWords     int `json:"duplicate_words"`
	DuplicatePhrases   int `json:"duplicate_phrases"`
	EnrichedByModel    int `json:"enriched_by_model"`
	EnrichmentFailures int `json:"enrichment_failures"`
}

type VocabularyListFilter struct {
	Query          string
	EntryType      string
	SchoolStage    string
	DifficultyCode string
	Page           int
	PageSize       int
}

type VocabularyEntryDTO struct {
	ID                   uint                    `json:"id"`
	Lemma                string                  `json:"lemma"`
	NormalizedLemma      string                  `json:"normalized_lemma"`
	EntryType            string                  `json:"entry_type"`
	SchoolStage          string                  `json:"school_stage"`
	ParentEntryID        *uint                   `json:"parent_entry_id"`
	RelationType         string                  `json:"relation_type"`
	SourceFileName       string                  `json:"source_file_name"`
	DifficultyFramework  string                  `json:"difficulty_framework"`
	DifficultyCode       string                  `json:"difficulty_code"`
	DifficultyLabel      string                  `json:"difficulty_label"`
	DifficultyLevel      int                     `json:"difficulty_level"`
	CurriculumScopeCode  string                  `json:"curriculum_scope_code"`
	CurriculumScopeLabel string                  `json:"curriculum_scope_label"`
	PrimaryPOS           string                  `json:"primary_pos"`
	PhoneticUK           string                  `json:"phonetic_uk"`
	PhoneticUS           string                  `json:"phonetic_us"`
	DefinitionSummary    string                  `json:"definition_summary"`
	WordRoot             string                  `json:"word_root"`
	Prefix               string                  `json:"prefix"`
	Suffix               string                  `json:"suffix"`
	MorphologyNote       string                  `json:"morphology_note"`
	UsageNote            string                  `json:"usage_note"`
	MemoryTip            string                  `json:"memory_tip"`
	CommonError          string                  `json:"common_error"`
	Notes                string                  `json:"notes"`
	Senses               []VocabularySenseDTO    `json:"senses"`
	Examples             []VocabularyExampleDTO  `json:"examples"`
	Relations            []VocabularyRelationDTO `json:"relations"`
	Forms                []VocabularyFormDTO     `json:"forms"`
	Metadata             models.JSONB            `json:"metadata"`
}

type VocabularySenseDTO struct {
	ID             uint   `json:"id"`
	PartOfSpeech   string `json:"part_of_speech"`
	MeaningZh      string `json:"meaning_zh"`
	MeaningEn      string `json:"meaning_en"`
	UsageNote      string `json:"usage_note"`
	GrammarPattern string `json:"grammar_pattern"`
	SenseOrder     int    `json:"sense_order"`
}

type VocabularyExampleDTO struct {
	ID                 uint   `json:"id"`
	SenseID            *uint  `json:"sense_id"`
	EnglishSentence    string `json:"english_sentence"`
	ChineseTranslation string `json:"chinese_translation"`
	ExampleType        string `json:"example_type"`
	ExampleOrder       int    `json:"example_order"`
}

type VocabularyRelationDTO struct {
	ID                uint   `json:"id"`
	RelationType      string `json:"relation_type"`
	RelatedText       string `json:"related_text"`
	NormalizedRelated string `json:"normalized_related"`
	Note              string `json:"note"`
	SortOrder         int    `json:"sort_order"`
}

type VocabularyFormDTO struct {
	ID          uint   `json:"id"`
	FormType    string `json:"form_type"`
	FormValue   string `json:"form_value"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

type PaginatedVocabularyEntries struct {
	Items []VocabularyEntryDTO `json:"items"`
	Total int64                `json:"total"`
	Page  int                  `json:"page"`
	Limit int                  `json:"limit"`
}

type vocabularyEnrichmentResponse struct {
	Lemma                string                         `json:"lemma"`
	EntryType            string                         `json:"entry_type"`
	DifficultyFramework  string                         `json:"difficulty_framework"`
	DifficultyCode       string                         `json:"difficulty_code"`
	DifficultyLabel      string                         `json:"difficulty_label"`
	DifficultyLevel      int                            `json:"difficulty_level"`
	CurriculumScopeCode  string                         `json:"curriculum_scope_code"`
	CurriculumScopeLabel string                         `json:"curriculum_scope_label"`
	PrimaryPOS           string                         `json:"primary_pos"`
	PhoneticUK           string                         `json:"phonetic_uk"`
	PhoneticUS           string                         `json:"phonetic_us"`
	DefinitionSummary    string                         `json:"definition_summary"`
	WordRoot             string                         `json:"word_root"`
	Prefix               string                         `json:"prefix"`
	Suffix               string                         `json:"suffix"`
	MorphologyNote       string                         `json:"morphology_note"`
	UsageNote            string                         `json:"usage_note"`
	MemoryTip            string                         `json:"memory_tip"`
	CommonError          string                         `json:"common_error"`
	Notes                string                         `json:"notes"`
	Senses               []vocabularyEnrichmentSense    `json:"senses"`
	Examples             []vocabularyEnrichmentExample  `json:"examples"`
	Relations            []vocabularyEnrichmentRelation `json:"relations"`
	Forms                []vocabularyEnrichmentForm     `json:"forms"`
	Metadata             map[string]interface{}         `json:"metadata"`
}

type vocabularyEnrichmentSense struct {
	PartOfSpeech   string `json:"part_of_speech"`
	MeaningZh      string `json:"meaning_zh"`
	MeaningEn      string `json:"meaning_en"`
	UsageNote      string `json:"usage_note"`
	GrammarPattern string `json:"grammar_pattern"`
}

type vocabularyEnrichmentExample struct {
	EnglishSentence    string `json:"english_sentence"`
	ChineseTranslation string `json:"chinese_translation"`
	ExampleType        string `json:"example_type"`
}

type vocabularyEnrichmentRelation struct {
	RelationType string `json:"relation_type"`
	RelatedText  string `json:"related_text"`
	Note         string `json:"note"`
}

type vocabularyEnrichmentForm struct {
	FormType    string `json:"form_type"`
	FormValue   string `json:"form_value"`
	Description string `json:"description"`
}

func ImportVocabularyFromDict(ctx context.Context, request VocabularyImportRequest) (*VocabularyImportSummary, error) {
	rootDir, err := resolveVocabularyRoot(request.Dir)
	if err != nil {
		return nil, err
	}

	schoolStage := normalizeVocabularySchoolStage(request.SchoolStage, filepath.Base(rootDir))
	summary := &VocabularyImportSummary{}

	files, err := listVocabularyFiles(rootDir)
	if err != nil {
		return nil, err
	}

	var llmClient ai.LLMClient
	if request.EnableEnrichment {
		llmClient, _ = ai.NewLLMClientFromEnv()
	}
	for _, filePath := range files {
		summary.FilesScanned++
		result, err := scanner.ExtractText(ctx, filePath)
		if err != nil {
			summary.FilesSkipped++
			continue
		}

		parsedEntries := parseDictionaryText(result.Text, schoolStage)
		summary.EntriesParsed += len(parsedEntries)
		if len(parsedEntries) == 0 {
			continue
		}

		candidateEntries := uniqueParsedEntries(parsedEntries)
		existingLemmas, err := loadExistingVocabularyKeys(candidateEntries)
		if err != nil {
			return nil, err
		}

		enrichedByLemma := map[string]vocabularyEnrichmentResponse{}
		if len(candidateEntries) > 0 && llmClient != nil {
			var failures int
			enrichedByLemma, failures = enrichVocabularyBatch(ctx, llmClient, candidateEntries)
			summary.EnrichmentFailures += failures
			summary.EnrichedByModel += len(enrichedByLemma)
		}

		seenInBatch := make(map[string]struct{}, len(candidateEntries))
		for _, parsedEntry := range candidateEntries {
			var enriched *vocabularyEnrichmentResponse
			if value, ok := enrichedByLemma[parsedEntry.NormalizedLemma]; ok {
				enriched = &value
			}
			finalType := getResolvedEntryType(parsedEntry.EntryType, enriched)
			key := vocabularyUniqueKey(parsedEntry.NormalizedLemma, finalType)
			if _, exists := existingLemmas[key]; exists {
				summary.DuplicateWords++
				continue
			}
			if _, exists := seenInBatch[key]; exists {
				summary.DuplicateWords++
				continue
			}
			seenInBatch[key] = struct{}{}

			savedPhrases, skippedPhrases, saveErr := saveVocabularyEntry(ctx, filepath.Base(filePath), parsedEntry, enriched)
			if saveErr != nil {
				return nil, saveErr
			}
			summary.NewWordsSaved++
			summary.NewPhrasesSaved += savedPhrases
			summary.DuplicatePhrases += skippedPhrases
		}
	}

	return summary, nil
}

func EnrichPendingVocabulary(ctx context.Context, limit int) (int, int, error) {
	if limit <= 0 {
		limit = 200
	}

	client, err := ai.NewLLMClientFromEnv()
	if err != nil {
		return 0, 0, err
	}

	var entries []models.VocabularyEntry
	if err := preloadVocabularyDetails(db.DB).
		Where("last_analyzed_at IS NULL OR COALESCE(difficulty_code, '') = '' OR COALESCE(curriculum_scope_code, '') = ''").
		Order("id ASC").
		Limit(limit).
		Find(&entries).Error; err != nil {
		return 0, 0, err
	}
	if len(entries) == 0 {
		return 0, 0, nil
	}

	parsed := make([]parsedVocabularyEntry, 0, len(entries))
	entryByKey := make(map[string]models.VocabularyEntry, len(entries))
	for _, entry := range entries {
		item := parsedVocabularyEntry{
			Lemma:             entry.Lemma,
			NormalizedLemma:   entry.NormalizedLemma,
			EntryType:         entry.EntryType,
			SchoolStage:       entry.SchoolStage,
			PrimaryPOS:        entry.PrimaryPOS,
			DefinitionSummary: entry.DefinitionSummary,
			RawContent:        entry.RawContent,
		}
		parsed = append(parsed, item)
		entryByKey[entry.NormalizedLemma] = entry
	}

	enrichedByLemma, failedCount := enrichVocabularyBatch(ctx, client, parsed)
	updatedCount := 0
	for key, enriched := range enrichedByLemma {
		entry, ok := entryByKey[key]
		if !ok {
			continue
		}
		if err := updateVocabularyEnrichment(ctx, entry, enriched); err != nil {
			failedCount++
			continue
		}
		updatedCount++
	}
	return updatedCount, failedCount, nil
}

func ListVocabularyEntries(filter VocabularyListFilter) (*PaginatedVocabularyEntries, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	query := db.DB.Model(&models.VocabularyEntry{})
	if strings.TrimSpace(filter.Query) != "" {
		normalized := models.NormalizeLookupToken(filter.Query)
		query = query.Where("normalized_lemma LIKE ?", "%"+normalized+"%")
	}
	if strings.TrimSpace(filter.EntryType) != "" {
		query = query.Where("entry_type = ?", strings.TrimSpace(filter.EntryType))
	}
	if strings.TrimSpace(filter.SchoolStage) != "" {
		query = query.Where("school_stage IN ?", []string{strings.TrimSpace(filter.SchoolStage), "all"})
	}
	if strings.TrimSpace(filter.DifficultyCode) != "" {
		query = query.Where("difficulty_code = ?", strings.TrimSpace(filter.DifficultyCode))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}

	var entries []models.VocabularyEntry
	if err := preloadVocabularyDetails(query).
		Order("difficulty_level ASC").
		Order("normalized_lemma ASC").
		Offset(offset).
		Limit(pageSize).
		Find(&entries).Error; err != nil {
		return nil, err
	}

	items := make([]VocabularyEntryDTO, 0, len(entries))
	for _, entry := range entries {
		items = append(items, buildVocabularyEntryDTO(entry))
	}

	return &PaginatedVocabularyEntries{
		Items: items,
		Total: total,
		Page:  page,
		Limit: pageSize,
	}, nil
}

func GetVocabularyEntry(id uint) (*VocabularyEntryDTO, error) {
	var entry models.VocabularyEntry
	if err := preloadVocabularyDetails(db.DB).
		First(&entry, id).Error; err != nil {
		return nil, err
	}
	dto := buildVocabularyEntryDTO(entry)
	return &dto, nil
}

func preloadVocabularyDetails(query *gorm.DB) *gorm.DB {
	return query.
		Preload("Senses", func(tx *gorm.DB) *gorm.DB { return tx.Order("sense_order ASC") }).
		Preload("Examples", func(tx *gorm.DB) *gorm.DB { return tx.Order("example_order ASC") }).
		Preload("Relations", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order ASC") }).
		Preload("Forms", func(tx *gorm.DB) *gorm.DB { return tx.Order("sort_order ASC") })
}

func resolveVocabularyRoot(dir string) (string, error) {
	base := filepath.Clean(filepath.Join("..", "dict"))
	if strings.TrimSpace(dir) == "" {
		return filepath.Abs(base)
	}
	root, err := filepath.Abs(filepath.Join(base, dir))
	if err != nil {
		return "", err
	}
	baseAbs, err := filepath.Abs(base)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(baseAbs, root)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("dict dir is outside allowed root")
	}
	return root, nil
}

func listVocabularyFiles(rootDir string) ([]string, error) {
	files := make([]string, 0)
	err := filepath.WalkDir(rootDir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.HasPrefix(strings.TrimSpace(d.Name()), "~$") {
			return nil
		}
		switch strings.ToLower(filepath.Ext(path)) {
		case ".doc", ".docx", ".txt", ".md":
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(files)
	return files, nil
}

func normalizeVocabularySchoolStage(requested string, dirName string) string {
	value := strings.TrimSpace(strings.ToLower(requested))
	switch value {
	case "primary", "小学", "xiao":
		return "primary"
	case "junior", "初中", "ju":
		return "junior"
	}

	switch strings.ToLower(strings.TrimSpace(dirName)) {
	case "ju", "junior":
		return "junior"
	case "pri", "primary", "xiao":
		return "primary"
	default:
		return "junior"
	}
}

func loadExistingVocabularyKeys(entries []parsedVocabularyEntry) (map[string]struct{}, error) {
	if len(entries) == 0 {
		return map[string]struct{}{}, nil
	}

	lemmas := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.NormalizedLemma == "" {
			continue
		}
		lemmas = append(lemmas, entry.NormalizedLemma)
	}

	var existing []models.VocabularyEntry
	if err := db.DB.Select("normalized_lemma", "entry_type").Where("normalized_lemma IN ?", lemmas).Find(&existing).Error; err != nil {
		return nil, err
	}

	result := make(map[string]struct{}, len(existing))
	for _, item := range existing {
		result[vocabularyUniqueKey(item.NormalizedLemma, item.EntryType)] = struct{}{}
	}
	return result, nil
}

func vocabularyUniqueKey(normalizedLemma string, entryType string) string {
	return normalizedLemma + "::" + entryType
}

func saveVocabularyEntry(ctx context.Context, sourceFileName string, parsedEntry parsedVocabularyEntry, enriched *vocabularyEnrichmentResponse) (int, int, error) {
	now := time.Now()
	entry := models.VocabularyEntry{
		Lemma:               parsedEntry.Lemma,
		NormalizedLemma:     parsedEntry.NormalizedLemma,
		EntryType:           parsedEntry.EntryType,
		SchoolStage:         parsedEntry.SchoolStage,
		SourceFileName:      sourceFileName,
		SourceDictionary:    "dict",
		DifficultyFramework: models.VocabularyDifficultyFrameworkSchoolV2,
		PrimaryPOS:          parsedEntry.PrimaryPOS,
		DefinitionSummary:   parsedEntry.DefinitionSummary,
		Notes:               parsedEntry.Notes,
		RawContent:          parsedEntry.RawContent,
		LastAnalyzedAt:      nil,
	}

	senses := append([]models.VocabularySense(nil), parsedEntry.Senses...)
	examples := append([]models.VocabularyExample(nil), parsedEntry.Examples...)
	relations := make([]models.VocabularyRelation, 0)
	forms := make([]models.VocabularyForm, 0)
	if enriched != nil {
		applyVocabularyEnrichment(&entry, &senses, &examples, &relations, &forms, *enriched, now)
	}

	savedPhrases := 0
	skippedPhrases := 0
	err := db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var duplicateCount int64
		if err := tx.Model(&models.VocabularyEntry{}).
			Where("normalized_lemma = ? AND entry_type = ?", entry.NormalizedLemma, entry.EntryType).
			Count(&duplicateCount).Error; err != nil {
			return err
		}
		if duplicateCount > 0 {
			return nil
		}

		if err := tx.Create(&entry).Error; err != nil {
			return err
		}

		for index := range senses {
			senses[index].EntryID = entry.ID
			senses[index].SenseOrder = index + 1
		}
		if len(senses) > 0 {
			if err := tx.Create(&senses).Error; err != nil {
				return err
			}
		}

		for index := range examples {
			examples[index].EntryID = entry.ID
			examples[index].ExampleOrder = index + 1
			if examples[index].ExampleType == "" {
				examples[index].ExampleType = "dictionary"
			}
		}
		if len(examples) > 0 {
			if err := tx.Create(&examples).Error; err != nil {
				return err
			}
		}

		for index := range relations {
			relations[index].EntryID = entry.ID
			relations[index].SortOrder = index + 1
		}
		if len(relations) > 0 {
			if err := tx.Create(&relations).Error; err != nil {
				return err
			}
		}

		for index := range forms {
			forms[index].EntryID = entry.ID
			forms[index].SortOrder = index + 1
		}
		if len(forms) > 0 {
			if err := tx.Create(&forms).Error; err != nil {
				return err
			}
		}

		for _, phrase := range parsedEntry.Phrases {
			if phrase.NormalizedLemma == "" {
				continue
			}
			var count int64
			if err := tx.Model(&models.VocabularyEntry{}).
				Where("normalized_lemma = ? AND entry_type = ?", phrase.NormalizedLemma, models.VocabularyEntryTypePhrase).
				Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				skippedPhrases++
				continue
			}

			phraseEntry := models.VocabularyEntry{
				Lemma:                phrase.Lemma,
				NormalizedLemma:      phrase.NormalizedLemma,
				EntryType:            models.VocabularyEntryTypePhrase,
				SchoolStage:          parsedEntry.SchoolStage,
				ParentEntryID:        &entry.ID,
				RelationType:         "phrase",
				SourceFileName:       sourceFileName,
				SourceDictionary:     "dict",
				DifficultyFramework:  entry.DifficultyFramework,
				DifficultyCode:       entry.DifficultyCode,
				DifficultyLabel:      entry.DifficultyLabel,
				DifficultyLevel:      entry.DifficultyLevel,
				CurriculumScopeCode:  entry.CurriculumScopeCode,
				CurriculumScopeLabel: entry.CurriculumScopeLabel,
				DefinitionSummary:    phrase.DefinitionSummary,
				RawContent:           phrase.Lemma,
				LastAnalyzedAt:       entry.LastAnalyzedAt,
			}
			if err := tx.Create(&phraseEntry).Error; err != nil {
				return err
			}
			savedPhrases++
		}
		return nil
	})
	return savedPhrases, skippedPhrases, err
}

func applyVocabularyEnrichment(
	entry *models.VocabularyEntry,
	senses *[]models.VocabularySense,
	examples *[]models.VocabularyExample,
	relations *[]models.VocabularyRelation,
	forms *[]models.VocabularyForm,
	enriched vocabularyEnrichmentResponse,
	analyzedAt time.Time,
) {
	entry.EntryType = getResolvedEntryType(entry.EntryType, &enriched)
	entry.DifficultyFramework = firstNonEmptyString(enriched.DifficultyFramework, models.VocabularyDifficultyFrameworkSchoolV2)
	entry.DifficultyCode = normalizeDifficultyCode(enriched.DifficultyCode)
	entry.DifficultyLabel = firstNonEmptyString(enriched.DifficultyLabel, models.VocabularyDifficultyLabel(entry.DifficultyCode))
	entry.DifficultyLevel = enriched.DifficultyLevel
	entry.CurriculumScopeCode = normalizeScopeCode(enriched.CurriculumScopeCode)
	entry.CurriculumScopeLabel = firstNonEmptyString(enriched.CurriculumScopeLabel, models.VocabularyScopeLabel(entry.CurriculumScopeCode))
	entry.PrimaryPOS = firstNonEmptyString(enriched.PrimaryPOS, entry.PrimaryPOS)
	entry.PhoneticUK = strings.TrimSpace(enriched.PhoneticUK)
	entry.PhoneticUS = strings.TrimSpace(enriched.PhoneticUS)
	entry.DefinitionSummary = firstNonEmptyString(enriched.DefinitionSummary, entry.DefinitionSummary)
	entry.WordRoot = strings.TrimSpace(enriched.WordRoot)
	entry.Prefix = strings.TrimSpace(enriched.Prefix)
	entry.Suffix = strings.TrimSpace(enriched.Suffix)
	entry.MorphologyNote = strings.TrimSpace(enriched.MorphologyNote)
	entry.UsageNote = strings.TrimSpace(enriched.UsageNote)
	entry.MemoryTip = strings.TrimSpace(enriched.MemoryTip)
	entry.CommonError = strings.TrimSpace(enriched.CommonError)
	entry.Notes = appendJoinedText(entry.Notes, enriched.Notes)
	entry.LastAnalyzedAt = &analyzedAt
	if len(enriched.Metadata) > 0 {
		entry.Metadata = models.JSONB(enriched.Metadata)
	}

	if len(enriched.Senses) > 0 {
		rebuilt := make([]models.VocabularySense, 0, len(enriched.Senses))
		for index, item := range enriched.Senses {
			if strings.TrimSpace(item.MeaningZh) == "" {
				continue
			}
			rebuilt = append(rebuilt, models.VocabularySense{
				PartOfSpeech:   strings.TrimSpace(item.PartOfSpeech),
				MeaningZh:      strings.TrimSpace(item.MeaningZh),
				MeaningEn:      strings.TrimSpace(item.MeaningEn),
				UsageNote:      strings.TrimSpace(item.UsageNote),
				GrammarPattern: strings.TrimSpace(item.GrammarPattern),
				SenseOrder:     index + 1,
			})
		}
		if len(rebuilt) > 0 {
			*senses = rebuilt
		}
	}

	if len(enriched.Examples) > 0 {
		rebuilt := make([]models.VocabularyExample, 0, len(enriched.Examples))
		for index, item := range enriched.Examples {
			if strings.TrimSpace(item.EnglishSentence) == "" {
				continue
			}
			rebuilt = append(rebuilt, models.VocabularyExample{
				EnglishSentence:    strings.TrimSpace(item.EnglishSentence),
				ChineseTranslation: strings.TrimSpace(item.ChineseTranslation),
				ExampleType:        firstNonEmptyString(item.ExampleType, "llm"),
				ExampleOrder:       index + 1,
			})
		}
		if len(rebuilt) > 0 {
			*examples = rebuilt
		}
	}

	if len(enriched.Relations) > 0 {
		rebuilt := make([]models.VocabularyRelation, 0, len(enriched.Relations))
		for index, item := range enriched.Relations {
			relatedText := strings.TrimSpace(item.RelatedText)
			if relatedText == "" {
				continue
			}
			relationType := normalizeRelationType(item.RelationType)
			if relationType == "" {
				continue
			}
			rebuilt = append(rebuilt, models.VocabularyRelation{
				RelationType:      relationType,
				RelatedText:       relatedText,
				NormalizedRelated: models.NormalizeLookupToken(relatedText),
				Note:              strings.TrimSpace(item.Note),
				SortOrder:         index + 1,
			})
		}
		if len(rebuilt) > 0 {
			*relations = rebuilt
		}
	}

	if len(enriched.Forms) > 0 {
		rebuilt := make([]models.VocabularyForm, 0, len(enriched.Forms))
		for index, item := range enriched.Forms {
			formValue := strings.TrimSpace(item.FormValue)
			if formValue == "" {
				continue
			}
			formType := normalizeFormType(item.FormType)
			if formType == "" {
				continue
			}
			rebuilt = append(rebuilt, models.VocabularyForm{
				FormType:    formType,
				FormValue:   formValue,
				Description: strings.TrimSpace(item.Description),
				SortOrder:   index + 1,
			})
		}
		if len(rebuilt) > 0 {
			*forms = rebuilt
		}
	}
}

func enrichVocabularyBatch(ctx context.Context, client ai.LLMClient, entries []parsedVocabularyEntry) (map[string]vocabularyEnrichmentResponse, int) {
	const batchSize = 8
	results := make(map[string]vocabularyEnrichmentResponse, len(entries))
	failedCount := 0

	for start := 0; start < len(entries); start += batchSize {
		end := start + batchSize
		if end > len(entries) {
			end = len(entries)
		}
		batch := entries[start:end]
		items, failures := enrichVocabularyBatchWithFallback(ctx, client, batch)
		failedCount += failures
		for _, item := range items {
			key := models.NormalizeLookupToken(item.Lemma)
			if key == "" {
				continue
			}
			results[key] = item
		}
	}

	return results, failedCount
}

func enrichVocabularyBatchWithFallback(ctx context.Context, client ai.LLMClient, entries []parsedVocabularyEntry) ([]vocabularyEnrichmentResponse, int) {
	if len(entries) == 0 {
		return nil, 0
	}

	prompt := buildVocabularyEnrichmentPrompt(entries)
	content, err := client.Complete(ctx, prompt, ai.CompletionOptions{Temperature: 0.1})
	if err == nil {
		items, parseErr := parseVocabularyEnrichmentResponse(content)
		if parseErr == nil {
			return items, maxInt(0, len(entries)-len(items))
		}
	}

	if len(entries) == 1 {
		return nil, 1
	}

	middle := len(entries) / 2
	leftItems, leftFailures := enrichVocabularyBatchWithFallback(ctx, client, entries[:middle])
	rightItems, rightFailures := enrichVocabularyBatchWithFallback(ctx, client, entries[middle:])
	return append(leftItems, rightItems...), leftFailures + rightFailures
}

func buildVocabularyEnrichmentPrompt(entries []parsedVocabularyEntry) string {
	payloadBytes, _ := json.Marshal(entries)
	return `You are a structured English vocabulary analysis engine for a Chinese learning app.

Return ONLY a JSON array. Do not use markdown. Do not add explanations.

Each output item must match one input entry and use this schema:
{
  "lemma": "original lemma",
  "entry_type": "word|phrase",
  "difficulty_framework": "school_vocab_v2",
  "difficulty_code": "primary_core|junior_foundation|junior_core|senior_extension|beyond_curriculum",
  "difficulty_label": "Chinese label matching the code",
  "difficulty_level": 1-5,
  "curriculum_scope_code": "in_scope|adjacent_scope|out_of_scope",
  "curriculum_scope_label": "Chinese label matching the code",
  "primary_pos": "main part of speech",
  "phonetic_uk": "UK IPA if known, otherwise empty string",
  "phonetic_us": "US IPA if known, otherwise empty string",
  "definition_summary": "short Chinese summary",
  "word_root": "root or empty string",
  "prefix": "prefix or empty string",
  "suffix": "suffix or empty string",
  "morphology_note": "Chinese morphology explanation",
  "usage_note": "Chinese usage note",
  "memory_tip": "Chinese memory tip",
  "common_error": "Chinese common mistake note",
  "notes": "other Chinese notes",
  "senses": [
    {
      "part_of_speech": "n./v./adj....",
      "meaning_zh": "Chinese meaning",
      "meaning_en": "English meaning",
      "usage_note": "Chinese usage note for this sense",
      "grammar_pattern": "grammar pattern or empty string"
    }
  ],
  "examples": [
    {
      "english_sentence": "example sentence",
      "chinese_translation": "Chinese translation",
      "example_type": "dictionary|llm"
    }
  ],
  "relations": [
    {
      "relation_type": "synonym|antonym|phrase|collocation|derivative|confusable",
      "related_text": "related word or phrase",
      "note": "Chinese note"
    }
  ],
  "forms": [
    {
      "form_type": "plural|third_person_singular|past_tense|past_participle|present_participle|comparative|superlative|noun_form|verb_form|adjective_form|adverb_form",
      "form_value": "surface form",
      "description": "Chinese note"
    }
  ],
  "metadata": {
    "learning_scene": "optional Chinese learning scene",
    "register": "optional style/register note"
  }
}

Difficulty standard:
- primary_core: normal primary school core vocabulary.
- junior_foundation: easy but valid junior high vocabulary.
- junior_core: high-frequency junior high core word or phrase.
- senior_extension: mostly senior high extension.
- beyond_curriculum: clearly beyond normal school curriculum.

Curriculum scope standard:
- in_scope: clearly suitable for the input school stage.
- adjacent_scope: slightly below or above the input school stage.
- out_of_scope: clearly outside the input school stage.

Rules:
1. Keep output aligned with the input lemma. Do not invent unrelated lemmas.
2. Prefer correcting bad source data instead of copying errors.
3. If the entry has multiple parts of speech, return multiple senses.
4. If the input school stage is junior but the lemma is not junior-level, explicitly mark it as adjacent_scope or out_of_scope.
5. Keep examples concise, at most 2.
6. If information is uncertain, leave fields empty instead of fabricating.

Input entries:
` + string(payloadBytes)
}

func parseVocabularyEnrichmentResponse(content string) ([]vocabularyEnrichmentResponse, error) {
	content = strings.TrimSpace(content)
	if strings.HasPrefix(content, "{") {
		var item vocabularyEnrichmentResponse
		if err := json.Unmarshal([]byte(content), &item); err == nil {
			return []vocabularyEnrichmentResponse{item}, nil
		}
	}
	if !strings.HasPrefix(content, "[") {
		start := strings.Index(content, "[")
		end := strings.LastIndex(content, "]")
		if start >= 0 && end > start {
			content = content[start : end+1]
		} else {
			objectStart := strings.Index(content, "{")
			objectEnd := strings.LastIndex(content, "}")
			if objectStart >= 0 && objectEnd > objectStart {
				content = content[objectStart : objectEnd+1]
				var item vocabularyEnrichmentResponse
				if err := json.Unmarshal([]byte(content), &item); err == nil {
					return []vocabularyEnrichmentResponse{item}, nil
				}
			}
		}
	}

	var items []vocabularyEnrichmentResponse
	if err := json.Unmarshal([]byte(content), &items); err != nil {
		return nil, err
	}
	return items, nil
}

func updateVocabularyEnrichment(ctx context.Context, entry models.VocabularyEntry, enriched vocabularyEnrichmentResponse) error {
	now := time.Now()
	senses := make([]models.VocabularySense, 0, len(enriched.Senses))
	examples := make([]models.VocabularyExample, 0, len(enriched.Examples))
	relations := make([]models.VocabularyRelation, 0, len(enriched.Relations))
	forms := make([]models.VocabularyForm, 0, len(enriched.Forms))
	updatedEntry := entry
	applyVocabularyEnrichment(&updatedEntry, &senses, &examples, &relations, &forms, enriched, now)

	return db.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.VocabularyEntry{}).
			Where("id = ?", entry.ID).
			Updates(map[string]interface{}{
				"entry_type":             updatedEntry.EntryType,
				"difficulty_framework":   updatedEntry.DifficultyFramework,
				"difficulty_code":        updatedEntry.DifficultyCode,
				"difficulty_label":       updatedEntry.DifficultyLabel,
				"difficulty_level":       updatedEntry.DifficultyLevel,
				"curriculum_scope_code":  updatedEntry.CurriculumScopeCode,
				"curriculum_scope_label": updatedEntry.CurriculumScopeLabel,
				"primary_pos":            updatedEntry.PrimaryPOS,
				"phonetic_uk":            updatedEntry.PhoneticUK,
				"phonetic_us":            updatedEntry.PhoneticUS,
				"definition_summary":     updatedEntry.DefinitionSummary,
				"word_root":              updatedEntry.WordRoot,
				"prefix":                 updatedEntry.Prefix,
				"suffix":                 updatedEntry.Suffix,
				"morphology_note":        updatedEntry.MorphologyNote,
				"usage_note":             updatedEntry.UsageNote,
				"memory_tip":             updatedEntry.MemoryTip,
				"common_error":           updatedEntry.CommonError,
				"notes":                  updatedEntry.Notes,
				"metadata":               updatedEntry.Metadata,
				"last_analyzed_at":       updatedEntry.LastAnalyzedAt,
			}).Error; err != nil {
			return err
		}

		if len(senses) > 0 {
			if err := tx.Where("entry_id = ?", entry.ID).Delete(&models.VocabularySense{}).Error; err != nil {
				return err
			}
			for index := range senses {
				senses[index].EntryID = entry.ID
				senses[index].SenseOrder = index + 1
			}
			if err := tx.Create(&senses).Error; err != nil {
				return err
			}
		}

		if len(examples) > 0 {
			if err := tx.Where("entry_id = ?", entry.ID).Delete(&models.VocabularyExample{}).Error; err != nil {
				return err
			}
			for index := range examples {
				examples[index].EntryID = entry.ID
				examples[index].ExampleOrder = index + 1
				if examples[index].ExampleType == "" {
					examples[index].ExampleType = "llm"
				}
			}
			if err := tx.Create(&examples).Error; err != nil {
				return err
			}
		}

		if err := tx.Where("entry_id = ?", entry.ID).Delete(&models.VocabularyRelation{}).Error; err != nil {
			return err
		}
		for index := range relations {
			relations[index].EntryID = entry.ID
			relations[index].SortOrder = index + 1
		}
		if len(relations) > 0 {
			if err := tx.Create(&relations).Error; err != nil {
				return err
			}
		}

		if err := tx.Where("entry_id = ?", entry.ID).Delete(&models.VocabularyForm{}).Error; err != nil {
			return err
		}
		for index := range forms {
			forms[index].EntryID = entry.ID
			forms[index].SortOrder = index + 1
		}
		if len(forms) > 0 {
			if err := tx.Create(&forms).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func maxInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}

func uniqueParsedEntries(entries []parsedVocabularyEntry) []parsedVocabularyEntry {
	result := make([]parsedVocabularyEntry, 0, len(entries))
	seen := make(map[string]struct{}, len(entries))
	for _, entry := range entries {
		key := entry.NormalizedLemma
		if key == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, entry)
	}
	return result
}

func getResolvedEntryType(current string, enriched *vocabularyEnrichmentResponse) string {
	if enriched != nil {
		switch strings.TrimSpace(enriched.EntryType) {
		case models.VocabularyEntryTypeWord:
			return models.VocabularyEntryTypeWord
		case models.VocabularyEntryTypePhrase:
			return models.VocabularyEntryTypePhrase
		}
	}
	if strings.TrimSpace(current) == models.VocabularyEntryTypePhrase {
		return models.VocabularyEntryTypePhrase
	}
	return models.VocabularyEntryTypeWord
}

func normalizeDifficultyCode(code string) string {
	switch strings.TrimSpace(code) {
	case models.VocabularyDifficultyPrimaryCore:
		return models.VocabularyDifficultyPrimaryCore
	case models.VocabularyDifficultyJuniorFoundation:
		return models.VocabularyDifficultyJuniorFoundation
	case models.VocabularyDifficultyJuniorCore:
		return models.VocabularyDifficultyJuniorCore
	case models.VocabularyDifficultySeniorExtension:
		return models.VocabularyDifficultySeniorExtension
	case models.VocabularyDifficultyBeyond:
		return models.VocabularyDifficultyBeyond
	default:
		return ""
	}
}

func normalizeScopeCode(code string) string {
	switch strings.TrimSpace(code) {
	case models.VocabularyScopeInStage:
		return models.VocabularyScopeInStage
	case models.VocabularyScopeNearStage:
		return models.VocabularyScopeNearStage
	case models.VocabularyScopeOutOfStage:
		return models.VocabularyScopeOutOfStage
	default:
		return ""
	}
}

func normalizeRelationType(value string) string {
	switch strings.TrimSpace(value) {
	case models.VocabularyRelationSynonym:
		return models.VocabularyRelationSynonym
	case models.VocabularyRelationAntonym:
		return models.VocabularyRelationAntonym
	case models.VocabularyRelationPhrase:
		return models.VocabularyRelationPhrase
	case models.VocabularyRelationCollocation:
		return models.VocabularyRelationCollocation
	case models.VocabularyRelationDerivative:
		return models.VocabularyRelationDerivative
	case models.VocabularyRelationConfusable:
		return models.VocabularyRelationConfusable
	default:
		return ""
	}
}

func normalizeFormType(value string) string {
	switch strings.TrimSpace(value) {
	case models.VocabularyFormPlural:
		return models.VocabularyFormPlural
	case models.VocabularyFormThirdPerson:
		return models.VocabularyFormThirdPerson
	case models.VocabularyFormPastTense:
		return models.VocabularyFormPastTense
	case models.VocabularyFormPastParticiple:
		return models.VocabularyFormPastParticiple
	case models.VocabularyFormPresentParticiple:
		return models.VocabularyFormPresentParticiple
	case models.VocabularyFormComparative:
		return models.VocabularyFormComparative
	case models.VocabularyFormSuperlative:
		return models.VocabularyFormSuperlative
	case models.VocabularyFormNoun:
		return models.VocabularyFormNoun
	case models.VocabularyFormVerb:
		return models.VocabularyFormVerb
	case models.VocabularyFormAdjective:
		return models.VocabularyFormAdjective
	case models.VocabularyFormAdverb:
		return models.VocabularyFormAdverb
	default:
		return ""
	}
}

func buildVocabularyEntryDTO(entry models.VocabularyEntry) VocabularyEntryDTO {
	senses := make([]VocabularySenseDTO, 0, len(entry.Senses))
	for _, sense := range entry.Senses {
		senses = append(senses, VocabularySenseDTO{
			ID:             sense.ID,
			PartOfSpeech:   sense.PartOfSpeech,
			MeaningZh:      sense.MeaningZh,
			MeaningEn:      sense.MeaningEn,
			UsageNote:      sense.UsageNote,
			GrammarPattern: sense.GrammarPattern,
			SenseOrder:     sense.SenseOrder,
		})
	}

	examples := make([]VocabularyExampleDTO, 0, len(entry.Examples))
	for _, example := range entry.Examples {
		examples = append(examples, VocabularyExampleDTO{
			ID:                 example.ID,
			SenseID:            example.SenseID,
			EnglishSentence:    example.EnglishSentence,
			ChineseTranslation: example.ChineseTranslation,
			ExampleType:        example.ExampleType,
			ExampleOrder:       example.ExampleOrder,
		})
	}

	relations := make([]VocabularyRelationDTO, 0, len(entry.Relations))
	for _, relation := range entry.Relations {
		relations = append(relations, VocabularyRelationDTO{
			ID:                relation.ID,
			RelationType:      relation.RelationType,
			RelatedText:       relation.RelatedText,
			NormalizedRelated: relation.NormalizedRelated,
			Note:              relation.Note,
			SortOrder:         relation.SortOrder,
		})
	}

	forms := make([]VocabularyFormDTO, 0, len(entry.Forms))
	for _, form := range entry.Forms {
		forms = append(forms, VocabularyFormDTO{
			ID:          form.ID,
			FormType:    form.FormType,
			FormValue:   form.FormValue,
			Description: form.Description,
			SortOrder:   form.SortOrder,
		})
	}

	return VocabularyEntryDTO{
		ID:                   entry.ID,
		Lemma:                entry.Lemma,
		NormalizedLemma:      entry.NormalizedLemma,
		EntryType:            entry.EntryType,
		SchoolStage:          entry.SchoolStage,
		ParentEntryID:        entry.ParentEntryID,
		RelationType:         entry.RelationType,
		SourceFileName:       entry.SourceFileName,
		DifficultyFramework:  entry.DifficultyFramework,
		DifficultyCode:       entry.DifficultyCode,
		DifficultyLabel:      entry.DifficultyLabel,
		DifficultyLevel:      entry.DifficultyLevel,
		CurriculumScopeCode:  entry.CurriculumScopeCode,
		CurriculumScopeLabel: entry.CurriculumScopeLabel,
		PrimaryPOS:           entry.PrimaryPOS,
		PhoneticUK:           entry.PhoneticUK,
		PhoneticUS:           entry.PhoneticUS,
		DefinitionSummary:    entry.DefinitionSummary,
		WordRoot:             entry.WordRoot,
		Prefix:               entry.Prefix,
		Suffix:               entry.Suffix,
		MorphologyNote:       entry.MorphologyNote,
		UsageNote:            entry.UsageNote,
		MemoryTip:            entry.MemoryTip,
		CommonError:          entry.CommonError,
		Notes:                entry.Notes,
		Senses:               senses,
		Examples:             examples,
		Relations:            relations,
		Forms:                forms,
		Metadata:             entry.Metadata,
	}
}
