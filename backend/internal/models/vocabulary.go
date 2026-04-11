package models

import (
	"time"

	"gorm.io/gorm"
)

const (
	VocabularyEntryTypeWord   = "word"
	VocabularyEntryTypePhrase = "phrase"

	VocabularyDifficultyFrameworkSchoolV2 = "school_vocab_v2"

	VocabularyDifficultyPrimaryCore      = "primary_core"
	VocabularyDifficultyJuniorFoundation = "junior_foundation"
	VocabularyDifficultyJuniorCore       = "junior_core"
	VocabularyDifficultySeniorExtension  = "senior_extension"
	VocabularyDifficultyBeyond           = "beyond_curriculum"

	VocabularyScopeInStage    = "in_scope"
	VocabularyScopeNearStage  = "adjacent_scope"
	VocabularyScopeOutOfStage = "out_of_scope"

	VocabularyRelationSynonym     = "synonym"
	VocabularyRelationAntonym     = "antonym"
	VocabularyRelationPhrase      = "phrase"
	VocabularyRelationCollocation = "collocation"
	VocabularyRelationDerivative  = "derivative"
	VocabularyRelationConfusable  = "confusable"

	VocabularyFormPlural            = "plural"
	VocabularyFormThirdPerson       = "third_person_singular"
	VocabularyFormPastTense         = "past_tense"
	VocabularyFormPastParticiple    = "past_participle"
	VocabularyFormPresentParticiple = "present_participle"
	VocabularyFormComparative       = "comparative"
	VocabularyFormSuperlative       = "superlative"
	VocabularyFormNoun              = "noun_form"
	VocabularyFormVerb              = "verb_form"
	VocabularyFormAdjective         = "adjective_form"
	VocabularyFormAdverb            = "adverb_form"

	VocabularyEnrichmentStatusPending = "pending"
	VocabularyEnrichmentStatusSuccess = "success"
	VocabularyEnrichmentStatusFailed  = "failed"
)

type VocabularyEntry struct {
	ID                    uint           `gorm:"primaryKey" json:"id"`
	Lemma                 string         `gorm:"size:255;not null" json:"lemma"`
	NormalizedLemma       string         `gorm:"size:255;not null;index" json:"normalized_lemma"`
	EntryType             string         `gorm:"size:20;not null;index" json:"entry_type"`
	SchoolStage           string         `gorm:"size:20;not null;default:'junior';index" json:"school_stage"`
	ParentEntryID         *uint          `gorm:"index" json:"parent_entry_id"`
	RelationType          string         `gorm:"size:32" json:"relation_type"`
	SourceFileName        string         `gorm:"size:255;index" json:"source_file_name"`
	SourceDictionary      string         `gorm:"size:255" json:"source_dictionary"`
	DifficultyFramework   string         `gorm:"size:64;index" json:"difficulty_framework"`
	DifficultyCode        string         `gorm:"size:32;index" json:"difficulty_code"`
	DifficultyLabel       string         `gorm:"size:64" json:"difficulty_label"`
	DifficultyLevel       int            `gorm:"default:0;index" json:"difficulty_level"`
	CurriculumScopeCode   string         `gorm:"size:32;index" json:"curriculum_scope_code"`
	CurriculumScopeLabel  string         `gorm:"size:64" json:"curriculum_scope_label"`
	PrimaryPOS            string         `gorm:"size:64;index" json:"primary_pos"`
	PhoneticUK            string         `gorm:"size:128" json:"phonetic_uk"`
	PhoneticUS            string         `gorm:"size:128" json:"phonetic_us"`
	DefinitionSummary     string         `gorm:"type:text" json:"definition_summary"`
	WordRoot              string         `gorm:"size:255" json:"word_root"`
	Prefix                string         `gorm:"size:255" json:"prefix"`
	Suffix                string         `gorm:"size:255" json:"suffix"`
	MorphologyNote        string         `gorm:"type:text" json:"morphology_note"`
	UsageNote             string         `gorm:"type:text" json:"usage_note"`
	MemoryTip             string         `gorm:"type:text" json:"memory_tip"`
	CommonError           string         `gorm:"type:text" json:"common_error"`
	Notes                 string         `gorm:"type:text" json:"notes"`
	RawContent            string         `gorm:"type:text" json:"raw_content"`
	EnrichmentStatus      string         `gorm:"size:20;not null;default:'pending';index" json:"enrichment_status"`
	EnrichmentError       string         `gorm:"type:text" json:"enrichment_error"`
	EnrichmentAttemptedAt *time.Time     `json:"enrichment_attempted_at"`
	LastAnalyzedAt        *time.Time     `json:"last_analyzed_at"`
	Metadata              JSONB          `gorm:"type:jsonb" json:"metadata"`
	CreatedAt             time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt             time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
	DeletedAt             gorm.DeletedAt `gorm:"index" json:"-"`

	ParentEntry *VocabularyEntry       `gorm:"foreignKey:ParentEntryID" json:"parent_entry,omitempty"`
	Senses      []VocabularySense      `gorm:"foreignKey:EntryID;constraint:OnDelete:CASCADE" json:"senses,omitempty"`
	Examples    []VocabularyExample    `gorm:"foreignKey:EntryID;constraint:OnDelete:CASCADE" json:"examples,omitempty"`
	Relations   []VocabularyRelation   `gorm:"foreignKey:EntryID;constraint:OnDelete:CASCADE" json:"relations,omitempty"`
	Forms       []VocabularyForm       `gorm:"foreignKey:EntryID;constraint:OnDelete:CASCADE" json:"forms,omitempty"`
	AudioAssets []VocabularyAudioAsset `gorm:"foreignKey:EntryID;constraint:OnDelete:CASCADE" json:"audio_assets,omitempty"`
}

type VocabularySense struct {
	ID             uint      `gorm:"primaryKey" json:"id"`
	EntryID        uint      `gorm:"not null;index" json:"entry_id"`
	PartOfSpeech   string    `gorm:"size:64;index" json:"part_of_speech"`
	MeaningZh      string    `gorm:"type:text;not null" json:"meaning_zh"`
	MeaningEn      string    `gorm:"type:text" json:"meaning_en"`
	UsageNote      string    `gorm:"type:text" json:"usage_note"`
	GrammarPattern string    `gorm:"type:text" json:"grammar_pattern"`
	SenseOrder     int       `gorm:"not null;default:0;index" json:"sense_order"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt      time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type VocabularyExample struct {
	ID                 uint      `gorm:"primaryKey" json:"id"`
	EntryID            uint      `gorm:"not null;index" json:"entry_id"`
	SenseID            *uint     `gorm:"index" json:"sense_id"`
	EnglishSentence    string    `gorm:"type:text;not null" json:"english_sentence"`
	ChineseTranslation string    `gorm:"type:text" json:"chinese_translation"`
	ExampleType        string    `gorm:"size:32;index" json:"example_type"`
	ExampleOrder       int       `gorm:"not null;default:0;index" json:"example_order"`
	CreatedAt          time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type VocabularyRelation struct {
	ID                uint      `gorm:"primaryKey" json:"id"`
	EntryID           uint      `gorm:"not null;index" json:"entry_id"`
	RelationType      string    `gorm:"size:32;not null;index" json:"relation_type"`
	RelatedText       string    `gorm:"size:255;not null" json:"related_text"`
	NormalizedRelated string    `gorm:"size:255;not null;index" json:"normalized_related"`
	Note              string    `gorm:"type:text" json:"note"`
	SortOrder         int       `gorm:"not null;default:0;index" json:"sort_order"`
	CreatedAt         time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

type VocabularyForm struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	EntryID     uint      `gorm:"not null;index" json:"entry_id"`
	FormType    string    `gorm:"size:32;not null;index" json:"form_type"`
	FormValue   string    `gorm:"size:255;not null" json:"form_value"`
	Description string    `gorm:"type:text" json:"description"`
	SortOrder   int       `gorm:"not null;default:0;index" json:"sort_order"`
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}

func VocabularyDifficultyLabel(code string) string {
	switch code {
	case VocabularyDifficultyPrimaryCore:
		return "小学核心"
	case VocabularyDifficultyJuniorFoundation:
		return "初中基础"
	case VocabularyDifficultyJuniorCore:
		return "初中核心"
	case VocabularyDifficultySeniorExtension:
		return "高中拓展"
	case VocabularyDifficultyBeyond:
		return "超纲"
	default:
		return ""
	}
}

func VocabularyScopeLabel(code string) string {
	switch code {
	case VocabularyScopeInStage:
		return "学段内"
	case VocabularyScopeNearStage:
		return "邻近学段"
	case VocabularyScopeOutOfStage:
		return "超出学段"
	default:
		return ""
	}
}
