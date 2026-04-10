package scanner

import (
	"testing"

	"exam-assistant-backend/internal/models"
)

func TestNormalizeLegacyFlatPaperGroupsByType(t *testing.T) {
	t.Parallel()

	parsed := normalizeLegacyFlatPaper([]ParsedQuestion{
		{Type: models.QuestionTypeGrammarFill, Stem: "31. She _____ happy."},
		{Type: models.QuestionTypeSingleChoice, Stem: "21. Which one is right?"},
		{Type: models.QuestionTypeSingleChoice, Stem: "22. Another one?"},
	})

	if len(parsed.Sections) != 2 {
		t.Fatalf("expected 2 sections, got %d", len(parsed.Sections))
	}
	if parsed.Sections[0].QuestionTypeCode != models.QuestionTypeSingleChoice {
		t.Fatalf("unexpected first section type: %s", parsed.Sections[0].QuestionTypeCode)
	}
	if len(parsed.Sections[0].Questions) != 2 {
		t.Fatalf("unexpected single choice count: %d", len(parsed.Sections[0].Questions))
	}
	if parsed.Sections[1].QuestionTypeCode != models.QuestionTypeGrammarFill {
		t.Fatalf("unexpected second section type: %s", parsed.Sections[1].QuestionTypeCode)
	}
}

func TestExtractAndParseJSONSupportsStructuredPaper(t *testing.T) {
	t.Parallel()

	raw := `{
		"sections":[
			{
				"title":"阅读理解",
				"question_type_code":"reading_comprehension",
				"groups":[
					{
						"title":"A篇",
						"material_text":"Passage text",
						"questions":[
							{
								"type":"reading_comprehension",
								"stem":"41. What is the best title?",
								"options":[{"key":"A","text":"A title"},{"key":"B","text":"B title"}],
								"answer":"A"
							}
						]
					}
				]
			}
		]
	}`

	parsed, err := extractAndParseJSON(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(parsed.Sections) != 1 {
		t.Fatalf("unexpected section count: %d", len(parsed.Sections))
	}
	if len(parsed.Sections[0].Groups) != 1 {
		t.Fatalf("unexpected group count: %d", len(parsed.Sections[0].Groups))
	}
	if parsed.Sections[0].Groups[0].QuestionTypeCode != models.QuestionTypeReadingComprehend {
		t.Fatalf("unexpected group type: %s", parsed.Sections[0].Groups[0].QuestionTypeCode)
	}
}
