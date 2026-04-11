package services

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"exam-assistant-backend/internal/ai"
	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/models"

	"gorm.io/gorm"
)

type VocabularyAudioGenerateRequest struct {
	EntryIDs         []uint `json:"entry_ids"`
	Query            string `json:"query"`
	EntryType        string `json:"entry_type"`
	SchoolStage      string `json:"school_stage"`
	DifficultyCode   string `json:"difficulty_code"`
	Limit            int    `json:"limit"`
	Accent           string `json:"accent"`
	IncludeExamples  bool   `json:"include_examples"`
	OnlyMissingAudio bool   `json:"only_missing_audio"`
}

type VocabularyAudioGenerateSummary struct {
	EntriesSelected       int `json:"entries_selected"`
	WordAudioGenerated    int `json:"word_audio_generated"`
	ExampleAudioGenerated int `json:"example_audio_generated"`
	Skipped               int `json:"skipped"`
	Failed                int `json:"failed"`
}

const vocabularyAudioPublicRoutePrefix = "/api/vocabulary/audio"

func GenerateVocabularyAudio(ctx context.Context, request VocabularyAudioGenerateRequest) (*VocabularyAudioGenerateSummary, error) {
	client, err := ai.NewTTSClientFromEnv()
	if err != nil {
		return nil, err
	}

	limit := request.Limit
	if limit <= 0 {
		limit = 10
	}

	accent := normalizeAudioAccent(request.Accent)
	outputRoot, err := ResolveVocabularyAudioOutputRoot()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(outputRoot, 0o755); err != nil {
		return nil, err
	}

	query := preloadVocabularyDetails(db.DB.Model(&models.VocabularyEntry{})).Order("id ASC")
	if len(request.EntryIDs) > 0 {
		query = query.Where("id IN ?", request.EntryIDs)
	} else {
		query = applyVocabularyListFilter(query, VocabularyListFilter{
			Query:          request.Query,
			EntryType:      request.EntryType,
			SchoolStage:    request.SchoolStage,
			DifficultyCode: request.DifficultyCode,
		})
		query = query.Limit(limit)
	}

	var entries []models.VocabularyEntry
	if err := query.Find(&entries).Error; err != nil {
		return nil, err
	}

	summary := &VocabularyAudioGenerateSummary{
		EntriesSelected: len(entries),
	}
	for _, entry := range entries {
		wordGenerated, wordFailed, wordSkipped := generateEntryWordAudio(ctx, client, outputRoot, entry, accent, request.OnlyMissingAudio)
		summary.WordAudioGenerated += wordGenerated
		summary.Failed += wordFailed
		summary.Skipped += wordSkipped

		if !request.IncludeExamples {
			continue
		}

		exampleGenerated, exampleFailed, exampleSkipped := generateEntryExampleAudio(ctx, client, outputRoot, entry, accent, request.OnlyMissingAudio)
		summary.ExampleAudioGenerated += exampleGenerated
		summary.Failed += exampleFailed
		summary.Skipped += exampleSkipped
	}

	return summary, nil
}

func generateEntryWordAudio(ctx context.Context, client ai.TTSClient, outputRoot string, entry models.VocabularyEntry, accent string, onlyMissing bool) (generated int, failed int, skipped int) {
	text := strings.TrimSpace(entry.Lemma)
	if text == "" {
		return 0, 0, 1
	}

	outputPath := filepath.Join(outputRoot, fmt.Sprintf("entry_%d", entry.ID), fmt.Sprintf("word_%s.wav", accent))
	result, err := generateVocabularyAudioAsset(ctx, client, outputPath, entry.ID, nil, models.VocabularyAudioTypeWord, accent, text, onlyMissing)
	if err != nil {
		return 0, 1, 0
	}
	if result == "generated" {
		return 1, 0, 0
	}
	return 0, 0, 1
}

func generateEntryExampleAudio(ctx context.Context, client ai.TTSClient, outputRoot string, entry models.VocabularyEntry, accent string, onlyMissing bool) (generated int, failed int, skipped int) {
	for _, example := range entry.Examples {
		text := strings.TrimSpace(example.EnglishSentence)
		if text == "" {
			skipped++
			continue
		}

		exampleID := example.ID
		outputPath := filepath.Join(outputRoot, fmt.Sprintf("entry_%d", entry.ID), fmt.Sprintf("example_%d_%s.wav", example.ID, accent))
		result, err := generateVocabularyAudioAsset(ctx, client, outputPath, entry.ID, &exampleID, models.VocabularyAudioTypeExample, accent, text, onlyMissing)
		if err != nil {
			failed++
			continue
		}
		if result == "generated" {
			generated++
			continue
		}
		skipped++
	}
	return generated, failed, skipped
}

func generateVocabularyAudioAsset(ctx context.Context, client ai.TTSClient, outputPath string, entryID uint, exampleID *uint, audioType string, accent string, text string, onlyMissing bool) (string, error) {
	asset, err := findOrInitVocabularyAudioAsset(entryID, exampleID, audioType, accent)
	if err != nil {
		return "", err
	}

	if onlyMissing && asset.Status == models.VocabularyAudioStatusSuccess && fileExists(asset.StoragePath) {
		return "skipped", nil
	}

	if err := os.MkdirAll(filepath.Dir(outputPath), 0o755); err != nil {
		return "", err
	}

	asset.EntryID = entryID
	asset.ExampleID = exampleID
	asset.AudioType = audioType
	asset.Accent = accent
	asset.TextContent = text
	asset.StoragePath = outputPath
	asset.FileFormat = "wav"
	asset.Provider = client.Provider()
	asset.Status = models.VocabularyAudioStatusProcessing
	asset.ErrorMessage = ""
	if err := db.DB.WithContext(ctx).Save(&asset).Error; err != nil {
		return "", err
	}

	ttsResult, err := client.Synthesize(ctx, ai.TTSRequest{
		Text:       text,
		OutputPath: outputPath,
	})
	if err != nil {
		asset.Status = models.VocabularyAudioStatusFailed
		asset.ErrorMessage = err.Error()
		_ = db.DB.WithContext(ctx).Save(&asset).Error
		return "", err
	}

	asset.Status = models.VocabularyAudioStatusSuccess
	asset.VoiceName = strings.TrimSpace(ttsResult.VoiceName)
	asset.FileFormat = firstNonEmptyString(ttsResult.Format, "wav")
	asset.ErrorMessage = ""
	if err := db.DB.WithContext(ctx).Save(&asset).Error; err != nil {
		return "", err
	}

	return "generated", nil
}

func findOrInitVocabularyAudioAsset(entryID uint, exampleID *uint, audioType string, accent string) (models.VocabularyAudioAsset, error) {
	var asset models.VocabularyAudioAsset
	query := db.DB.Where("entry_id = ? AND audio_type = ? AND accent = ?", entryID, audioType, accent)
	if exampleID == nil {
		query = query.Where("example_id IS NULL")
	} else {
		query = query.Where("example_id = ?", *exampleID)
	}
	result := query.Limit(1).Find(&asset)
	if result.Error != nil {
		return models.VocabularyAudioAsset{}, result.Error
	}
	if result.RowsAffected == 0 {
		return models.VocabularyAudioAsset{}, nil
	}
	if asset.ID == 0 {
		if result.Error == gorm.ErrRecordNotFound {
			return models.VocabularyAudioAsset{}, nil
		}
		return models.VocabularyAudioAsset{}, result.Error
	}
	return asset, nil
}

func ResolveVocabularyAudioOutputRoot() (string, error) {
	return filepath.Abs(filepath.Join("storage", "audio", "vocabulary"))
}

func buildVocabularyAudioPublicURL(storagePath string) string {
	outputRoot, err := ResolveVocabularyAudioOutputRoot()
	if err != nil {
		return ""
	}
	return buildVocabularyAudioPublicURLFromRoot(storagePath, outputRoot)
}

func buildVocabularyAudioPublicURLFromRoot(storagePath string, outputRoot string) string {
	cleanPath := strings.TrimSpace(storagePath)
	if cleanPath == "" {
		return ""
	}

	absPath, err := filepath.Abs(cleanPath)
	if err != nil {
		return ""
	}
	absRoot, err := filepath.Abs(strings.TrimSpace(outputRoot))
	if err != nil {
		return ""
	}

	relPath, err := filepath.Rel(absRoot, absPath)
	if err != nil {
		return ""
	}
	if relPath == "." || relPath == ".." || strings.HasPrefix(relPath, ".."+string(filepath.Separator)) {
		return ""
	}

	return vocabularyAudioPublicRoutePrefix + "/" + strings.TrimPrefix(filepath.ToSlash(relPath), "/")
}

func normalizeAudioAccent(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "uk":
		return "uk"
	default:
		return "us"
	}
}

func fileExists(path string) bool {
	if strings.TrimSpace(path) == "" {
		return false
	}
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
