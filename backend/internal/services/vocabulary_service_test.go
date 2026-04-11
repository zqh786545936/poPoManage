package services

import (
	"context"
	"strings"
	"testing"
	"time"

	"exam-assistant-backend/internal/ai"
	"exam-assistant-backend/internal/models"
)

type stubLLMClient struct {
	content string
	err     error
}

func (s stubLLMClient) Complete(ctx context.Context, prompt string, options ai.CompletionOptions) (string, error) {
	return s.content, s.err
}

func (s stubLLMClient) Provider() string {
	return "stub"
}

func (s stubLLMClient) Model() string {
	return "stub-model"
}

func TestApplyVocabularyEnrichmentBuildsStructuredDetails(t *testing.T) {
	t.Parallel()

	entry := models.VocabularyEntry{
		Lemma:           "record",
		NormalizedLemma: "record",
		EntryType:       models.VocabularyEntryTypeWord,
		SchoolStage:     "junior",
	}
	senses := []models.VocabularySense{
		{PartOfSpeech: "n.", MeaningZh: "记录"},
	}
	examples := []models.VocabularyExample{
		{EnglishSentence: "Keep a record.", ExampleType: "dictionary"},
	}
	relations := []models.VocabularyRelation{}
	forms := []models.VocabularyForm{}
	analyzedAt := time.Now()

	applyVocabularyEnrichment(
		&entry,
		&senses,
		&examples,
		&relations,
		&forms,
		vocabularyEnrichmentResponse{
			Lemma:               "record",
			EntryType:           models.VocabularyEntryTypeWord,
			DifficultyFramework: models.VocabularyDifficultyFrameworkSchoolV2,
			DifficultyCode:      models.VocabularyDifficultyJuniorCore,
			DifficultyLevel:     3,
			CurriculumScopeCode: models.VocabularyScopeInStage,
			PrimaryPOS:          "n./v.",
			PhoneticUK:          "/rɪˈkɔːd/",
			PhoneticUS:          "/rɪˈkɔːrd/",
			DefinitionSummary:   "记录；录制",
			UsageNote:           "名词和动词重音不同",
			MemoryTip:           "注意重音位置",
			CommonError:         "不要混淆 noun 和 verb 的读音",
			Senses: []vocabularyEnrichmentSense{
				{PartOfSpeech: "n.", MeaningZh: "记录", MeaningEn: "written account"},
				{PartOfSpeech: "v.", MeaningZh: "记录；录制", MeaningEn: "to store information"},
			},
			Relations: []vocabularyEnrichmentRelation{
				{RelationType: models.VocabularyRelationSynonym, RelatedText: "note"},
				{RelationType: models.VocabularyRelationAntonym, RelatedText: "erase"},
			},
			Forms: []vocabularyEnrichmentForm{
				{FormType: models.VocabularyFormThirdPerson, FormValue: "records"},
				{FormType: models.VocabularyFormPastTense, FormValue: "recorded"},
			},
		},
		analyzedAt,
	)

	if entry.DifficultyCode != models.VocabularyDifficultyJuniorCore {
		t.Fatalf("unexpected difficulty code: %s", entry.DifficultyCode)
	}
	if entry.CurriculumScopeCode != models.VocabularyScopeInStage {
		t.Fatalf("unexpected scope code: %s", entry.CurriculumScopeCode)
	}
	if len(senses) != 2 {
		t.Fatalf("expected 2 senses, got %d", len(senses))
	}
	if len(relations) != 2 {
		t.Fatalf("expected 2 relations, got %d", len(relations))
	}
	if relations[0].NormalizedRelated != "note" {
		t.Fatalf("unexpected normalized related text: %s", relations[0].NormalizedRelated)
	}
	if len(forms) != 2 {
		t.Fatalf("expected 2 forms, got %d", len(forms))
	}
	if entry.LastAnalyzedAt == nil {
		t.Fatalf("expected analyzed time to be set")
	}
}

func TestEnrichVocabularySingleReturnsDetailedParseError(t *testing.T) {
	t.Parallel()

	_, _, err := enrichVocabularySingle(context.Background(), stubLLMClient{
		content: "```json\n[{\"lemma\":\"record\",}]\n```",
	}, parsedVocabularyEntry{
		Lemma:           "record",
		NormalizedLemma: "record",
	})
	if err == nil {
		t.Fatalf("expected parse error")
	}
	if !strings.Contains(err.Error(), "LLM response parse failed") {
		t.Fatalf("expected detailed parse error, got %v", err)
	}
	if !strings.Contains(err.Error(), "response=") {
		t.Fatalf("expected response snippet in error, got %v", err)
	}
}
