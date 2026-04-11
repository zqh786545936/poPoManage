package db

import (
	"fmt"
	"log"
	"os"
	"strings"

	"exam-assistant-backend/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	host := os.Getenv("DB_HOST")
	port := os.Getenv("DB_PORT")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")
	dbname := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
		host, user, password, dbname, port)

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger:                                   logger.Default.LogMode(parseDBLogLevel(os.Getenv("DB_LOG_LEVEL"))),
		DisableForeignKeyConstraintWhenMigrating: true,
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	if err := migrateSchema(); err != nil {
		log.Fatalf("Failed to migrate database schema: %v", err)
	}

	log.Println("Database connection established successfully.")
}

func parseDBLogLevel(raw string) logger.LogLevel {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "silent":
		return logger.Silent
	case "error":
		return logger.Error
	case "warn", "warning":
		return logger.Warn
	case "info":
		return logger.Info
	default:
		return logger.Warn
	}
}

func migrateSchema() error {
	if err := DB.AutoMigrate(
		&models.QuestionType{},
		&models.ExamPaper{},
		&models.PaperSection{},
		&models.QuestionGroup{},
		&models.ExamQuestion{},
		&models.QuestionOption{},
		&models.QuestionAnswer{},
		&models.QuestionCoreWord{},
		&models.QuestionKnowledgePoint{},
		&models.VocabularyEntry{},
		&models.VocabularySense{},
		&models.VocabularyExample{},
		&models.VocabularyRelation{},
		&models.VocabularyForm{},
		&models.VocabularyEnrichmentAudit{},
		&models.VocabularyAudioAsset{},
		&models.PracticeSession{},
		&models.PracticeSessionGroup{},
		&models.SessionQuestion{},
		&models.SessionQuestionOption{},
	); err != nil {
		return err
	}

	if err := seedQuestionTypes(); err != nil {
		return err
	}

	statements := []string{
		`UPDATE exam_papers SET question_count = 0 WHERE question_count IS NULL`,
		`UPDATE exam_papers SET school_stage = 'junior' WHERE COALESCE(school_stage, '') = ''`,
		`UPDATE practice_sessions SET school_stage = 'junior' WHERE COALESCE(school_stage, '') = ''`,
		`UPDATE practice_sessions SET total_groups = 0 WHERE total_groups IS NULL`,
		`UPDATE paper_sections SET question_count = 0 WHERE question_count IS NULL`,
		`UPDATE question_groups SET question_count = 0 WHERE question_count IS NULL`,
		`UPDATE question_groups SET display_mode = 'material_then_questions'
			WHERE requires_material_first = TRUE AND COALESCE(display_mode, '') = ''`,
		`UPDATE question_groups SET display_mode = 'question_only'
			WHERE requires_material_first = FALSE AND COALESCE(display_mode, '') = ''`,
		`UPDATE exam_questions
			SET question_type_code = 'single_choice'
			WHERE COALESCE(question_type_code, '') = ''`,
		`WITH ranked AS (
			SELECT id, row_number() OVER (PARTITION BY paper_id ORDER BY created_at, id) AS rn
			FROM exam_questions
			WHERE COALESCE(question_no, 0) = 0 OR COALESCE(source_order, 0) = 0
		)
		UPDATE exam_questions AS q
		SET question_no = CASE WHEN COALESCE(q.question_no, 0) = 0 THEN ranked.rn ELSE q.question_no END,
			source_order = CASE WHEN COALESCE(q.source_order, 0) = 0 THEN ranked.rn ELSE q.source_order END
		FROM ranked
		WHERE q.id = ranked.id`,
		`UPDATE exam_questions AS q
		SET sub_question_no = ranked.rn
		FROM (
			SELECT id, row_number() OVER (
				PARTITION BY paper_id, COALESCE(group_id, 0)
				ORDER BY source_order, id
			) AS rn
			FROM exam_questions
			WHERE COALESCE(sub_question_no, 0) = 0
		) AS ranked
		WHERE q.id = ranked.id`,
		`UPDATE paper_sections AS s
		SET question_count = COALESCE(src.cnt, 0)
		FROM (
			SELECT section_id, COUNT(*)::int AS cnt
			FROM exam_questions
			WHERE section_id IS NOT NULL
			GROUP BY section_id
		) AS src
		WHERE s.id = src.section_id`,
		`UPDATE paper_sections
		SET question_count = 0
		WHERE id NOT IN (SELECT DISTINCT section_id FROM exam_questions WHERE section_id IS NOT NULL)`,
		`UPDATE question_groups AS g
		SET question_count = COALESCE(src.cnt, 0),
			start_question_no = COALESCE(src.min_no, 0),
			end_question_no = COALESCE(src.max_no, 0)
		FROM (
			SELECT group_id, COUNT(*)::int AS cnt, MIN(question_no)::int AS min_no, MAX(question_no)::int AS max_no
			FROM exam_questions
			WHERE group_id IS NOT NULL
			GROUP BY group_id
		) AS src
		WHERE g.id = src.group_id`,
		`UPDATE question_groups
		SET question_count = 0, start_question_no = 0, end_question_no = 0
		WHERE id NOT IN (SELECT DISTINCT group_id FROM exam_questions WHERE group_id IS NOT NULL)`,
		`UPDATE exam_papers AS p
		SET question_count = COALESCE(src.cnt, 0)
		FROM (
			SELECT paper_id, COUNT(*)::int AS cnt
			FROM exam_questions
			GROUP BY paper_id
		) AS src
		WHERE p.id = src.paper_id`,
		`UPDATE exam_papers
		SET question_count = 0
		WHERE id NOT IN (SELECT DISTINCT paper_id FROM exam_questions)`,
		`CREATE INDEX IF NOT EXISTS idx_exam_papers_region_year_lookup
			ON exam_papers (region_code, exam_year)`,
		`CREATE INDEX IF NOT EXISTS idx_exam_papers_stage_region_year
			ON exam_papers (school_stage, region_code, exam_year)`,
		`CREATE INDEX IF NOT EXISTS idx_question_types_stage_sort
			ON question_types (school_stage, sort_order)`,
		`CREATE INDEX IF NOT EXISTS idx_paper_sections_paper_source_order
			ON paper_sections (paper_id, source_order)`,
		`CREATE INDEX IF NOT EXISTS idx_paper_sections_paper_type
			ON paper_sections (paper_id, question_type_code)`,
		`CREATE INDEX IF NOT EXISTS idx_question_groups_paper_source_order
			ON question_groups (paper_id, source_order)`,
		`CREATE INDEX IF NOT EXISTS idx_question_groups_section_source_order
			ON question_groups (section_id, source_order)`,
		`CREATE INDEX IF NOT EXISTS idx_question_groups_paper_type
			ON question_groups (paper_id, question_type_code)`,
		`CREATE INDEX IF NOT EXISTS idx_question_groups_requires_material
			ON question_groups (requires_material_first, question_type_code)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_exam_questions_paper_question_no
			ON exam_questions (paper_id, question_no)
			WHERE question_no > 0`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_exam_questions_paper_source_order
			ON exam_questions (paper_id, source_order)
			WHERE source_order > 0`,
		`CREATE INDEX IF NOT EXISTS idx_exam_questions_section_source_order
			ON exam_questions (section_id, source_order)`,
		`CREATE INDEX IF NOT EXISTS idx_exam_questions_group_source_order
			ON exam_questions (group_id, source_order)`,
		`CREATE INDEX IF NOT EXISTS idx_exam_questions_type_group
			ON exam_questions (question_type_code, group_id)`,
		`CREATE INDEX IF NOT EXISTS idx_question_options_question_source_order
			ON question_options (question_id, source_order)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_question_options_question_source_key
			ON question_options (question_id, source_key)`,
		`CREATE INDEX IF NOT EXISTS idx_question_answers_question_order
			ON question_answers (question_id, answer_order)`,
		`CREATE INDEX IF NOT EXISTS idx_question_answers_normalized
			ON question_answers (normalized_answer)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_question_core_words_question_normalized
			ON question_core_words (question_id, normalized_word)`,
		`CREATE INDEX IF NOT EXISTS idx_question_core_words_normalized
			ON question_core_words (normalized_word)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_question_knowledge_points_question_normalized
			ON question_knowledge_points (question_id, normalized_point)`,
		`CREATE INDEX IF NOT EXISTS idx_question_knowledge_points_normalized
			ON question_knowledge_points (normalized_point)`,
		`DROP INDEX IF EXISTS idx_vocabulary_entries_normalized_type`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_vocabulary_entries_normalized_type
			ON vocabulary_entries (normalized_lemma, entry_type)
			WHERE deleted_at IS NULL`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_entries_stage_difficulty
			ON vocabulary_entries (school_stage, difficulty_level)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_entries_scope_stage
			ON vocabulary_entries (curriculum_scope_code, school_stage)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_entries_framework_difficulty
			ON vocabulary_entries (difficulty_framework, difficulty_code)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_entries_enrichment_status
			ON vocabulary_entries (enrichment_status, last_analyzed_at)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_enrichment_audits_entry_created
			ON vocabulary_enrichment_audits (entry_id, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_enrichment_audits_status_created
			ON vocabulary_enrichment_audits (status, created_at DESC)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_entries_parent_relation
			ON vocabulary_entries (parent_entry_id, relation_type)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_senses_entry_order
			ON vocabulary_senses (entry_id, sense_order)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_examples_entry_order
			ON vocabulary_examples (entry_id, example_order)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_relations_entry_type_order
			ON vocabulary_relations (entry_id, relation_type, sort_order)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_relations_normalized_type
			ON vocabulary_relations (normalized_related, relation_type)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_forms_entry_type_order
			ON vocabulary_forms (entry_id, form_type, sort_order)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_vocabulary_audio_assets_unique_target
			ON vocabulary_audio_assets (entry_id, COALESCE(example_id, 0), audio_type, accent)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_audio_assets_entry_type
			ON vocabulary_audio_assets (entry_id, audio_type, accent)`,
		`CREATE INDEX IF NOT EXISTS idx_vocabulary_audio_assets_example
			ON vocabulary_audio_assets (example_id)`,
		`CREATE INDEX IF NOT EXISTS idx_practice_sessions_stage_region
			ON practice_sessions (school_stage, region_code)`,
		`CREATE INDEX IF NOT EXISTS idx_practice_session_groups_session_display_order
			ON practice_session_groups (session_id, display_order)`,
		`CREATE INDEX IF NOT EXISTS idx_practice_session_groups_question_group
			ON practice_session_groups (question_group_id)`,
		`CREATE INDEX IF NOT EXISTS idx_session_questions_session_display_order
			ON session_questions (session_id, display_order)`,
		`CREATE INDEX IF NOT EXISTS idx_session_questions_group_display_order
			ON session_questions (session_group_id, display_order_in_group)`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_session_question_options_session_display_order
			ON session_question_options (session_question_id, display_order)`,
	}

	for _, statement := range statements {
		if err := DB.Exec(statement).Error; err != nil {
			return err
		}
	}

	return nil
}

func seedQuestionTypes() error {
	for _, item := range models.DefaultQuestionTypeSeeds() {
		record := models.QuestionType{
			Code:                  item.Code,
			DisplayName:           item.DisplayName,
			Subject:               "english",
			SchoolStage:           item.SchoolStage,
			Category:              item.Category,
			AnswerMode:            item.AnswerMode,
			RequiresMaterialFirst: item.RequiresMaterialFirst,
			HasChildQuestions:     item.HasChildQuestions,
			SupportsOptions:       item.SupportsOptions,
			SupportsBlank:         item.SupportsBlank,
			IsObjective:           item.IsObjective,
			SortOrder:             item.SortOrder,
		}
		if err := DB.Where("code = ?", item.Code).Assign(record).FirstOrCreate(&record).Error; err != nil {
			return err
		}
	}
	return nil
}
