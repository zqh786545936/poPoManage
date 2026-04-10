package services

import (
	"errors"
	"fmt"
	"math/rand"
	"strings"
	"time"

	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/models"

	"gorm.io/gorm"
)

type CreatePracticeSessionRequest struct {
	PaperID          uint   `json:"paper_id"`
	RegionCode       string `json:"region_code"`
	SchoolStage      string `json:"school_stage"`
	Word             string `json:"word"`
	QuestionTypeCode string `json:"question_type_code"`
	Limit            int    `json:"limit"`
	ShuffleQuestions *bool  `json:"shuffle_questions"`
	ShuffleOptions   *bool  `json:"shuffle_options"`
}

type PracticeOptionDTO struct {
	SessionOptionID uint   `json:"session_option_id"`
	OptionID        uint   `json:"option_id"`
	DisplayOrder    int    `json:"display_order"`
	DisplayKey      string `json:"display_key"`
	Text            string `json:"text"`
}

type PracticeGroupDTO struct {
	SessionGroupID        uint                  `json:"session_group_id"`
	QuestionGroupID       *uint                 `json:"question_group_id"`
	DisplayOrder          int                   `json:"display_order"`
	QuestionTypeCode      string                `json:"question_type_code"`
	Title                 string                `json:"title"`
	Instructions          string                `json:"instructions"`
	MaterialText          string                `json:"material_text"`
	RequiresMaterialFirst bool                  `json:"requires_material_first"`
	Type                  *QuestionTypeDTO      `json:"type,omitempty"`
	Questions             []PracticeQuestionDTO `json:"questions"`
}

type PracticeQuestionDTO struct {
	SessionQuestionID   uint                `json:"session_question_id"`
	SessionGroupID      *uint               `json:"session_group_id"`
	QuestionID          uint                `json:"question_id"`
	DisplayOrder        int                 `json:"display_order"`
	DisplayOrderInGroup int                 `json:"display_order_in_group"`
	GroupID             *uint               `json:"group_id"`
	QuestionNo          int                 `json:"question_no"`
	SubQuestionNo       int                 `json:"sub_question_no"`
	QuestionTypeCode    string              `json:"question_type_code"`
	QuestionStem        string              `json:"question_stem"`
	Options             []PracticeOptionDTO `json:"options"`
	CoreWords           []string            `json:"core_words"`
	KnowledgePoints     []string            `json:"knowledge_points"`
	Group               *QuestionGroupDTO   `json:"group,omitempty"`
	Type                *QuestionTypeDTO    `json:"type,omitempty"`
	Paper               PaperBrief          `json:"paper"`
	UserAnswer          string              `json:"user_answer"`
	IsCorrect           *bool               `json:"is_correct"`
}

type PracticeSessionDTO struct {
	ID               uint                  `json:"id"`
	PaperID          *uint                 `json:"paper_id"`
	RegionCode       string                `json:"region_code"`
	SchoolStage      string                `json:"school_stage"`
	WordFilter       string                `json:"word_filter"`
	ShuffleQuestions bool                  `json:"shuffle_questions"`
	ShuffleOptions   bool                  `json:"shuffle_options"`
	Status           string                `json:"status"`
	TotalQuestions   int                   `json:"total_questions"`
	TotalGroups      int                   `json:"total_groups"`
	Groups           []PracticeGroupDTO    `json:"groups"`
	Questions        []PracticeQuestionDTO `json:"questions"`
}

type PracticeSubmissionRequest struct {
	Answers []PracticeSubmissionAnswer `json:"answers"`
}

type PracticeSubmissionAnswer struct {
	SessionQuestionID uint   `json:"session_question_id"`
	SessionOptionID   *uint  `json:"session_option_id"`
	Answer            string `json:"answer"`
}

type PracticeSubmissionResult struct {
	SessionQuestionID uint         `json:"session_question_id"`
	QuestionID        uint         `json:"question_id"`
	QuestionNo        int          `json:"question_no"`
	UserAnswer        string       `json:"user_answer"`
	IsCorrect         bool         `json:"is_correct"`
	CorrectAnswer     string       `json:"correct_answer"`
	CorrectOptionKey  string       `json:"correct_option_key"`
	AcceptedAnswers   []string     `json:"accepted_answers"`
	SolutionThought   string       `json:"solution_thought"`
	ErrorAnalysis     models.JSONB `json:"error_analysis"`
}

type PracticeSubmissionResponse struct {
	SessionID      uint                       `json:"session_id"`
	Status         string                     `json:"status"`
	SubmittedCount int                        `json:"submitted_count"`
	Results        []PracticeSubmissionResult `json:"results"`
}

func CreatePracticeSession(request CreatePracticeSessionRequest) (*PracticeSessionDTO, error) {
	if request.Limit <= 0 {
		request.Limit = 20
	}
	if request.Limit > 200 {
		request.Limit = 200
	}
	shuffleQuestions := true
	if request.ShuffleQuestions != nil {
		shuffleQuestions = *request.ShuffleQuestions
	}
	shuffleOptions := true
	if request.ShuffleOptions != nil {
		shuffleOptions = *request.ShuffleOptions
	}

	questions, err := FindQuestions(QuestionFilter{
		Word:             request.Word,
		RegionCode:       request.RegionCode,
		SchoolStage:      request.SchoolStage,
		PaperID:          request.PaperID,
		QuestionTypeCode: request.QuestionTypeCode,
	})
	if err != nil {
		return nil, err
	}
	if len(questions) == 0 {
		return nil, gorm.ErrRecordNotFound
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	if shuffleQuestions {
		rng.Shuffle(len(questions), func(i, j int) {
			questions[i], questions[j] = questions[j], questions[i]
		})
	}
	if request.Limit < len(questions) {
		questions = questions[:request.Limit]
	}

	session := models.PracticeSession{
		RegionCode:       strings.TrimSpace(request.RegionCode),
		SchoolStage:      strings.TrimSpace(request.SchoolStage),
		WordFilter:       strings.TrimSpace(request.Word),
		ShuffleQuestions: shuffleQuestions,
		ShuffleOptions:   shuffleOptions,
		Status:           "created",
	}
	if request.PaperID > 0 {
		session.PaperID = &request.PaperID
	}

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&session).Error; err != nil {
			return err
		}

		units := buildPracticeUnits(questions)
		if shuffleQuestions {
			rng.Shuffle(len(units), func(i, j int) {
				units[i], units[j] = units[j], units[i]
			})
		}

		flatQuestions := 0
		for groupIndex, unit := range units {
			sessionGroup := models.PracticeSessionGroup{
				SessionID:             session.ID,
				QuestionGroupID:       unit.QuestionGroupID,
				QuestionTypeCode:      unit.QuestionTypeCode,
				DisplayOrder:          groupIndex + 1,
				Title:                 unit.Title,
				Instructions:          unit.Instructions,
				MaterialText:          unit.MaterialText,
				RequiresMaterialFirst: unit.RequiresMaterialFirst,
			}
			if err := tx.Create(&sessionGroup).Error; err != nil {
				return err
			}

			for questionIndex, question := range unit.Questions {
				flatQuestions++
				sessionQuestion := models.SessionQuestion{
					SessionID:           session.ID,
					SessionGroupID:      &sessionGroup.ID,
					QuestionID:          question.ID,
					DisplayOrder:        flatQuestions,
					DisplayOrderInGroup: questionIndex + 1,
				}
				if err := tx.Create(&sessionQuestion).Error; err != nil {
					return err
				}

				options := append([]models.QuestionOption(nil), question.Options...)
				if shuffleOptions {
					rng.Shuffle(len(options), func(i, j int) {
						options[i], options[j] = options[j], options[i]
					})
				}

				for optionIndex, option := range options {
					sessionOption := models.SessionQuestionOption{
						SessionQuestionID: sessionQuestion.ID,
						QuestionOptionID:  option.ID,
						DisplayOrder:      optionIndex + 1,
						DisplayKey:        displayKeyForOrder(optionIndex),
					}
					if err := tx.Create(&sessionOption).Error; err != nil {
						return err
					}
				}
			}
		}

		return tx.Model(&session).Updates(map[string]interface{}{
			"status":          "ready",
			"total_questions": flatQuestions,
			"total_groups":    len(units),
		}).Error
	})
	if err != nil {
		return nil, err
	}

	return GetPracticeSession(session.ID)
}

func GetPracticeSession(id uint) (*PracticeSessionDTO, error) {
	var session models.PracticeSession
	err := db.DB.
		Preload("Paper").
		Preload("SessionGroups", func(query *gorm.DB) *gorm.DB {
			return query.Order("display_order ASC")
		}).
		Preload("SessionGroups.Type").
		Preload("SessionQuestions", func(query *gorm.DB) *gorm.DB {
			return query.Order("display_order ASC")
		}).
		Preload("SessionQuestions.Question").
		Preload("SessionQuestions.Question.Group").
		Preload("SessionQuestions.Question.Group.Type").
		Preload("SessionQuestions.Question.Type").
		Preload("SessionQuestions.Question.Paper").
		Preload("SessionQuestions.Question.CoreWords", orderBySortOrder).
		Preload("SessionQuestions.Question.KnowledgePoints", orderBySortOrder).
		Preload("SessionQuestions.Group").
		Preload("SessionQuestions.SessionOptions", func(query *gorm.DB) *gorm.DB {
			return query.Order("display_order ASC")
		}).
		Preload("SessionQuestions.SessionOptions.QuestionOption").
		First(&session, id).Error
	if err != nil {
		return nil, err
	}

	dto := buildPracticeSessionDTO(session)
	return &dto, nil
}

func SubmitPracticeSession(id uint, request PracticeSubmissionRequest) (*PracticeSubmissionResponse, error) {
	if len(request.Answers) == 0 {
		return nil, errors.New("answers is required")
	}

	var session models.PracticeSession
	err := db.DB.
		Preload("SessionGroups").
		Preload("SessionQuestions").
		Preload("SessionQuestions.Question").
		Preload("SessionQuestions.Question.Group").
		Preload("SessionQuestions.Question.Type").
		Preload("SessionQuestions.Question.Answers", orderByAnswerOrder).
		Preload("SessionQuestions.Question.Options", orderBySourceOrder).
		Preload("SessionQuestions.SessionOptions", func(query *gorm.DB) *gorm.DB {
			return query.Order("display_order ASC")
		}).
		Preload("SessionQuestions.SessionOptions.QuestionOption").
		First(&session, id).Error
	if err != nil {
		return nil, err
	}

	sessionQuestionByID := make(map[uint]*models.SessionQuestion, len(session.SessionQuestions))
	for index := range session.SessionQuestions {
		sessionQuestion := &session.SessionQuestions[index]
		sessionQuestionByID[sessionQuestion.ID] = sessionQuestion
	}

	results := make([]PracticeSubmissionResult, 0, len(request.Answers))
	now := time.Now()
	status := "in_progress"

	err = db.DB.Transaction(func(tx *gorm.DB) error {
		for _, answer := range request.Answers {
			sessionQuestion, ok := sessionQuestionByID[answer.SessionQuestionID]
			if !ok {
				return fmt.Errorf("session_question_id not found: %d", answer.SessionQuestionID)
			}

			result := evaluateSubmission(*sessionQuestion, answer)
			isCorrect := result.IsCorrect
			if err := tx.Model(&models.SessionQuestion{}).
				Where("id = ?", sessionQuestion.ID).
				Updates(map[string]interface{}{
					"user_answer": result.UserAnswer,
					"is_correct":  &isCorrect,
					"answered_at": &now,
				}).Error; err != nil {
				return err
			}

			sessionQuestion.UserAnswer = result.UserAnswer
			sessionQuestion.IsCorrect = &isCorrect
			sessionQuestion.AnsweredAt = &now
			results = append(results, result)
		}

		var unanswered int64
		if err := tx.Model(&models.SessionQuestion{}).
			Where("session_id = ? AND answered_at IS NULL", session.ID).
			Count(&unanswered).Error; err != nil {
			return err
		}
		if unanswered == 0 {
			status = "completed"
		}
		return tx.Model(&models.PracticeSession{}).Where("id = ?", session.ID).Update("status", status).Error
	})
	if err != nil {
		return nil, err
	}

	return &PracticeSubmissionResponse{
		SessionID:      session.ID,
		Status:         status,
		SubmittedCount: len(results),
		Results:        results,
	}, nil
}

func buildPracticeSessionDTO(session models.PracticeSession) PracticeSessionDTO {
	groupsByID := make(map[uint]*PracticeGroupDTO, len(session.SessionGroups))
	groups := make([]PracticeGroupDTO, 0, len(session.SessionGroups))
	for _, sessionGroup := range session.SessionGroups {
		groupDTO := PracticeGroupDTO{
			SessionGroupID:        sessionGroup.ID,
			QuestionGroupID:       sessionGroup.QuestionGroupID,
			DisplayOrder:          sessionGroup.DisplayOrder,
			QuestionTypeCode:      sessionGroup.QuestionTypeCode,
			Title:                 sessionGroup.Title,
			Instructions:          sessionGroup.Instructions,
			MaterialText:          sessionGroup.MaterialText,
			RequiresMaterialFirst: sessionGroup.RequiresMaterialFirst,
			Questions:             make([]PracticeQuestionDTO, 0),
		}
		if sessionGroup.Type != nil {
			groupDTO.Type = buildQuestionTypeDTO(*sessionGroup.Type)
		}
		groups = append(groups, groupDTO)
		groupsByID[sessionGroup.ID] = &groups[len(groups)-1]
	}

	questions := make([]PracticeQuestionDTO, 0, len(session.SessionQuestions))
	for _, sessionQuestion := range session.SessionQuestions {
		coreWords := make([]string, 0, len(sessionQuestion.Question.CoreWords))
		for _, word := range sessionQuestion.Question.CoreWords {
			coreWords = append(coreWords, word.Word)
		}

		knowledgePoints := make([]string, 0, len(sessionQuestion.Question.KnowledgePoints))
		for _, point := range sessionQuestion.Question.KnowledgePoints {
			knowledgePoints = append(knowledgePoints, point.KnowledgePoint)
		}

		options := make([]PracticeOptionDTO, 0, len(sessionQuestion.SessionOptions))
		for _, option := range sessionQuestion.SessionOptions {
			options = append(options, PracticeOptionDTO{
				SessionOptionID: option.ID,
				OptionID:        option.QuestionOptionID,
				DisplayOrder:    option.DisplayOrder,
				DisplayKey:      option.DisplayKey,
				Text:            option.QuestionOption.OptionText,
			})
		}

		var questionTypeDTO *QuestionTypeDTO
		if sessionQuestion.Question.Type != nil {
			questionTypeDTO = buildQuestionTypeDTO(*sessionQuestion.Question.Type)
		}

		var groupDTO *QuestionGroupDTO
		if sessionQuestion.Question.Group != nil {
			groupDTO = &QuestionGroupDTO{
				ID:                    sessionQuestion.Question.Group.ID,
				GroupNo:               sessionQuestion.Question.Group.GroupNo,
				SourceOrder:           sessionQuestion.Question.Group.SourceOrder,
				QuestionTypeCode:      sessionQuestion.Question.Group.QuestionTypeCode,
				Title:                 sessionQuestion.Question.Group.Title,
				Instructions:          sessionQuestion.Question.Group.Instructions,
				MaterialText:          sessionQuestion.Question.Group.MaterialText,
				RequiresMaterialFirst: sessionQuestion.Question.Group.RequiresMaterialFirst,
				DisplayMode:           sessionQuestion.Question.Group.DisplayMode,
				StartQuestionNo:       sessionQuestion.Question.Group.StartQuestionNo,
				EndQuestionNo:         sessionQuestion.Question.Group.EndQuestionNo,
				QuestionCount:         sessionQuestion.Question.Group.QuestionCount,
			}
			if sessionQuestion.Question.Group.Type != nil {
				groupDTO.Type = buildQuestionTypeDTO(*sessionQuestion.Question.Group.Type)
			}
		}

		questionDTO := PracticeQuestionDTO{
			SessionQuestionID:   sessionQuestion.ID,
			SessionGroupID:      sessionQuestion.SessionGroupID,
			QuestionID:          sessionQuestion.QuestionID,
			DisplayOrder:        sessionQuestion.DisplayOrder,
			DisplayOrderInGroup: sessionQuestion.DisplayOrderInGroup,
			GroupID:             sessionQuestion.Question.GroupID,
			QuestionNo:          sessionQuestion.Question.QuestionNo,
			SubQuestionNo:       sessionQuestion.Question.SubQuestionNo,
			QuestionTypeCode:    sessionQuestion.Question.QuestionTypeCode,
			QuestionStem:        sessionQuestion.Question.QuestionStem,
			Options:             options,
			CoreWords:           coreWords,
			KnowledgePoints:     knowledgePoints,
			Group:               groupDTO,
			Type:                questionTypeDTO,
			Paper: PaperBrief{
				ID:                sessionQuestion.Question.Paper.ID,
				ParsedDisplayName: sessionQuestion.Question.Paper.ParsedDisplayName,
				OriginalFileName:  sessionQuestion.Question.Paper.OriginalFileName,
				SchoolStage:       sessionQuestion.Question.Paper.SchoolStage,
				RegionCode:        sessionQuestion.Question.Paper.RegionCode,
				RegionName:        sessionQuestion.Question.Paper.RegionName,
				ExamYear:          sessionQuestion.Question.Paper.ExamYear,
			},
			UserAnswer: sessionQuestion.UserAnswer,
			IsCorrect:  sessionQuestion.IsCorrect,
		}
		questions = append(questions, questionDTO)
		if sessionQuestion.SessionGroupID != nil {
			if group := groupsByID[*sessionQuestion.SessionGroupID]; group != nil {
				group.Questions = append(group.Questions, questionDTO)
			}
		}
	}

	return PracticeSessionDTO{
		ID:               session.ID,
		PaperID:          session.PaperID,
		RegionCode:       session.RegionCode,
		SchoolStage:      session.SchoolStage,
		WordFilter:       session.WordFilter,
		ShuffleQuestions: session.ShuffleQuestions,
		ShuffleOptions:   session.ShuffleOptions,
		Status:           session.Status,
		TotalQuestions:   session.TotalQuestions,
		TotalGroups:      session.TotalGroups,
		Groups:           groups,
		Questions:        questions,
	}
}

func evaluateSubmission(sessionQuestion models.SessionQuestion, answer PracticeSubmissionAnswer) PracticeSubmissionResult {
	question := sessionQuestion.Question
	result := PracticeSubmissionResult{
		SessionQuestionID: sessionQuestion.ID,
		QuestionID:        question.ID,
		QuestionNo:        question.QuestionNo,
		UserAnswer:        strings.TrimSpace(answer.Answer),
		SolutionThought:   question.SolutionThought,
		ErrorAnalysis:     question.ErrorAnalysis,
	}

	if models.QuestionTypeUsesOptionAnswer(question.QuestionTypeCode) && len(question.Options) > 0 {
		selectedOption, selectedKey := resolveSelectedOption(sessionQuestion, answer)
		result.UserAnswer = selectedKey
		result.CorrectOptionKey = findCorrectOptionKey(sessionQuestion)
		result.CorrectAnswer = result.CorrectOptionKey
		if selectedOption != nil {
			result.IsCorrect = selectedOption.QuestionOption.IsCorrect
		}
		return result
	}

	acceptedAnswers := make([]string, 0, len(question.Answers))
	normalizedAnswer := models.NormalizeLookupToken(answer.Answer)
	for _, accepted := range question.Answers {
		acceptedAnswers = append(acceptedAnswers, accepted.AnswerText)
		if normalizedAnswer != "" && normalizedAnswer == accepted.NormalizedAnswer {
			result.IsCorrect = true
		}
	}
	if len(acceptedAnswers) == 0 && strings.TrimSpace(question.CorrectAnswer) != "" {
		acceptedAnswers = append(acceptedAnswers, question.CorrectAnswer)
		if normalizedAnswer != "" && normalizedAnswer == models.NormalizeLookupToken(question.CorrectAnswer) {
			result.IsCorrect = true
		}
	}
	result.AcceptedAnswers = acceptedAnswers
	result.CorrectAnswer = strings.Join(acceptedAnswers, ", ")
	return result
}

func resolveSelectedOption(sessionQuestion models.SessionQuestion, answer PracticeSubmissionAnswer) (*models.SessionQuestionOption, string) {
	if answer.SessionOptionID != nil {
		for index := range sessionQuestion.SessionOptions {
			option := &sessionQuestion.SessionOptions[index]
			if option.ID == *answer.SessionOptionID {
				return option, option.DisplayKey
			}
		}
	}

	userAnswer := strings.TrimSpace(strings.ToUpper(answer.Answer))
	for index := range sessionQuestion.SessionOptions {
		option := &sessionQuestion.SessionOptions[index]
		if option.DisplayKey == userAnswer ||
			option.QuestionOption.SourceKey == userAnswer ||
			models.NormalizeLookupToken(option.QuestionOption.OptionText) == models.NormalizeLookupToken(answer.Answer) {
			return option, option.DisplayKey
		}
	}
	return nil, strings.TrimSpace(answer.Answer)
}

func findCorrectOptionKey(sessionQuestion models.SessionQuestion) string {
	for _, option := range sessionQuestion.SessionOptions {
		if option.QuestionOption.IsCorrect {
			return option.DisplayKey
		}
	}
	return ""
}

func displayKeyForOrder(index int) string {
	if index < 26 {
		return string(rune('A' + index))
	}

	result := ""
	current := index
	for current >= 0 {
		result = string(rune('A'+(current%26))) + result
		current = current/26 - 1
	}
	return result
}

type practiceUnit struct {
	QuestionGroupID       *uint
	QuestionTypeCode      string
	Title                 string
	Instructions          string
	MaterialText          string
	RequiresMaterialFirst bool
	Questions             []models.ExamQuestion
}

func buildPracticeUnits(questions []models.ExamQuestion) []practiceUnit {
	type groupedUnit struct {
		unit *practiceUnit
	}

	ordered := make([]practiceUnit, 0)
	grouped := make(map[uint]*groupedUnit)
	for _, question := range questions {
		if question.GroupID == nil {
			ordered = append(ordered, practiceUnit{
				QuestionTypeCode:      question.QuestionTypeCode,
				RequiresMaterialFirst: false,
				Questions:             []models.ExamQuestion{question},
			})
			continue
		}

		existing := grouped[*question.GroupID]
		if existing == nil {
			unit := practiceUnit{
				QuestionGroupID:       question.GroupID,
				QuestionTypeCode:      question.QuestionTypeCode,
				RequiresMaterialFirst: false,
				Questions:             make([]models.ExamQuestion, 0, 4),
			}
			if question.Group != nil {
				if strings.TrimSpace(question.Group.QuestionTypeCode) != "" {
					unit.QuestionTypeCode = question.Group.QuestionTypeCode
				}
				unit.Title = question.Group.Title
				unit.Instructions = question.Group.Instructions
				unit.MaterialText = question.Group.MaterialText
				unit.RequiresMaterialFirst = question.Group.RequiresMaterialFirst
			}
			ordered = append(ordered, unit)
			existing = &groupedUnit{
				unit: &ordered[len(ordered)-1],
			}
			grouped[*question.GroupID] = existing
		}
		existing.unit.Questions = append(existing.unit.Questions, question)
	}
	return ordered
}
