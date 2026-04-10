package models

import "strings"

const (
	QuestionTypeSingleChoice      = "single_choice"
	QuestionTypeGrammarFill       = "grammar_fill"
	QuestionTypeCloze             = "cloze"
	QuestionTypeReadingComprehend = "reading_comprehension"
	QuestionTypeTaskReading       = "task_based_reading"
	QuestionTypePassageFill       = "short_passage_fill"
	QuestionTypeSentenceComplete  = "sentence_completion"
	QuestionTypeMatching          = "matching"
	QuestionTypeDialogueComplete  = "dialogue_completion"
	QuestionTypeListeningChoice   = "listening_choice"
	QuestionTypeListeningFill     = "listening_fill"
	QuestionTypeTranslation       = "translation"
	QuestionTypeWriting           = "writing"
)

type QuestionTypeSeed struct {
	Code                  string
	DisplayName           string
	SchoolStage           string
	Category              string
	AnswerMode            string
	RequiresMaterialFirst bool
	HasChildQuestions     bool
	SupportsOptions       bool
	SupportsBlank         bool
	IsObjective           bool
	SortOrder             int
}

func DefaultQuestionTypeSeeds() []QuestionTypeSeed {
	return []QuestionTypeSeed{
		{Code: QuestionTypeListeningChoice, DisplayName: "听力选择", SchoolStage: "all", Category: "listening", AnswerMode: "select_option", SupportsOptions: true, IsObjective: true, SortOrder: 10},
		{Code: QuestionTypeListeningFill, DisplayName: "听力填空", SchoolStage: "all", Category: "listening", AnswerMode: "fill_text", SupportsBlank: true, IsObjective: true, SortOrder: 20},
		{Code: QuestionTypeSingleChoice, DisplayName: "单项选择", SchoolStage: "all", Category: "objective", AnswerMode: "select_option", SupportsOptions: true, IsObjective: true, SortOrder: 30},
		{Code: QuestionTypeGrammarFill, DisplayName: "语法填空", SchoolStage: "all", Category: "objective", AnswerMode: "fill_text", SupportsBlank: true, IsObjective: true, SortOrder: 40},
		{Code: QuestionTypeSentenceComplete, DisplayName: "完成句子", SchoolStage: "all", Category: "objective", AnswerMode: "fill_text", SupportsBlank: true, IsObjective: true, SortOrder: 50},
		{Code: QuestionTypeDialogueComplete, DisplayName: "补全对话", SchoolStage: "all", Category: "objective", AnswerMode: "fill_text", SupportsBlank: true, IsObjective: true, SortOrder: 60},
		{Code: QuestionTypeMatching, DisplayName: "匹配题", SchoolStage: "all", Category: "objective", AnswerMode: "select_option", SupportsOptions: true, IsObjective: true, SortOrder: 70},
		{Code: QuestionTypePassageFill, DisplayName: "短文填空", SchoolStage: "all", Category: "material", AnswerMode: "fill_text", RequiresMaterialFirst: true, SupportsBlank: true, IsObjective: true, SortOrder: 80},
		{Code: QuestionTypeCloze, DisplayName: "完形填空", SchoolStage: "all", Category: "material", AnswerMode: "select_option", RequiresMaterialFirst: true, HasChildQuestions: true, SupportsOptions: true, IsObjective: true, SortOrder: 90},
		{Code: QuestionTypeReadingComprehend, DisplayName: "阅读理解", SchoolStage: "all", Category: "material", AnswerMode: "select_option", RequiresMaterialFirst: true, HasChildQuestions: true, SupportsOptions: true, IsObjective: true, SortOrder: 100},
		{Code: QuestionTypeTaskReading, DisplayName: "任务型阅读", SchoolStage: "junior", Category: "material", AnswerMode: "mixed", RequiresMaterialFirst: true, HasChildQuestions: true, SupportsBlank: true, IsObjective: false, SortOrder: 110},
		{Code: QuestionTypeTranslation, DisplayName: "翻译", SchoolStage: "junior", Category: "subjective", AnswerMode: "write_text", SupportsBlank: true, IsObjective: false, SortOrder: 120},
		{Code: QuestionTypeWriting, DisplayName: "书面表达", SchoolStage: "all", Category: "subjective", AnswerMode: "write_text", IsObjective: false, SortOrder: 130},
	}
}

func LookupQuestionTypeSeed(code string) (QuestionTypeSeed, bool) {
	normalized := NormalizeQuestionTypeCode(code)
	for _, item := range DefaultQuestionTypeSeeds() {
		if item.Code == normalized {
			return item, true
		}
	}
	return QuestionTypeSeed{}, false
}

func QuestionTypeUsesOptionAnswer(code string) bool {
	item, ok := LookupQuestionTypeSeed(code)
	return ok && item.SupportsOptions && (item.AnswerMode == "select_option" || item.AnswerMode == "mixed")
}

func NormalizeQuestionTypeCode(raw string) string {
	value := strings.TrimSpace(strings.ToLower(raw))
	switch value {
	case "", "choice", "single":
		return QuestionTypeSingleChoice
	case "single_choice", "单项选择", "单选", "单项填空":
		return QuestionTypeSingleChoice
	case "grammar_fill", "语法填空":
		return QuestionTypeGrammarFill
	case "cloze", "完形填空":
		return QuestionTypeCloze
	case "reading_comprehension", "阅读理解":
		return QuestionTypeReadingComprehend
	case "task_based_reading", "任务型阅读":
		return QuestionTypeTaskReading
	case "short_passage_fill", "passage_fill", "短文填空":
		return QuestionTypePassageFill
	case "sentence_completion", "完成句子":
		return QuestionTypeSentenceComplete
	case "matching", "匹配题", "配对":
		return QuestionTypeMatching
	case "dialogue_completion", "补全对话":
		return QuestionTypeDialogueComplete
	case "listening_choice", "听力选择":
		return QuestionTypeListeningChoice
	case "listening_fill", "听力填空":
		return QuestionTypeListeningFill
	case "translation", "翻译":
		return QuestionTypeTranslation
	case "writing", "书面表达", "写作":
		return QuestionTypeWriting
	default:
		return value
	}
}
