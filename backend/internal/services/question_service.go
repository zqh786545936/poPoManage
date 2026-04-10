package services

import (
	"strings"
	"time"

	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/models"

	"gorm.io/gorm"
)

type PaperSummary struct {
	ID                uint       `json:"id"`
	OriginalFileName  string     `json:"original_file_name"`
	ParsedDisplayName string     `json:"parsed_display_name"`
	SchoolStage       string     `json:"school_stage"`
	RegionCode        string     `json:"region_code"`
	RegionName        string     `json:"region_name"`
	ExamYear          int        `json:"exam_year"`
	Status            string     `json:"status"`
	QuestionCount     int        `json:"question_count"`
	ParsedAt          *time.Time `json:"parsed_at"`
	CreatedAt         time.Time  `json:"created_at"`
}

type RegionSummary struct {
	RegionCode    string `json:"region_code"`
	RegionName    string `json:"region_name"`
	PaperCount    int64  `json:"paper_count"`
	QuestionCount int64  `json:"question_count"`
}

type PaperBrief struct {
	ID                uint   `json:"id"`
	ParsedDisplayName string `json:"parsed_display_name"`
	OriginalFileName  string `json:"original_file_name"`
	SchoolStage       string `json:"school_stage"`
	RegionCode        string `json:"region_code"`
	RegionName        string `json:"region_name"`
	ExamYear          int    `json:"exam_year"`
}

type QuestionTypeDTO struct {
	Code                  string `json:"code"`
	DisplayName           string `json:"display_name"`
	SchoolStage           string `json:"school_stage"`
	Category              string `json:"category"`
	AnswerMode            string `json:"answer_mode"`
	RequiresMaterialFirst bool   `json:"requires_material_first"`
	HasChildQuestions     bool   `json:"has_child_questions"`
	SupportsOptions       bool   `json:"supports_options"`
	SupportsBlank         bool   `json:"supports_blank"`
	IsObjective           bool   `json:"is_objective"`
	SortOrder             int    `json:"sort_order"`
}

type SectionDTO struct {
	ID               uint   `json:"id"`
	SectionCode      string `json:"section_code"`
	SectionName      string `json:"section_name"`
	QuestionTypeCode string `json:"question_type_code"`
	Instructions     string `json:"instructions"`
	SourceOrder      int    `json:"source_order"`
	QuestionCount    int    `json:"question_count"`
}

type QuestionGroupDTO struct {
	ID                    uint             `json:"id"`
	GroupNo               int              `json:"group_no"`
	SourceOrder           int              `json:"source_order"`
	QuestionTypeCode      string           `json:"question_type_code"`
	Title                 string           `json:"title"`
	Instructions          string           `json:"instructions"`
	MaterialText          string           `json:"material_text"`
	RequiresMaterialFirst bool             `json:"requires_material_first"`
	DisplayMode           string           `json:"display_mode"`
	StartQuestionNo       int              `json:"start_question_no"`
	EndQuestionNo         int              `json:"end_question_no"`
	QuestionCount         int              `json:"question_count"`
	Type                  *QuestionTypeDTO `json:"type,omitempty"`
}

type QuestionOptionDTO struct {
	ID          uint   `json:"id"`
	Key         string `json:"key"`
	Text        string `json:"text"`
	SourceOrder int    `json:"source_order"`
	IsCorrect   bool   `json:"is_correct"`
}

type QuestionDTO struct {
	ID               uint                `json:"id"`
	PaperID          uint                `json:"paper_id"`
	SectionID        *uint               `json:"section_id"`
	GroupID          *uint               `json:"group_id"`
	QuestionNo       int                 `json:"question_no"`
	SubQuestionNo    int                 `json:"sub_question_no"`
	SourceOrder      int                 `json:"source_order"`
	QuestionTypeCode string              `json:"question_type_code"`
	QuestionStem     string              `json:"question_stem"`
	CorrectAnswer    string              `json:"correct_answer"`
	AcceptedAnswers  []string            `json:"accepted_answers"`
	Options          []QuestionOptionDTO `json:"options"`
	KnowledgePoints  []string            `json:"knowledge_points"`
	CoreWords        []string            `json:"core_words"`
	SolutionThought  string              `json:"solution_thought"`
	ErrorAnalysis    models.JSONB        `json:"error_analysis"`
	Section          *SectionDTO         `json:"section,omitempty"`
	Group            *QuestionGroupDTO   `json:"group,omitempty"`
	Type             *QuestionTypeDTO    `json:"type,omitempty"`
	Paper            PaperBrief          `json:"paper"`
}

type PaginatedQuestions struct {
	Items []QuestionDTO `json:"items"`
	Total int64         `json:"total"`
	Page  int           `json:"page"`
	Limit int           `json:"limit"`
}

type QuestionFilter struct {
	Word             string
	RegionCode       string
	SchoolStage      string
	PaperID          uint
	QuestionTypeCode string
	Page             int
	PageSize         int
}

type regionSummaryRow struct {
	RegionCode    string
	RegionName    string
	PaperCount    int64
	QuestionCount int64
}

type questionIDRow struct {
	ID          uint
	PaperID     uint
	SectionSort int
	GroupSort   int
	SourceOrder int
}

func ListPapers(schoolStage string) ([]PaperSummary, error) {
	var papers []models.ExamPaper
	query := db.DB.Order("created_at DESC")
	if strings.TrimSpace(schoolStage) != "" {
		query = query.Where("school_stage = ?", strings.TrimSpace(schoolStage))
	}
	if err := query.Find(&papers).Error; err != nil {
		return nil, err
	}

	result := make([]PaperSummary, 0, len(papers))
	for _, paper := range papers {
		result = append(result, PaperSummary{
			ID:                paper.ID,
			OriginalFileName:  paper.OriginalFileName,
			ParsedDisplayName: paper.ParsedDisplayName,
			SchoolStage:       paper.SchoolStage,
			RegionCode:        paper.RegionCode,
			RegionName:        paper.RegionName,
			ExamYear:          paper.ExamYear,
			Status:            paper.Status,
			QuestionCount:     paper.QuestionCount,
			ParsedAt:          paper.ParsedAt,
			CreatedAt:         paper.CreatedAt,
		})
	}
	return result, nil
}

func ListRegions() ([]RegionSummary, error) {
	var rows []regionSummaryRow
	err := db.DB.Table("exam_papers AS p").
		Select(`
			p.region_code AS region_code,
			MAX(p.region_name) AS region_name,
			COUNT(*) AS paper_count,
			COALESCE(SUM(p.question_count), 0) AS question_count
		`).
		Where("p.region_code <> ''").
		Group("p.region_code").
		Order("p.region_code ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]RegionSummary, 0, len(rows))
	for _, row := range rows {
		result = append(result, RegionSummary(row))
	}
	return result, nil
}

func ListQuestions(filter QuestionFilter) (*PaginatedQuestions, error) {
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	offset := (page - 1) * pageSize

	baseQuery := applyQuestionFilters(db.DB.Model(&models.ExamQuestion{}), filter)

	var total int64
	if err := baseQuery.Distinct("exam_questions.id").Count(&total).Error; err != nil {
		return nil, err
	}

	var idRows []questionIDRow
	if err := baseQuery.
		Select(`
			exam_questions.id,
			exam_questions.paper_id,
			COALESCE(exam_questions.section_id, 0) AS section_sort,
			COALESCE(exam_questions.group_id, 0) AS group_sort,
			exam_questions.source_order
		`).
		Distinct().
		Order("exam_questions.paper_id ASC").
		Order("section_sort ASC").
		Order("group_sort ASC").
		Order("exam_questions.source_order ASC").
		Offset(offset).
		Limit(pageSize).
		Scan(&idRows).Error; err != nil {
		return nil, err
	}
	questionIDs := make([]uint, 0, len(idRows))
	for _, row := range idRows {
		questionIDs = append(questionIDs, row.ID)
	}

	questions, err := loadQuestionsByIDs(questionIDs)
	if err != nil {
		return nil, err
	}

	return &PaginatedQuestions{
		Items: buildOrderedQuestionDTOs(questionIDs, questions),
		Total: total,
		Page:  page,
		Limit: pageSize,
	}, nil
}

func GetQuestionDetail(id uint) (*QuestionDTO, error) {
	var question models.ExamQuestion
	err := db.DB.
		Preload("Paper").
		Preload("Section").
		Preload("Group").
		Preload("Group.Type").
		Preload("Type").
		Preload("Options", orderBySourceOrder).
		Preload("Answers", orderByAnswerOrder).
		Preload("CoreWords", orderBySortOrder).
		Preload("KnowledgePoints", orderBySortOrder).
		First(&question, id).Error
	if err != nil {
		return nil, err
	}

	dto := buildQuestionDTO(question)
	return &dto, nil
}

func FindQuestions(filter QuestionFilter) ([]models.ExamQuestion, error) {
	var ids []uint
	var idRows []questionIDRow
	if err := applyQuestionFilters(db.DB.Model(&models.ExamQuestion{}), filter).
		Select(`
			exam_questions.id,
			exam_questions.paper_id,
			COALESCE(exam_questions.section_id, 0) AS section_sort,
			COALESCE(exam_questions.group_id, 0) AS group_sort,
			exam_questions.source_order
		`).
		Distinct().
		Order("exam_questions.paper_id ASC").
		Order("section_sort ASC").
		Order("group_sort ASC").
		Order("exam_questions.source_order ASC").
		Scan(&idRows).Error; err != nil {
		return nil, err
	}
	ids = make([]uint, 0, len(idRows))
	for _, row := range idRows {
		ids = append(ids, row.ID)
	}
	if len(ids) == 0 {
		return nil, nil
	}
	questions, err := loadQuestionsByIDs(ids)
	if err != nil {
		return nil, err
	}
	return orderQuestionsByIDs(ids, questions), nil
}

func applyQuestionFilters(query *gorm.DB, filter QuestionFilter) *gorm.DB {
	query = query.Joins("JOIN exam_papers ON exam_papers.id = exam_questions.paper_id")

	if filter.PaperID > 0 {
		query = query.Where("exam_questions.paper_id = ?", filter.PaperID)
	}
	if strings.TrimSpace(filter.RegionCode) != "" {
		query = query.Where("exam_papers.region_code = ?", strings.TrimSpace(filter.RegionCode))
	}
	if strings.TrimSpace(filter.SchoolStage) != "" {
		query = query.Where("exam_papers.school_stage = ?", strings.TrimSpace(filter.SchoolStage))
	}
	if strings.TrimSpace(filter.QuestionTypeCode) != "" {
		query = query.Where("exam_questions.question_type_code = ?", strings.TrimSpace(filter.QuestionTypeCode))
	}
	if strings.TrimSpace(filter.Word) != "" {
		query = query.Joins("JOIN question_core_words ON question_core_words.question_id = exam_questions.id").
			Where("question_core_words.normalized_word = ?", models.NormalizeLookupToken(filter.Word))
	}

	return query
}

func loadQuestionsByIDs(ids []uint) ([]models.ExamQuestion, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	var questions []models.ExamQuestion
	err := db.DB.
		Preload("Paper").
		Preload("Section").
		Preload("Group").
		Preload("Group.Type").
		Preload("Type").
		Preload("Options", orderBySourceOrder).
		Preload("Answers", orderByAnswerOrder).
		Preload("CoreWords", orderBySortOrder).
		Preload("KnowledgePoints", orderBySortOrder).
		Where("id IN ?", ids).
		Find(&questions).Error
	if err != nil {
		return nil, err
	}
	return questions, nil
}

func buildOrderedQuestionDTOs(ids []uint, questions []models.ExamQuestion) []QuestionDTO {
	orderedQuestions := orderQuestionsByIDs(ids, questions)
	result := make([]QuestionDTO, 0, len(orderedQuestions))
	for _, question := range orderedQuestions {
		result = append(result, buildQuestionDTO(question))
	}
	return result
}

func orderQuestionsByIDs(ids []uint, questions []models.ExamQuestion) []models.ExamQuestion {
	questionByID := make(map[uint]models.ExamQuestion, len(questions))
	for _, question := range questions {
		questionByID[question.ID] = question
	}

	result := make([]models.ExamQuestion, 0, len(ids))
	for _, id := range ids {
		question, ok := questionByID[id]
		if !ok {
			continue
		}
		result = append(result, question)
	}
	return result
}

func buildQuestionDTO(question models.ExamQuestion) QuestionDTO {
	options := make([]QuestionOptionDTO, 0, len(question.Options))
	for _, option := range question.Options {
		options = append(options, QuestionOptionDTO{
			ID:          option.ID,
			Key:         option.SourceKey,
			Text:        option.OptionText,
			SourceOrder: option.SourceOrder,
			IsCorrect:   option.IsCorrect,
		})
	}

	acceptedAnswers := make([]string, 0, len(question.Answers))
	for _, answer := range question.Answers {
		acceptedAnswers = append(acceptedAnswers, answer.AnswerText)
	}

	coreWords := make([]string, 0, len(question.CoreWords))
	for _, word := range question.CoreWords {
		coreWords = append(coreWords, word.Word)
	}

	knowledgePoints := make([]string, 0, len(question.KnowledgePoints))
	for _, point := range question.KnowledgePoints {
		knowledgePoints = append(knowledgePoints, point.KnowledgePoint)
	}

	var sectionDTO *SectionDTO
	if question.Section != nil {
		sectionDTO = &SectionDTO{
			ID:               question.Section.ID,
			SectionCode:      question.Section.SectionCode,
			SectionName:      question.Section.SectionName,
			QuestionTypeCode: question.Section.QuestionTypeCode,
			Instructions:     question.Section.Instructions,
			SourceOrder:      question.Section.SourceOrder,
			QuestionCount:    question.Section.QuestionCount,
		}
	}

	var typeDTO *QuestionTypeDTO
	if question.Type != nil {
		typeDTO = buildQuestionTypeDTO(*question.Type)
	}

	var groupDTO *QuestionGroupDTO
	if question.Group != nil {
		groupDTO = &QuestionGroupDTO{
			ID:                    question.Group.ID,
			GroupNo:               question.Group.GroupNo,
			SourceOrder:           question.Group.SourceOrder,
			QuestionTypeCode:      question.Group.QuestionTypeCode,
			Title:                 question.Group.Title,
			Instructions:          question.Group.Instructions,
			MaterialText:          question.Group.MaterialText,
			RequiresMaterialFirst: question.Group.RequiresMaterialFirst,
			DisplayMode:           question.Group.DisplayMode,
			StartQuestionNo:       question.Group.StartQuestionNo,
			EndQuestionNo:         question.Group.EndQuestionNo,
			QuestionCount:         question.Group.QuestionCount,
		}
		if question.Group.Type != nil {
			groupDTO.Type = buildQuestionTypeDTO(*question.Group.Type)
		}
	}

	return QuestionDTO{
		ID:               question.ID,
		PaperID:          question.PaperID,
		SectionID:        question.SectionID,
		GroupID:          question.GroupID,
		QuestionNo:       question.QuestionNo,
		SubQuestionNo:    question.SubQuestionNo,
		SourceOrder:      question.SourceOrder,
		QuestionTypeCode: question.QuestionTypeCode,
		QuestionStem:     question.QuestionStem,
		CorrectAnswer:    question.CorrectAnswer,
		AcceptedAnswers:  acceptedAnswers,
		Options:          options,
		KnowledgePoints:  knowledgePoints,
		CoreWords:        coreWords,
		SolutionThought:  question.SolutionThought,
		ErrorAnalysis:    question.ErrorAnalysis,
		Section:          sectionDTO,
		Group:            groupDTO,
		Type:             typeDTO,
		Paper: PaperBrief{
			ID:                question.Paper.ID,
			ParsedDisplayName: question.Paper.ParsedDisplayName,
			OriginalFileName:  question.Paper.OriginalFileName,
			SchoolStage:       question.Paper.SchoolStage,
			RegionCode:        question.Paper.RegionCode,
			RegionName:        question.Paper.RegionName,
			ExamYear:          question.Paper.ExamYear,
		},
	}
}

func ListQuestionTypes(schoolStage string) ([]QuestionTypeDTO, error) {
	var types []models.QuestionType
	query := db.DB.Order("sort_order ASC").Order("code ASC")
	if strings.TrimSpace(schoolStage) != "" {
		query = query.Where("school_stage IN ?", []string{"all", strings.TrimSpace(schoolStage)})
	}
	if err := query.Find(&types).Error; err != nil {
		return nil, err
	}

	result := make([]QuestionTypeDTO, 0, len(types))
	for _, questionType := range types {
		dto := buildQuestionTypeDTO(questionType)
		if dto != nil {
			result = append(result, *dto)
		}
	}
	return result, nil
}

func buildQuestionTypeDTO(questionType models.QuestionType) *QuestionTypeDTO {
	return &QuestionTypeDTO{
		Code:                  questionType.Code,
		DisplayName:           questionType.DisplayName,
		SchoolStage:           questionType.SchoolStage,
		Category:              questionType.Category,
		AnswerMode:            questionType.AnswerMode,
		RequiresMaterialFirst: questionType.RequiresMaterialFirst,
		HasChildQuestions:     questionType.HasChildQuestions,
		SupportsOptions:       questionType.SupportsOptions,
		SupportsBlank:         questionType.SupportsBlank,
		IsObjective:           questionType.IsObjective,
		SortOrder:             questionType.SortOrder,
	}
}

func orderBySourceOrder(query *gorm.DB) *gorm.DB {
	return query.Order("source_order ASC")
}

func orderByAnswerOrder(query *gorm.DB) *gorm.DB {
	return query.Order("answer_order ASC")
}

func orderBySortOrder(query *gorm.DB) *gorm.DB {
	return query.Order("sort_order ASC")
}
