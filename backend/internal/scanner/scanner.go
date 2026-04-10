package scanner

import (
	"archive/zip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"exam-assistant-backend/internal/ai"
	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/models"

	"github.com/ledongthuc/pdf"
	"github.com/nwaples/rardecode"
	"gorm.io/gorm"
)

var scanInProgress atomic.Bool
var scanControl struct {
	sync.Mutex
	cancel context.CancelFunc
}
var currentScanOptions atomic.Value

const maxArchiveDepth = 2
const maxLLMTextBytes = 200_000

const (
	paperStatusPending    = "pending"
	paperStatusProcessing = "processing"
	paperStatusCompleted  = "completed"
	paperStatusFailed     = "failed"
)

type ParsedQuestion struct {
	Type            string                 `json:"type"`
	Stem            string                 `json:"stem"`
	Options         []models.Option        `json:"options"`
	Answer          string                 `json:"answer"`
	KnowledgePoints []string               `json:"knowledge_points"`
	CoreWords       []string               `json:"core_words"`
	Solution        string                 `json:"solution"`
	ErrorAnalysis   map[string]interface{} `json:"error_analysis"`
}

const promptTemplate = `你是一位资深的中考英语命题专家和特级教师，你的任务是解析试卷中的题目，并为初中生提供清晰、易懂、能举一反三的解题指导。 
 
 请从以下文本中仅提取**单项选择**和**语法填空**两类题目，忽略其他题型。对每道题，请严格按照以下要求输出一个 JSON 对象： 
 
 1. **type**: "single_choice" 或 "grammar_fill" 
 2. **stem**: 题干原文，保持完整句子，清理多余空格和换行。 
 3. **options**: 选择题才有的字段，格式为 [{"key":"A","text":"选项A内容"}, ...]，填空题此字段为 null。 
 4. **answer**: 正确答案。选择题填字母（如 "A"），填空题填标准答案单词/短语（如有多个等价答案，用逗号分隔，如 "have,has"）。 
 5. **knowledge_points**: 数组，用中文短语描述本题考察的核心知识点，例如 ["一般现在时主谓一致", "宾语从句语序"]。要求精确、不泛泛而谈。 
 6. **core_words**: 数组，列出本题重点考察的英文单词或短语的原形，例如 ["decide", "advice", "look forward to"]。填空题的考点词必须包含正确答案的单词。 
 7. **solution**: 用中文写出本题的**完整解题思路**。必须包含以下三个层次： 
    - **考点定位**：一句话点明本题考什么。 
    - **关键线索**：指出题干中的关键词、固定搭配或上下文提示。 
    - **排除/推导过程**：对于选择题，说明如何逐一排除错误选项；对于填空题，说明如何推导出正确答案。 
    *整体语气亲切，像老师在给学生讲题。* 
 8. **error_analysis**: 仅用于选择题。一个 JSON 对象，键为选项字母（"A","B","C","D"），值为该选项的**错误原因**（中文）。必须让学生明白“为什么错”。正确选项的值写"正确"。 
 
 **输出格式要求**： 
 - 输出一个**纯 JSON 数组**，每个元素是一道题的解析对象。 
 - 禁止包含任何 Markdown 标记（如 json 代码块），禁止在 JSON 前后附加任何解释性文字。 
 - 如果文本中没有符合条件的题目，返回空数组 []。 
 
 试卷文本内容如下： 
 %s`

// StartScan triggers the scanning process asynchronously
func StartScan(options ScanOptions) error {
	normalizedOptions, err := options.Normalize()
	if err != nil {
		return err
	}
	scanRoot, relativeDir, err := resolveScanRoot(normalizedOptions.SubDir)
	if err != nil {
		return err
	}
	normalizedOptions.SubDir = relativeDir

	if !scanInProgress.CompareAndSwap(false, true) {
		return errors.New("scan is already in progress")
	}

	ctx, cancel := context.WithCancel(context.Background())
	scanControl.Lock()
	scanControl.cancel = cancel
	scanControl.Unlock()
	currentScanOptions.Store(normalizedOptions)

	go ScanAndParse(ctx, scanRoot, normalizedOptions)
	return nil
}

// GetScanStatus returns the current scanning status
func GetScanStatus() map[string]string {
	options := ScanOptions{}
	if stored := currentScanOptions.Load(); stored != nil {
		if value, ok := stored.(ScanOptions); ok {
			options = value
		}
	}

	if scanInProgress.Load() {
		return map[string]string{
			"status":       "processing",
			"sub_dir":      options.SubDir,
			"school_stage": options.SchoolStage,
		}
	}
	return map[string]string{
		"status":       "idle",
		"sub_dir":      options.SubDir,
		"school_stage": options.SchoolStage,
	}
}

func ScanAndParse(ctx context.Context, dir string, options ScanOptions) {
	defer func() {
		scanControl.Lock()
		if scanControl.cancel != nil {
			scanControl.cancel()
			scanControl.cancel = nil
		}
		scanControl.Unlock()
		scanInProgress.Store(false)
	}()

	log.Printf("[scan] start scanning dir=%s", dir)
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		log.Printf("[scan] directory not found, creating dir=%s", dir)
		os.MkdirAll(dir, os.ModePerm)
		return
	}

	resetResult := db.DB.Model(&models.ExamPaper{}).
		Where("status = ?", paperStatusProcessing).
		Update("status", paperStatusPending)
	if resetResult.Error != nil {
		log.Printf("[scan] reset stale processing status failed err=%v", resetResult.Error)
	} else if resetResult.RowsAffected > 0 {
		log.Printf("[scan] reset stale processing papers count=%d", resetResult.RowsAffected)
	}

	var totalFiles int
	var candidateFiles int
	var unsupportedFiles int
	var skippedFiles int
	var successFiles int
	var failedFiles int

	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		if err != nil {
			log.Printf("[scan] walk error path=%s err=%v", path, err)
			return nil // Continue walking
		}

		if d.IsDir() {
			if path != dir {
				log.Printf("[scan] enter directory path=%s", path)
			}
			return nil
		}

		totalFiles++
		ext := strings.ToLower(filepath.Ext(path))
		if !isSupportedFileExt(ext) {
			unsupportedFiles++
			log.Printf("[scan] skip unsupported file path=%s ext=%s", path, ext)
			return nil
		}
		candidateFiles++

		// Calculate relative path to use as a unique identifier to handle subdirectories
		relPath, err := filepath.Rel(dir, path)
		if err != nil {
			log.Printf("[scan] rel path error path=%s err=%v", path, err)
			return nil
		}

		// Ensure paper exists in DB
		var paper models.ExamPaper
		baseName := strings.TrimSuffix(filepath.Base(path), ext)
		regionName, regionCode, examYear, displayName := parseFileName(baseName)
		result := db.DB.Where("original_file_name = ?", relPath).First(&paper)
		if result.Error != nil && !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			log.Printf("[scan] query paper error file=%s err=%v", relPath, result.Error)
			return nil
		}

		if result.RowsAffected == 0 {
			paper = models.ExamPaper{
				OriginalFileName:  relPath,
				ParsedDisplayName: displayName,
				SchoolStage:       options.SchoolStage,
				RegionCode:        regionCode,
				RegionName:        regionName,
				ExamYear:          examYear,
				Status:            paperStatusPending,
			}
			if err := db.DB.Create(&paper).Error; err != nil {
				log.Printf("[scan] create paper error file=%s err=%v", relPath, err)
				return nil
			}
			log.Printf("[scan] created paper record file=%s paper_id=%d region=%s year=%d", relPath, paper.ID, regionName, examYear)
		} else {
			updates := map[string]interface{}{}
			if displayName != "" && paper.ParsedDisplayName != displayName {
				updates["parsed_display_name"] = displayName
			}
			if regionName != "" && paper.RegionName != regionName {
				updates["region_name"] = regionName
			}
			if regionCode != "" && regionCode != defaultRegionCode && paper.RegionCode != regionCode {
				updates["region_code"] = regionCode
			}
			if examYear > 0 && paper.ExamYear != examYear {
				updates["exam_year"] = examYear
			}
			if options.SchoolStage != "" && paper.SchoolStage != options.SchoolStage {
				updates["school_stage"] = options.SchoolStage
			}
			if len(updates) > 0 {
				if err := db.DB.Model(&paper).Updates(updates).Error; err != nil {
					log.Printf("[scan] refresh paper metadata failed file=%s paper_id=%d err=%v", relPath, paper.ID, err)
				} else {
					if value, ok := updates["parsed_display_name"]; ok {
						paper.ParsedDisplayName = value.(string)
					}
					if value, ok := updates["region_name"]; ok {
						paper.RegionName = value.(string)
					}
					if value, ok := updates["region_code"]; ok {
						paper.RegionCode = value.(string)
					}
					if value, ok := updates["exam_year"]; ok {
						paper.ExamYear = value.(int)
					}
					if value, ok := updates["school_stage"]; ok {
						paper.SchoolStage = value.(string)
					}
				}
			}
		}

		if paper.Status == paperStatusCompleted || paper.Status == paperStatusProcessing {
			skippedFiles++
			log.Printf("[scan] skip file=%s status=%s", relPath, paper.Status)
			return nil // Skip already completed or currently processing files
		}

		log.Printf("[scan] begin parsing file=%s paper_id=%d", relPath, paper.ID)
		// Mark as processing
		if err := db.DB.Model(&paper).Update("status", paperStatusProcessing).Error; err != nil {
			log.Printf("[scan] mark processing failed file=%s paper_id=%d err=%v", relPath, paper.ID, err)
			return nil
		}

		// Read and Parse
		err = processFile(ctx, path, &paper)
		if err != nil {
			failedFiles++
			log.Printf("[scan] parse failed file=%s paper_id=%d err=%v", relPath, paper.ID, err)
			if updateErr := db.DB.Model(&paper).Update("status", paperStatusFailed).Error; updateErr != nil {
				log.Printf("[scan] mark failed status error file=%s paper_id=%d err=%v", relPath, paper.ID, updateErr)
			}
		} else {
			successFiles++
			now := time.Now()
			if updateErr := db.DB.Model(&paper).Updates(map[string]interface{}{
				"status":    paperStatusCompleted,
				"parsed_at": &now,
			}).Error; updateErr != nil {
				log.Printf("[scan] update completion failed file=%s paper_id=%d err=%v", relPath, paper.ID, updateErr)
			}
			log.Printf("[scan] parse completed file=%s paper_id=%d", relPath, paper.ID)
		}

		return nil
	})

	if err != nil {
		log.Printf("[scan] walk failed dir=%s err=%v", dir, err)
	}
	log.Printf(
		"[scan] finished dir=%s total=%d candidate=%d unsupported=%d skipped=%d success=%d failed=%d",
		dir, totalFiles, candidateFiles, unsupportedFiles, skippedFiles, successFiles, failedFiles,
	)
}

const filenamePromptTemplate = `你是一个信息提取工具。请从给定的文件名中提取地区和年份信息。文件名通常包含省份、地市名称和一个四位数字年份。请以 JSON 格式输出，只包含以下两个字段：

region: 识别出的地区名称（中文，尽量保留完整行政区划名称）

year: 四位数字年份，如未找到则返回 0

文件名：%s

输出格式示例：{"region":"黑龙江省龙东地区","year":2016}
仅输出 JSON，不要包含任何其他文字。`

type FilenameParseResult struct {
	Region string `json:"region"`
	Year   int    `json:"year"`
}

func parseFileName(baseName string) (regionName string, regionCode string, examYear int, displayName string) {
	regionName, regionCode, examYear = parseFileNameLocally(baseName)

	if regionName == "" || examYear == 0 {
		log.Printf("[filename] local parse partial, fallback to llm baseName=%s", baseName)
		fallbackRegionName, fallbackRegionCode, fallbackExamYear := parseFileNameViaLLM(baseName)
		if regionName == "" {
			regionName = fallbackRegionName
		}
		if regionCode == "" || regionCode == defaultRegionCode {
			regionCode = fallbackRegionCode
		}
		if examYear == 0 {
			examYear = fallbackExamYear
		}
	}

	if regionCode == "" || regionCode == defaultRegionCode {
		if regionName != "" {
			regionCode = lookupRegionCode(regionName)
			log.Printf("[filename] lookup region_code region=%s code=%s", regionName, regionCode)
		}
	}

	if examYear > 0 && regionName != "" {
		displayName = fmt.Sprintf("%d年%s中考真题", examYear, regionName)
	} else if examYear > 0 {
		displayName = fmt.Sprintf("%d年中考真题", examYear)
	} else if regionName != "" {
		displayName = fmt.Sprintf("%s中考真题", regionName)
	} else {
		displayName = baseName
	}

	return regionName, regionCode, examYear, displayName
}

func parseFileNameLocally(baseName string) (regionName string, regionCode string, examYear int) {
	return parseStructuredFileName(baseName)
}

func parseFileNameViaLLM(baseName string) (regionName string, regionCode string, examYear int) {
	client, err := ai.NewLLMClientFromEnv()
	if err != nil {
		log.Printf("[filename] llm client unavailable err=%v", err)
		return "", "", 0
	}
	prompt := fmt.Sprintf(filenamePromptTemplate, baseName)
	content, err := client.Complete(context.Background(), prompt, ai.CompletionOptions{Temperature: 0.1})
	if err != nil {
		log.Printf("[filename] llm request failed provider=%s model=%s err=%v", client.Provider(), client.Model(), err)
		return "", "", 0
	}
	jsonStr := content
	startIdx := strings.Index(jsonStr, "{")
	endIdx := strings.LastIndex(jsonStr, "}")
	if startIdx != -1 && endIdx != -1 && endIdx > startIdx {
		jsonStr = jsonStr[startIdx : endIdx+1]
	}

	var result FilenameParseResult
	if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
		log.Printf("[filename] parse json failed err=%v raw=%s", err, previewText(content, 200))
		return "", "", 0
	}

	regionName = result.Region
	examYear = result.Year
	if examYear < 1990 || examYear > 2030 {
		examYear = 0
	}

	log.Printf("[filename] llm parsed provider=%s model=%s baseName=%s region=%s year=%d", client.Provider(), client.Model(), baseName, regionName, examYear)
	return regionName, lookupRegionCode(regionName), examYear
}

func processFile(ctx context.Context, filePath string, paper *models.ExamPaper) error {
	log.Printf("[parse] extract text path=%s paper_id=%d", filePath, paper.ID)
	extraction, err := extractTextFromFile(ctx, filePath)
	if err != nil {
		log.Printf("[parse] extract text error path=%s paper_id=%d err=%v", filePath, paper.ID, err)
		return err
	}
	content := strings.TrimSpace(extraction.Text)
	if content == "" {
		return errors.New("extracted text is empty")
	}
	log.Printf("[parse] extracted text length=%d paper_id=%d", len(content), paper.ID)
	content = prepareTextForLLM(content)

	log.Printf("[parse] call llm paper_id=%d bytes=%d", paper.ID, len(content))
	parsedPaper, err := callLLMAPI(ctx, content)
	if err != nil {
		log.Printf("[parse] llm parse error paper_id=%d err=%v", paper.ID, err)
		return err
	}
	totalQuestions := countParsedQuestions(parsedPaper)
	log.Printf("[parse] llm returned paper_id=%d question_count=%d", paper.ID, totalQuestions)
	if totalQuestions == 0 {
		return errors.New("no questions parsed from document")
	}

	inserted, err := saveParsedPaper(paper.ID, parsedPaper)
	if err != nil {
		return err
	}
	log.Printf("[parse] save result paper_id=%d inserted=%d failed=0", paper.ID, inserted)

	return nil
}

func saveParsedPaper(paperID uint, parsedPaper ParsedPaper) (int, error) {
	inserted := 0
	normalizedPaper := normalizeParsedPaper(parsedPaper)
	err := db.DB.Transaction(func(tx *gorm.DB) error {
		var existingSectionIDs []uint
		if err := tx.Model(&models.PaperSection{}).
			Where("paper_id = ?", paperID).
			Pluck("id", &existingSectionIDs).Error; err != nil {
			return err
		}
		var existingGroupIDs []uint
		if err := tx.Model(&models.QuestionGroup{}).
			Where("paper_id = ?", paperID).
			Pluck("id", &existingGroupIDs).Error; err != nil {
			return err
		}
		var existingQuestionIDs []uint
		if err := tx.Model(&models.ExamQuestion{}).
			Where("paper_id = ?", paperID).
			Pluck("id", &existingQuestionIDs).Error; err != nil {
			return err
		}
		if len(existingQuestionIDs) > 0 {
			var sessionQuestionIDs []uint
			if err := tx.Model(&models.SessionQuestion{}).
				Where("question_id IN ?", existingQuestionIDs).
				Pluck("id", &sessionQuestionIDs).Error; err != nil {
				return err
			}
			if len(sessionQuestionIDs) > 0 {
				var sessionGroupIDs []uint
				if err := tx.Model(&models.SessionQuestion{}).
					Where("id IN ?", sessionQuestionIDs).
					Where("session_group_id IS NOT NULL").
					Distinct().
					Pluck("session_group_id", &sessionGroupIDs).Error; err != nil {
					return err
				}
				if err := tx.Where("session_question_id IN ?", sessionQuestionIDs).Delete(&models.SessionQuestionOption{}).Error; err != nil {
					return err
				}
				if err := tx.Where("id IN ?", sessionQuestionIDs).Delete(&models.SessionQuestion{}).Error; err != nil {
					return err
				}
				if len(sessionGroupIDs) > 0 {
					if err := tx.Where("id IN ?", sessionGroupIDs).Delete(&models.PracticeSessionGroup{}).Error; err != nil {
						return err
					}
				}
			}
			if len(existingGroupIDs) > 0 {
				if err := tx.Where("question_group_id IN ?", existingGroupIDs).Delete(&models.PracticeSessionGroup{}).Error; err != nil {
					return err
				}
			}
			if err := tx.Where("question_id IN ?", existingQuestionIDs).Delete(&models.QuestionOption{}).Error; err != nil {
				return err
			}
			if err := tx.Where("question_id IN ?", existingQuestionIDs).Delete(&models.QuestionAnswer{}).Error; err != nil {
				return err
			}
			if err := tx.Where("question_id IN ?", existingQuestionIDs).Delete(&models.QuestionCoreWord{}).Error; err != nil {
				return err
			}
			if err := tx.Where("question_id IN ?", existingQuestionIDs).Delete(&models.QuestionKnowledgePoint{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Where("paper_id = ?", paperID).Delete(&models.ExamQuestion{}).Error; err != nil {
			return err
		}
		if err := tx.Where("paper_id = ?", paperID).Delete(&models.QuestionGroup{}).Error; err != nil {
			return err
		}
		if err := tx.Where("paper_id = ?", paperID).Delete(&models.PaperSection{}).Error; err != nil {
			return err
		}

		usedNumbers := make(map[int]struct{}, countParsedQuestions(normalizedPaper))
		globalSourceOrder := 0
		globalGroupNo := 0
		for sectionIndex, parsedSection := range normalizedPaper.Sections {
			section := buildSectionRecord(sectionIndex+1, parsedSection)
			section.PaperID = paperID
			if err := tx.Create(&section).Error; err != nil {
				return fmt.Errorf("insert section failed name=%s: %w", section.SectionName, err)
			}

			sectionQuestionCount := 0
			if len(parsedSection.Groups) > 0 {
				for groupIndex, parsedGroup := range parsedSection.Groups {
					globalGroupNo++
					globalSourceOrder++
					group := buildQuestionGroupRecord(&section.ID, globalSourceOrder, globalGroupNo, parsedGroup)
					group.PaperID = paperID
					if err := tx.Create(&group).Error; err != nil {
						return fmt.Errorf("insert question group failed type=%s: %w", parsedGroup.QuestionTypeCode, err)
					}

					groupQuestionCount := 0
					startQuestionNo := 0
					endQuestionNo := 0
					for questionIndex, pqItem := range parsedGroup.Questions {
						globalSourceOrder++
						pqItem.Type = firstNonEmpty(pqItem.Type, parsedGroup.QuestionTypeCode, parsedSection.QuestionTypeCode)
						pqItem.CoreWords = mergeGroupCoreWords(parsedGroup, pqItem)
						pqItem.KnowledgePoints = mergeGroupKnowledgePoints(parsedGroup, pqItem)
						q := buildQuestionRecord(&section.ID, &group.ID, globalSourceOrder, pqItem, usedNumbers)
						q.PaperID = paperID
						q.SubQuestionNo = questionIndex + 1
						if err := tx.Create(&q).Error; err != nil {
							return fmt.Errorf("insert grouped question failed type=%s stem_len=%d: %w", pqItem.Type, len(pqItem.Stem), err)
						}

						if err := saveQuestionRelatedRecords(tx, q.ID, pqItem); err != nil {
							return err
						}
						if startQuestionNo == 0 || q.QuestionNo < startQuestionNo {
							startQuestionNo = q.QuestionNo
						}
						if endQuestionNo == 0 || q.QuestionNo > endQuestionNo {
							endQuestionNo = q.QuestionNo
						}
						groupQuestionCount++
						sectionQuestionCount++
						inserted++
					}

					if err := tx.Model(&group).Updates(map[string]interface{}{
						"question_count":    groupQuestionCount,
						"start_question_no": startQuestionNo,
						"end_question_no":   endQuestionNo,
					}).Error; err != nil {
						return err
					}
					_ = groupIndex
				}
			}

			for _, pqItem := range parsedSection.Questions {
				globalSourceOrder++
				pqItem.Type = firstNonEmpty(pqItem.Type, parsedSection.QuestionTypeCode)
				q := buildQuestionRecord(&section.ID, nil, globalSourceOrder, pqItem, usedNumbers)
				q.PaperID = paperID
				if err := tx.Create(&q).Error; err != nil {
					return fmt.Errorf("insert question failed type=%s stem_len=%d: %w", pqItem.Type, len(pqItem.Stem), err)
				}
				if err := saveQuestionRelatedRecords(tx, q.ID, pqItem); err != nil {
					return err
				}
				sectionQuestionCount++
				inserted++
			}

			if err := tx.Model(&section).Update("question_count", sectionQuestionCount).Error; err != nil {
				return err
			}
		}

		if err := tx.Model(&models.ExamPaper{}).
			Where("id = ?", paperID).
			Update("question_count", inserted).Error; err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	if inserted == 0 {
		return 0, fmt.Errorf("no questions saved, parsed=%d", countParsedQuestions(normalizedPaper))
	}

	return inserted, nil
}

func callLLMAPI(ctx context.Context, textContent string) (ParsedPaper, error) {
	segments := buildLLMSegments(textContent)
	if len(segments) == 0 {
		return ParsedPaper{}, errors.New("no parseable text segments generated")
	}

	client, err := ai.NewLLMClientFromEnv()
	if err != nil {
		return ParsedPaper{}, err
	}

	merged := make([]ParsedQuestion, 0)
	seenStem := make(map[string]struct{})
	for index, segment := range segments {
		log.Printf("[llm] parse provider=%s model=%s segment=%d/%d bytes=%d", client.Provider(), client.Model(), index+1, len(segments), len([]byte(segment)))
		questions, err := callLLMSegmentWithRetry(ctx, client, segment, 0)
		if err != nil {
			return ParsedPaper{}, fmt.Errorf("segment %d/%d failed: %w", index+1, len(segments), err)
		}
		for _, question := range questions {
			stemKey := strings.TrimSpace(question.Stem)
			if stemKey == "" {
				continue
			}
			if _, ok := seenStem[stemKey]; ok {
				continue
			}
			seenStem[stemKey] = struct{}{}
			merged = append(merged, question)
		}
	}

	return normalizeLegacyFlatPaper(merged), nil
}

func callLLMSegmentWithRetry(ctx context.Context, client ai.LLMClient, textContent string, depth int) ([]ParsedQuestion, error) {
	questions, err := callLLMSegmentAPI(ctx, client, textContent)
	if err == nil {
		return questions, nil
	}

	if depth >= 2 || len([]byte(textContent)) <= 2500 {
		return nil, err
	}

	nextLimit := 3000
	if len([]byte(textContent)) <= 3600 {
		nextLimit = 2200
	}

	subSegments := splitTextSegment(textContent, nextLimit)
	if len(subSegments) <= 1 {
		return nil, err
	}

	log.Printf("[llm] retry split provider=%s model=%s depth=%d original_bytes=%d sub_segments=%d", client.Provider(), client.Model(), depth+1, len([]byte(textContent)), len(subSegments))

	merged := make([]ParsedQuestion, 0)
	seenStem := make(map[string]struct{})
	for _, subSegment := range subSegments {
		subQuestions, subErr := callLLMSegmentWithRetry(ctx, client, subSegment, depth+1)
		if subErr != nil {
			return nil, subErr
		}
		for _, question := range subQuestions {
			stemKey := strings.TrimSpace(question.Stem)
			if stemKey == "" {
				continue
			}
			if _, ok := seenStem[stemKey]; ok {
				continue
			}
			seenStem[stemKey] = struct{}{}
			merged = append(merged, question)
		}
	}

	return merged, nil
}

func callLLMSegmentAPI(ctx context.Context, client ai.LLMClient, textContent string) ([]ParsedQuestion, error) {
	prompt := fmt.Sprintf(promptTemplate, textContent)
	jsonText, err := client.Complete(ctx, prompt, ai.CompletionOptions{Temperature: 0.2})
	if err != nil {
		return nil, err
	}
	log.Printf("[llm] content provider=%s model=%s length=%d", client.Provider(), client.Model(), len(jsonText))
	parsedPaper, err := extractAndParseJSON(jsonText)
	if err != nil {
		return nil, err
	}

	questions := make([]ParsedQuestion, 0, countParsedQuestions(parsedPaper))
	for _, section := range parsedPaper.Sections {
		if len(section.Questions) > 0 {
			questions = append(questions, section.Questions...)
		}
		for _, group := range section.Groups {
			questions = append(questions, group.Questions...)
		}
	}
	return questions, nil
}

func buildLLMSegments(text string) []string {
	sections := extractRelevantSections(text)
	totalSectionBytes := 0
	for _, section := range sections {
		totalSectionBytes += len([]byte(section))
	}
	if len(sections) == 0 || totalSectionBytes < 1000 {
		sections = []string{text}
	}

	segments := make([]string, 0, len(sections))
	for _, section := range sections {
		segments = append(segments, splitTextSegment(section, 6000)...)
	}
	return segments
}

func extractRelevantSections(text string) []string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\r", "\n")

	lines := strings.Split(text, "\n")
	sections := make([]string, 0, 2)
	var current []string
	inTargetSection := false

	for _, rawLine := range lines {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			if inTargetSection {
				current = append(current, "")
			}
			continue
		}

		if isTargetQuestionHeading(line) {
			if inTargetSection && len(current) > 0 {
				sections = append(sections, strings.Join(current, "\n"))
			}
			inTargetSection = true
			current = []string{line}
			continue
		}

		if inTargetSection && isSectionHeading(line) {
			if len(current) > 0 {
				sections = append(sections, strings.Join(current, "\n"))
			}
			inTargetSection = false
			current = nil
			continue
		}

		if inTargetSection {
			current = append(current, line)
		}
	}

	if inTargetSection && len(current) > 0 {
		sections = append(sections, strings.Join(current, "\n"))
	}

	return sections
}

func isTargetQuestionHeading(line string) bool {
	targetKeywords := []string{"单项填空", "单项选择", "语法填空"}
	for _, keyword := range targetKeywords {
		if strings.Contains(line, keyword) {
			return true
		}
	}
	return false
}

func isSectionHeading(line string) bool {
	if isTargetQuestionHeading(line) {
		return false
	}

	sectionPatterns := []*regexp.Regexp{
		regexp.MustCompile(`^\s*[IVXLC]+\s*[.．、]`),
		regexp.MustCompile(`^\s*[一二三四五六七八九十]+\s*[、.．]`),
		regexp.MustCompile(`^\s*[A-Z]{2,}\.`),
	}
	for _, pattern := range sectionPatterns {
		if pattern.MatchString(line) {
			return true
		}
	}
	return false
}

func splitTextSegment(text string, maxBytes int) []string {
	text = strings.TrimSpace(text)
	if text == "" {
		return nil
	}
	if len([]byte(text)) <= maxBytes {
		return []string{text}
	}

	lines := strings.Split(text, "\n")
	segments := make([]string, 0, 4)
	currentLines := make([]string, 0, len(lines))
	currentBytes := 0

	flush := func() {
		if len(currentLines) == 0 {
			return
		}
		segments = append(segments, strings.TrimSpace(strings.Join(currentLines, "\n")))
		currentLines = nil
		currentBytes = 0
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		lineBytes := len([]byte(line)) + 1

		if currentBytes > 0 && currentBytes+lineBytes > maxBytes && looksLikeQuestionBoundary(trimmed) {
			flush()
		} else if currentBytes > 0 && currentBytes+lineBytes > maxBytes {
			flush()
		}

		currentLines = append(currentLines, line)
		currentBytes += lineBytes
	}
	flush()

	return segments
}

func looksLikeQuestionBoundary(line string) bool {
	if line == "" {
		return false
	}

	boundaryPatterns := []*regexp.Regexp{
		regexp.MustCompile(`^\d+\s*[.．、]`),
		regexp.MustCompile(`^\(\d+\)`),
		regexp.MustCompile(`^\d+\s`),
	}
	for _, pattern := range boundaryPatterns {
		if pattern.MatchString(line) {
			return true
		}
	}
	return false
}

func extractAndParseJSON(text string) (ParsedPaper, error) {
	// Clean markdown json blocks
	re := regexp.MustCompile(`(?s)\x60\x60\x60(?:json)?(.*?)\x60\x60\x60`)
	matches := re.FindStringSubmatch(text)

	jsonStr := text
	if len(matches) > 1 {
		jsonStr = matches[1]
	}
	jsonStr = strings.TrimSpace(jsonStr)

	// Try to find the outer JSON payload if there is explanatory text around it.
	if !strings.HasPrefix(jsonStr, "{") && !strings.HasPrefix(jsonStr, "[") {
		objectStart := strings.Index(jsonStr, "{")
		objectEnd := strings.LastIndex(jsonStr, "}")
		arrayStart := strings.Index(jsonStr, "[")
		arrayEnd := strings.LastIndex(jsonStr, "]")

		switch {
		case objectStart != -1 && objectEnd != -1 && objectEnd > objectStart:
			jsonStr = jsonStr[objectStart : objectEnd+1]
		case arrayStart != -1 && arrayEnd != -1 && arrayEnd > arrayStart:
			jsonStr = jsonStr[arrayStart : arrayEnd+1]
		}
	}

	var paper ParsedPaper
	if err := json.Unmarshal([]byte(jsonStr), &paper); err == nil {
		normalized := normalizeParsedPaper(paper)
		log.Printf("[parse_json] parsed sections=%d questions=%d", len(normalized.Sections), countParsedQuestions(normalized))
		return normalized, nil
	}

	var questions []ParsedQuestion
	err := json.Unmarshal([]byte(jsonStr), &questions)
	if err != nil {
		log.Printf("[parse_json] unmarshal failed err=%v json_preview=%s", err, previewText(jsonStr, 400))
		return ParsedPaper{}, err
	}
	normalized := normalizeLegacyFlatPaper(questions)
	log.Printf("[parse_json] parsed legacy questions=%d", countParsedQuestions(normalized))
	return normalized, nil
}

func previewText(text string, max int) string {
	r := []rune(strings.TrimSpace(text))
	if len(r) <= max {
		return string(r)
	}
	return string(r[:max]) + "...(truncated)"
}

func countParsedQuestions(parsed ParsedPaper) int {
	total := 0
	for _, section := range parsed.Sections {
		total += len(section.Questions)
		for _, group := range section.Groups {
			total += len(group.Questions)
		}
	}
	return total
}

func saveQuestionRelatedRecords(tx *gorm.DB, questionID uint, parsed ParsedQuestion) error {
	options := buildQuestionOptions(questionID, parsed)
	if len(options) > 0 {
		if err := tx.Create(&options).Error; err != nil {
			return fmt.Errorf("insert options failed question_id=%d: %w", questionID, err)
		}
	}

	answers := buildQuestionAnswers(questionID, parsed)
	if len(answers) > 0 {
		if err := tx.Create(&answers).Error; err != nil {
			return fmt.Errorf("insert answers failed question_id=%d: %w", questionID, err)
		}
	}

	coreWords := buildQuestionCoreWords(questionID, parsed)
	if len(coreWords) > 0 {
		if err := tx.Create(&coreWords).Error; err != nil {
			return fmt.Errorf("insert core words failed question_id=%d: %w", questionID, err)
		}
	}

	knowledgePoints := buildKnowledgePoints(questionID, parsed)
	if len(knowledgePoints) > 0 {
		if err := tx.Create(&knowledgePoints).Error; err != nil {
			return fmt.Errorf("insert knowledge points failed question_id=%d: %w", questionID, err)
		}
	}
	return nil
}

func prepareTextForLLM(text string) string {
	text = strings.TrimSpace(text)
	if len([]byte(text)) <= maxLLMTextBytes {
		return text
	}

	var builder strings.Builder
	builder.Grow(maxLLMTextBytes)
	currentSize := 0
	for _, r := range text {
		rb := []byte(string(r))
		if currentSize+len(rb) > maxLLMTextBytes {
			break
		}
		builder.WriteRune(r)
		currentSize += len(rb)
	}

	return builder.String()
}

func isSupportedFileExt(ext string) bool {
	switch ext {
	case ".txt", ".md", ".markdown", ".pdf", ".doc", ".docx", ".rtf", ".zip", ".rar",
		".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tif", ".tiff", ".webp":
		return true
	default:
		return false
	}
}

func isSupportedInnerFileExt(ext string) bool {
	switch ext {
	case ".txt", ".md", ".markdown", ".pdf", ".doc", ".docx", ".rtf",
		".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tif", ".tiff", ".webp":
		return true
	default:
		return false
	}
}

func isImageFileExt(ext string) bool {
	switch ext {
	case ".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tif", ".tiff", ".webp":
		return true
	default:
		return false
	}
}

func extractTextFromFile(ctx context.Context, filePath string) (ExtractResult, error) {
	return defaultTextExtractor.Extract(ctx, filePath)
}

func extractTextFromPDF(filePath string) (string, error) {
	f, reader, err := pdf.Open(filePath)
	if err != nil {
		log.Printf("[ocr] pdf open failed, fallback to OCR path=%s err=%v", filePath, err)
		return extractTextFromPDFByOCR(filePath)
	}
	defer f.Close()

	textReader, err := reader.GetPlainText()
	if err != nil {
		log.Printf("[ocr] pdf text reader failed, fallback to OCR path=%s err=%v", filePath, err)
		return extractTextFromPDFByOCR(filePath)
	}
	b, err := io.ReadAll(textReader)
	if err != nil {
		log.Printf("[ocr] pdf text read failed, fallback to OCR path=%s err=%v", filePath, err)
		return extractTextFromPDFByOCR(filePath)
	}

	text := strings.TrimSpace(string(b))
	if text != "" {
		return text, nil
	}
	log.Printf("[ocr] pdf text empty, fallback to OCR path=%s", filePath)
	return extractTextFromPDFByOCR(filePath)
}

func extractTextFromDOCXBytes(b []byte) (string, error) {
	tmp, err := os.CreateTemp("", "exam-docx-*.docx")
	if err != nil {
		return "", err
	}
	tmpPath := tmp.Name()
	if _, err := tmp.Write(b); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return "", err
	}
	tmp.Close()
	defer os.Remove(tmpPath)
	return extractDOCX(tmpPath)
}

func extractTextFromImageFile(filePath string) (string, error) {
	cfg := ai.LoadRuntimeConfig()
	if cfg.OCRProvider == ai.OCRProviderBigModel && supportsBigModelOCRImage(filePath) {
		text, err := extractTextFromImageByBigModelOCR(filePath)
		if err == nil && strings.TrimSpace(text) != "" {
			return text, nil
		}
		if err != nil {
			log.Printf("[ocr] remote OCR failed path=%s err=%v", filePath, err)
		}
	}
	return runTesseractOCR(filePath)
}

func extractTextFromPDFByOCR(filePath string) (string, error) {
	if _, err := exec.LookPath("pdftoppm"); err != nil {
		return "", errors.New("pdftoppm is not installed; install poppler to enable OCR fallback for pdf")
	}

	tmpDir, err := os.MkdirTemp("", "exam-pdf-ocr-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	imagePrefix := filepath.Join(tmpDir, "page")
	// Convert first 20 pages to png for OCR fallback.
	cmd := exec.Command("pdftoppm", "-png", "-f", "1", "-l", "20", filePath, imagePrefix)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("pdftoppm failed: %v, output=%s", err, strings.TrimSpace(string(out)))
	}

	pageFiles, err := filepath.Glob(imagePrefix + "-*.png")
	if err != nil {
		return "", err
	}
	if len(pageFiles) == 0 {
		return "", errors.New("pdf OCR fallback found no converted images")
	}

	var allText []string
	for _, pageFile := range pageFiles {
		pageText, err := extractTextFromImageFile(pageFile)
		if err != nil {
			log.Printf("[ocr] page OCR failed page=%s err=%v", pageFile, err)
			continue
		}
		if strings.TrimSpace(pageText) != "" {
			allText = append(allText, pageText)
		}
	}

	merged := strings.TrimSpace(strings.Join(allText, "\n\n"))
	if merged == "" {
		return "", errors.New("pdf OCR fallback produced empty text")
	}
	return merged, nil
}

func supportsBigModelOCRImage(filePath string) bool {
	switch strings.ToLower(filepath.Ext(filePath)) {
	case ".png", ".jpg", ".jpeg", ".bmp":
		return true
	default:
		return false
	}
}

func extractTextFromImageByBigModelOCR(filePath string) (string, error) {
	client, err := ai.NewOCRClientFromEnv()
	if err != nil {
		return "", err
	}
	return client.RecognizeImage(context.Background(), filePath)
}

func runTesseractOCR(filePath string) (string, error) {
	if _, err := exec.LookPath("tesseract"); err != nil {
		return "", errors.New("tesseract is not installed; install tesseract-ocr to enable OCR")
	}

	lang := os.Getenv("OCR_LANG")
	if strings.TrimSpace(lang) == "" {
		lang = "eng+chi_sim"
	}

	tmpFile, err := os.CreateTemp("", "exam-ocr-out-*")
	if err != nil {
		return "", err
	}
	tmpBase := tmpFile.Name()
	tmpFile.Close()
	_ = os.Remove(tmpBase)
	defer os.Remove(tmpBase + ".txt")

	cmd := exec.Command("tesseract", filePath, tmpBase, "-l", lang, "--psm", "6")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("tesseract failed: %v, output=%s", err, strings.TrimSpace(string(out)))
	}

	outBytes, err := os.ReadFile(tmpBase + ".txt")
	if err != nil {
		return "", err
	}
	return string(outBytes), nil
}

func extractTextFromZipFile(filePath string, depth int) (string, error) {
	if depth >= maxArchiveDepth {
		return "", fmt.Errorf("archive nesting too deep: %s", filePath)
	}

	zr, err := zip.OpenReader(filePath)
	if err != nil {
		return "", err
	}
	defer zr.Close()

	var allText []string
	for _, file := range zr.File {
		if file.FileInfo().IsDir() {
			continue
		}
		entryName := file.Name
		entryExt := strings.ToLower(filepath.Ext(entryName))
		if !isSupportedInnerFileExt(entryExt) && entryExt != ".zip" && entryExt != ".rar" {
			continue
		}

		rc, err := file.Open()
		if err != nil {
			log.Printf("[parse] zip open entry failed archive=%s entry=%s err=%v", filePath, entryName, err)
			continue
		}
		entryBytes, readErr := io.ReadAll(rc)
		closeErr := rc.Close()
		if readErr != nil {
			log.Printf("[parse] zip read entry failed archive=%s entry=%s err=%v", filePath, entryName, readErr)
			continue
		}
		if closeErr != nil {
			log.Printf("[parse] zip close entry failed archive=%s entry=%s err=%v", filePath, entryName, closeErr)
			continue
		}

		text, err := extractTextFromArchiveEntry(entryName, entryBytes, depth+1)
		if err != nil {
			log.Printf("[parse] zip entry parse failed archive=%s entry=%s err=%v", filePath, entryName, err)
			continue
		}
		if strings.TrimSpace(text) != "" {
			allText = append(allText, text)
		}
	}

	merged := strings.TrimSpace(strings.Join(allText, "\n\n"))
	if merged == "" {
		return "", fmt.Errorf("no parseable content found in zip: %s", filePath)
	}
	return merged, nil
}

func extractTextFromRarFile(filePath string, depth int) (string, error) {
	if depth >= maxArchiveDepth {
		return "", fmt.Errorf("archive nesting too deep: %s", filePath)
	}

	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	rr, err := rardecode.NewReader(f, "")
	if err != nil {
		return "", err
	}

	var allText []string
	for {
		header, err := rr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		if header.IsDir {
			continue
		}

		entryName := header.Name
		entryExt := strings.ToLower(filepath.Ext(entryName))
		if !isSupportedInnerFileExt(entryExt) && entryExt != ".zip" && entryExt != ".rar" {
			continue
		}

		entryBytes, err := io.ReadAll(rr)
		if err != nil {
			log.Printf("[parse] rar read entry failed archive=%s entry=%s err=%v", filePath, entryName, err)
			continue
		}

		text, err := extractTextFromArchiveEntry(entryName, entryBytes, depth+1)
		if err != nil {
			log.Printf("[parse] rar entry parse failed archive=%s entry=%s err=%v", filePath, entryName, err)
			continue
		}
		if strings.TrimSpace(text) != "" {
			allText = append(allText, text)
		}
	}

	merged := strings.TrimSpace(strings.Join(allText, "\n\n"))
	if merged == "" {
		return "", fmt.Errorf("no parseable content found in rar: %s", filePath)
	}
	return merged, nil
}

func extractTextFromArchiveEntry(entryName string, entryBytes []byte, depth int) (string, error) {
	ext := strings.ToLower(filepath.Ext(entryName))
	switch ext {
	case ".txt", ".md", ".markdown", ".rtf":
		return string(entryBytes), nil
	case ".docx":
		return extractTextFromDOCXBytes(entryBytes)
	case ".pdf", ".doc":
		tmp, err := os.CreateTemp("", "exam-parser-*"+ext)
		if err != nil {
			return "", err
		}
		tmpPath := tmp.Name()
		if _, err := tmp.Write(entryBytes); err != nil {
			tmp.Close()
			os.Remove(tmpPath)
			return "", err
		}
		tmp.Close()
		defer os.Remove(tmpPath)

		if ext == ".pdf" {
			return extractTextFromPDF(tmpPath)
		}
		result, err := extractTextFromFile(context.Background(), tmpPath)
		if err != nil {
			return "", err
		}
		return result.Text, nil
	case ".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tif", ".tiff", ".webp":
		tmp, err := os.CreateTemp("", "exam-parser-*"+ext)
		if err != nil {
			return "", err
		}
		tmpPath := tmp.Name()
		if _, err := tmp.Write(entryBytes); err != nil {
			tmp.Close()
			os.Remove(tmpPath)
			return "", err
		}
		tmp.Close()
		defer os.Remove(tmpPath)
		return extractTextFromImageFile(tmpPath)
	case ".zip":
		tmp, err := os.CreateTemp("", "exam-parser-*.zip")
		if err != nil {
			return "", err
		}
		tmpPath := tmp.Name()
		if _, err := tmp.Write(entryBytes); err != nil {
			tmp.Close()
			os.Remove(tmpPath)
			return "", err
		}
		tmp.Close()
		defer os.Remove(tmpPath)
		return extractTextFromZipFile(tmpPath, depth)
	case ".rar":
		tmp, err := os.CreateTemp("", "exam-parser-*.rar")
		if err != nil {
			return "", err
		}
		tmpPath := tmp.Name()
		if _, err := tmp.Write(entryBytes); err != nil {
			tmp.Close()
			os.Remove(tmpPath)
			return "", err
		}
		tmp.Close()
		defer os.Remove(tmpPath)
		return extractTextFromRarFile(tmpPath, depth)
	default:
		return "", fmt.Errorf("unsupported archive entry extension: %s", ext)
	}
}
