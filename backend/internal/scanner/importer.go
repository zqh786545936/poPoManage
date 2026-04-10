package scanner

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"exam-assistant-backend/internal/db"
	"exam-assistant-backend/internal/models"

	"gorm.io/gorm"
)

func ImportFile(ctx context.Context, filePath string) (*models.ExamPaper, int64, error) {
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return nil, 0, err
	}

	info, err := os.Stat(absPath)
	if err != nil {
		return nil, 0, err
	}
	if info.IsDir() {
		return nil, 0, fmt.Errorf("path is a directory: %s", absPath)
	}

	ext := strings.ToLower(filepath.Ext(absPath))
	if !isSupportedFileExt(ext) {
		return nil, 0, fmt.Errorf("%w: %s", ErrUnsupportedFormat, ext)
	}

	examDataRoot, err := filepath.Abs("../examData")
	if err != nil {
		return nil, 0, err
	}

	paper, err := ensurePaperRecord(examDataRoot, absPath, ext)
	if err != nil {
		return nil, 0, err
	}

	if err := db.DB.Model(paper).Updates(map[string]interface{}{
		"status":    paperStatusProcessing,
		"parsed_at": nil,
	}).Error; err != nil {
		return nil, 0, err
	}
	paper.Status = paperStatusProcessing
	paper.ParsedAt = nil

	if err := processFile(ctx, absPath, paper); err != nil {
		_ = db.DB.Model(paper).Update("status", paperStatusFailed).Error
		return paper, 0, err
	}

	now := time.Now()
	if err := db.DB.Model(paper).Updates(map[string]interface{}{
		"status":    paperStatusCompleted,
		"parsed_at": &now,
	}).Error; err != nil {
		return nil, 0, err
	}
	paper.Status = paperStatusCompleted
	paper.ParsedAt = &now

	var questionCount int64
	if err := db.DB.Model(&models.ExamQuestion{}).Where("paper_id = ?", paper.ID).Count(&questionCount).Error; err != nil {
		return nil, 0, err
	}

	return paper, questionCount, nil
}

func ensurePaperRecord(examDataRoot string, absPath string, ext string) (*models.ExamPaper, error) {
	relPath, err := filepath.Rel(examDataRoot, absPath)
	if err != nil {
		relPath = filepath.Base(absPath)
	}
	if strings.HasPrefix(relPath, "..") {
		relPath = filepath.Base(absPath)
	}

	baseName := strings.TrimSuffix(filepath.Base(absPath), ext)
	regionName, regionCode, examYear, displayName := parseFileName(baseName)

	var paper models.ExamPaper
	result := db.DB.Where("original_file_name = ?", relPath).First(&paper)
	if result.Error != nil {
		if !errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, result.Error
		}

		paper = models.ExamPaper{
			OriginalFileName:  relPath,
			ParsedDisplayName: displayName,
			RegionCode:        regionCode,
			RegionName:        regionName,
			ExamYear:          examYear,
			Status:            paperStatusPending,
		}
		if err := db.DB.Create(&paper).Error; err != nil {
			return nil, err
		}
		return &paper, nil
	}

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
	if len(updates) > 0 {
		if err := db.DB.Model(&paper).Updates(updates).Error; err != nil {
			return nil, err
		}
	}

	return &paper, nil
}
