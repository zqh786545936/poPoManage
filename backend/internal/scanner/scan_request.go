package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	schoolStagePrimary = "primary"
	schoolStageJunior  = "junior"
)

type ScanOptions struct {
	SubDir      string `json:"sub_dir"`
	SchoolStage string `json:"school_stage"`
}

func (options ScanOptions) Normalize() (ScanOptions, error) {
	rawStage := strings.TrimSpace(options.SchoolStage)
	normalized := ScanOptions{
		SubDir:      strings.TrimSpace(options.SubDir),
		SchoolStage: normalizeSchoolStage(rawStage),
	}
	if rawStage != "" && normalized.SchoolStage == "" {
		return ScanOptions{}, fmt.Errorf("unsupported school stage: %s", rawStage)
	}
	if normalized.SchoolStage == "" {
		normalized.SchoolStage = schoolStageJunior
	}
	return normalized, nil
}

func normalizeSchoolStage(raw string) string {
	switch strings.TrimSpace(strings.ToLower(raw)) {
	case "", schoolStageJunior, "初中":
		if strings.TrimSpace(raw) == "" {
			return ""
		}
		return schoolStageJunior
	case schoolStagePrimary, "小学":
		return schoolStagePrimary
	default:
		return ""
	}
}

func schoolStageLabel(stage string) string {
	switch normalizeSchoolStage(stage) {
	case schoolStagePrimary:
		return "小学"
	case schoolStageJunior:
		return "初中"
	default:
		return ""
	}
}

func resolveScanRoot(subDir string) (string, string, error) {
	baseRoot, err := filepath.Abs("../examData")
	if err != nil {
		return "", "", err
	}

	cleanSubDir := strings.TrimSpace(subDir)
	if cleanSubDir == "" {
		return baseRoot, "", nil
	}

	targetRoot := filepath.Clean(filepath.Join(baseRoot, cleanSubDir))
	relative, err := filepath.Rel(baseRoot, targetRoot)
	if err != nil {
		return "", "", err
	}
	if relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", "", fmt.Errorf("scan sub directory is outside examData: %s", cleanSubDir)
	}

	info, err := os.Stat(targetRoot)
	if err != nil {
		return "", "", err
	}
	if !info.IsDir() {
		return "", "", fmt.Errorf("scan target is not a directory: %s", cleanSubDir)
	}

	return targetRoot, filepath.ToSlash(relative), nil
}

func listScannableFolders() ([]string, error) {
	baseRoot, err := filepath.Abs("../examData")
	if err != nil {
		return nil, err
	}

	entries := []string{""}
	err = filepath.WalkDir(baseRoot, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !d.IsDir() || path == baseRoot {
			return nil
		}

		relative, err := filepath.Rel(baseRoot, path)
		if err != nil {
			return err
		}
		entries = append(entries, filepath.ToSlash(relative))
		return nil
	})
	if err != nil {
		return nil, err
	}

	return entries, nil
}

func ListScannableFolders() ([]string, error) {
	return listScannableFolders()
}
