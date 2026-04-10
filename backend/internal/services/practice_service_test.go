package services

import (
	"testing"

	"exam-assistant-backend/internal/models"
)

func TestBuildPracticeUnitsKeepsQuestionGroupTogether(t *testing.T) {
	t.Parallel()

	groupID := uint(7)
	questions := []models.ExamQuestion{
		{
			ID:               1,
			GroupID:          &groupID,
			QuestionTypeCode: models.QuestionTypeReadingComprehend,
			Group: &models.QuestionGroup{
				ID:                    groupID,
				QuestionTypeCode:      models.QuestionTypeReadingComprehend,
				Title:                 "A篇",
				MaterialText:          "A passage",
				RequiresMaterialFirst: true,
			},
		},
		{
			ID:               2,
			GroupID:          &groupID,
			QuestionTypeCode: models.QuestionTypeReadingComprehend,
			Group: &models.QuestionGroup{
				ID:                    groupID,
				QuestionTypeCode:      models.QuestionTypeReadingComprehend,
				Title:                 "A篇",
				MaterialText:          "A passage",
				RequiresMaterialFirst: true,
			},
		},
		{
			ID:               3,
			QuestionTypeCode: models.QuestionTypeSingleChoice,
		},
	}

	units := buildPracticeUnits(questions)
	if len(units) != 2 {
		t.Fatalf("expected 2 units, got %d", len(units))
	}
	if len(units[0].Questions) != 2 {
		t.Fatalf("expected grouped unit to contain 2 questions, got %d", len(units[0].Questions))
	}
	if !units[0].RequiresMaterialFirst {
		t.Fatalf("expected first unit to require material first")
	}
	if len(units[1].Questions) != 1 {
		t.Fatalf("expected standalone unit to contain 1 question, got %d", len(units[1].Questions))
	}
}
