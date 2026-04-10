package models

import (
	"database/sql/driver"
	"encoding/json"
	"strings"
	"time"
)

type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}

	switch typed := value.(type) {
	case []byte:
		return json.Unmarshal(typed, j)
	case string:
		return json.Unmarshal([]byte(typed), j)
	default:
		return nil
	}
}

type Option struct {
	Key  string `json:"key"`
	Text string `json:"text"`
}

func NormalizeLookupToken(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

type QuestionType struct {
	Code                  string    `gorm:"primaryKey;size:32" json:"code"`
	DisplayName           string    `gorm:"size:100;not null" json:"display_name"`
	Subject               string    `gorm:"size:32;not null;default:'english';index" json:"subject"`
	SchoolStage           string    `gorm:"size:20;not null;default:'all';index" json:"school_stage"`
	Category              string    `gorm:"size:32;not null;default:'objective'" json:"category"`
	AnswerMode            string    `gorm:"size:32;not null;default:'select_option'" json:"answer_mode"`
	RequiresMaterialFirst bool      `gorm:"not null;default:false" json:"requires_material_first"`
	HasChildQuestions     bool      `gorm:"not null;default:false" json:"has_child_questions"`
	SupportsOptions       bool      `gorm:"not null;default:false" json:"supports_options"`
	SupportsBlank         bool      `gorm:"not null;default:false" json:"supports_blank"`
	IsObjective           bool      `gorm:"not null;default:true" json:"is_objective"`
	SortOrder             int       `gorm:"not null;default:0;index" json:"sort_order"`
	CreatedAt             time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type ExamPaper struct {
	ID                uint       `gorm:"primaryKey" json:"id"`
	OriginalFileName  string     `gorm:"unique;not null" json:"original_file_name"`
	ParsedDisplayName string     `json:"parsed_display_name"`
	SchoolStage       string     `gorm:"size:20;index" json:"school_stage"`
	RegionCode        string     `gorm:"size:10;index:idx_exam_papers_region_year,priority:1" json:"region_code"`
	RegionName        string     `gorm:"size:100" json:"region_name"`
	ExamYear          int        `gorm:"index:idx_exam_papers_region_year,priority:2" json:"exam_year"`
	Status            string     `gorm:"size:20;default:'pending';index" json:"status"`
	QuestionCount     int        `gorm:"default:0" json:"question_count"`
	ParsedAt          *time.Time `json:"parsed_at"`
	CreatedAt         time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	Sections  []PaperSection  `gorm:"foreignKey:PaperID;constraint:OnDelete:CASCADE" json:"sections,omitempty"`
	Groups    []QuestionGroup `gorm:"foreignKey:PaperID;constraint:OnDelete:CASCADE" json:"groups,omitempty"`
	Questions []ExamQuestion  `gorm:"foreignKey:PaperID;constraint:OnDelete:CASCADE" json:"questions,omitempty"`
}

type PaperSection struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	PaperID          uint      `gorm:"not null;index" json:"paper_id"`
	SectionCode      string    `gorm:"size:32;index" json:"section_code"`
	SectionName      string    `gorm:"size:200;not null" json:"section_name"`
	QuestionTypeCode string    `gorm:"size:32;index" json:"question_type_code"`
	Instructions     string    `gorm:"type:text" json:"instructions"`
	SourceOrder      int       `gorm:"not null;default:0;index" json:"source_order"`
	QuestionCount    int       `gorm:"not null;default:0" json:"question_count"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Paper     ExamPaper       `gorm:"foreignKey:PaperID" json:"paper,omitempty"`
	Type      *QuestionType   `gorm:"foreignKey:QuestionTypeCode;references:Code" json:"type,omitempty"`
	Groups    []QuestionGroup `gorm:"foreignKey:SectionID" json:"groups,omitempty"`
	Questions []ExamQuestion  `gorm:"foreignKey:SectionID" json:"questions,omitempty"`
}

type QuestionGroup struct {
	ID                    uint      `gorm:"primaryKey" json:"id"`
	PaperID               uint      `gorm:"not null;index" json:"paper_id"`
	SectionID             *uint     `gorm:"index" json:"section_id"`
	GroupNo               int       `gorm:"not null;default:0;index" json:"group_no"`
	SourceOrder           int       `gorm:"not null;default:0;index" json:"source_order"`
	QuestionTypeCode      string    `gorm:"size:32;not null;index" json:"question_type_code"`
	Title                 string    `gorm:"size:200" json:"title"`
	Instructions          string    `gorm:"type:text" json:"instructions"`
	MaterialText          string    `gorm:"type:text" json:"material_text"`
	MaterialMetadata      JSONB     `gorm:"type:jsonb" json:"material_metadata"`
	RequiresMaterialFirst bool      `gorm:"not null;default:false;index" json:"requires_material_first"`
	DisplayMode           string    `gorm:"size:32;not null;default:'question_only'" json:"display_mode"`
	StartQuestionNo       int       `gorm:"not null;default:0" json:"start_question_no"`
	EndQuestionNo         int       `gorm:"not null;default:0" json:"end_question_no"`
	QuestionCount         int       `gorm:"not null;default:0" json:"question_count"`
	CreatedAt             time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Paper     ExamPaper      `gorm:"foreignKey:PaperID" json:"paper,omitempty"`
	Section   *PaperSection  `gorm:"foreignKey:SectionID" json:"section,omitempty"`
	Type      *QuestionType  `gorm:"foreignKey:QuestionTypeCode;references:Code" json:"type,omitempty"`
	Questions []ExamQuestion `gorm:"foreignKey:GroupID;constraint:OnDelete:SET NULL" json:"questions,omitempty"`
}

type ExamQuestion struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	PaperID          uint      `gorm:"index" json:"paper_id"`
	SectionID        *uint     `gorm:"index" json:"section_id"`
	GroupID          *uint     `gorm:"index" json:"group_id"`
	QuestionNo       int       `gorm:"default:0;index" json:"question_no"`
	SubQuestionNo    int       `gorm:"default:0;index" json:"sub_question_no"`
	SourceOrder      int       `gorm:"default:0;index" json:"source_order"`
	QuestionTypeCode string    `gorm:"size:32;not null;index" json:"question_type_code"`
	QuestionStem     string    `gorm:"type:text;not null" json:"question_stem"`
	CorrectAnswer    string    `gorm:"size:255;not null" json:"correct_answer"`
	SolutionThought  string    `gorm:"type:text" json:"solution_thought"`
	ErrorAnalysis    JSONB     `gorm:"type:jsonb" json:"error_analysis"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Paper            ExamPaper                `gorm:"foreignKey:PaperID" json:"paper,omitempty"`
	Section          *PaperSection            `gorm:"foreignKey:SectionID" json:"section,omitempty"`
	Group            *QuestionGroup           `gorm:"foreignKey:GroupID" json:"group,omitempty"`
	Type             *QuestionType            `gorm:"foreignKey:QuestionTypeCode;references:Code" json:"type,omitempty"`
	Options          []QuestionOption         `gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE" json:"options,omitempty"`
	Answers          []QuestionAnswer         `gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE" json:"answers,omitempty"`
	CoreWords        []QuestionCoreWord       `gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE" json:"core_words,omitempty"`
	KnowledgePoints  []QuestionKnowledgePoint `gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE" json:"knowledge_points,omitempty"`
	SessionQuestions []SessionQuestion        `gorm:"foreignKey:QuestionID" json:"-"`
}

type QuestionOption struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	QuestionID  uint      `gorm:"not null;index" json:"question_id"`
	SourceKey   string    `gorm:"size:16;not null;index" json:"source_key"`
	OptionText  string    `gorm:"column:option_text;type:text;not null" json:"option_text"`
	SourceOrder int       `gorm:"not null;index" json:"source_order"`
	IsCorrect   bool      `gorm:"not null;index" json:"is_correct"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type QuestionAnswer struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	QuestionID       uint      `gorm:"not null;index" json:"question_id"`
	AnswerText       string    `gorm:"type:text;not null" json:"answer_text"`
	NormalizedAnswer string    `gorm:"size:255;not null;index" json:"normalized_answer"`
	AnswerOrder      int       `gorm:"not null;index" json:"answer_order"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type QuestionCoreWord struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	QuestionID     uint      `gorm:"not null;index" json:"question_id"`
	Word           string    `gorm:"size:255;not null" json:"word"`
	NormalizedWord string    `gorm:"size:255;not null;index" json:"normalized_word"`
	SortOrder      int       `gorm:"not null;index" json:"sort_order"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type QuestionKnowledgePoint struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	QuestionID      uint      `gorm:"not null;index" json:"question_id"`
	KnowledgePoint  string    `gorm:"size:255;not null" json:"knowledge_point"`
	NormalizedPoint string    `gorm:"size:255;not null;index" json:"normalized_point"`
	SortOrder       int       `gorm:"not null;index" json:"sort_order"`
	CreatedAt       time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type PracticeSession struct {
	ID               uint      `gorm:"primaryKey" json:"id"`
	PaperID          *uint     `gorm:"index" json:"paper_id"`
	RegionCode       string    `gorm:"size:10;index" json:"region_code"`
	SchoolStage      string    `gorm:"size:20;index" json:"school_stage"`
	WordFilter       string    `gorm:"size:255" json:"word_filter"`
	ShuffleQuestions bool      `gorm:"not null;default:true" json:"shuffle_questions"`
	ShuffleOptions   bool      `gorm:"not null;default:true" json:"shuffle_options"`
	Status           string    `gorm:"size:20;not null;default:'created';index" json:"status"`
	TotalQuestions   int       `gorm:"not null;default:0" json:"total_questions"`
	TotalGroups      int       `gorm:"not null;default:0" json:"total_groups"`
	CreatedAt        time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt        time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Paper            *ExamPaper             `gorm:"foreignKey:PaperID;constraint:OnDelete:SET NULL" json:"paper,omitempty"`
	SessionGroups    []PracticeSessionGroup `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE" json:"session_groups,omitempty"`
	SessionQuestions []SessionQuestion      `gorm:"foreignKey:SessionID;constraint:OnDelete:CASCADE" json:"questions,omitempty"`
}

type PracticeSessionGroup struct {
	ID                    uint      `gorm:"primaryKey" json:"id"`
	SessionID             uint      `gorm:"not null;index" json:"session_id"`
	QuestionGroupID       *uint     `gorm:"index" json:"question_group_id"`
	QuestionTypeCode      string    `gorm:"size:32;not null;index" json:"question_type_code"`
	DisplayOrder          int       `gorm:"not null;index" json:"display_order"`
	Title                 string    `gorm:"size:200" json:"title"`
	Instructions          string    `gorm:"type:text" json:"instructions"`
	MaterialText          string    `gorm:"type:text" json:"material_text"`
	RequiresMaterialFirst bool      `gorm:"not null;default:false" json:"requires_material_first"`
	CreatedAt             time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	Session   PracticeSession   `gorm:"foreignKey:SessionID" json:"session,omitempty"`
	Group     *QuestionGroup    `gorm:"foreignKey:QuestionGroupID" json:"group,omitempty"`
	Type      *QuestionType     `gorm:"foreignKey:QuestionTypeCode;references:Code" json:"type,omitempty"`
	Questions []SessionQuestion `gorm:"foreignKey:SessionGroupID;constraint:OnDelete:CASCADE" json:"questions,omitempty"`
}

type SessionQuestion struct {
	ID                  uint       `gorm:"primaryKey" json:"id"`
	SessionID           uint       `gorm:"not null;index" json:"session_id"`
	SessionGroupID      *uint      `gorm:"index" json:"session_group_id"`
	QuestionID          uint       `gorm:"not null;index" json:"question_id"`
	DisplayOrder        int        `gorm:"not null;index" json:"display_order"`
	DisplayOrderInGroup int        `gorm:"not null;default:0;index" json:"display_order_in_group"`
	UserAnswer          string     `gorm:"type:text" json:"user_answer"`
	IsCorrect           *bool      `json:"is_correct"`
	AnsweredAt          *time.Time `json:"answered_at"`
	CreatedAt           time.Time  `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt           time.Time  `gorm:"autoUpdateTime" json:"updated_at"`

	Group          *PracticeSessionGroup   `gorm:"foreignKey:SessionGroupID" json:"group,omitempty"`
	Question       ExamQuestion            `gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE" json:"question,omitempty"`
	SessionOptions []SessionQuestionOption `gorm:"foreignKey:SessionQuestionID;constraint:OnDelete:CASCADE" json:"session_options,omitempty"`
}

type SessionQuestionOption struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	SessionQuestionID uint      `gorm:"not null;index" json:"session_question_id"`
	QuestionOptionID  uint      `gorm:"not null;index" json:"question_option_id"`
	DisplayOrder      int       `gorm:"not null;index" json:"display_order"`
	DisplayKey        string    `gorm:"size:16;not null;index" json:"display_key"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`

	QuestionOption QuestionOption `gorm:"foreignKey:QuestionOptionID;constraint:OnDelete:CASCADE" json:"question_option,omitempty"`
}
