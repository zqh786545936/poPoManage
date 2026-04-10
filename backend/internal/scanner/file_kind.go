package scanner

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type FileKind string

const (
	fileKindUnknown FileKind = "unknown"
	fileKindText    FileKind = "text"
	fileKindRTF     FileKind = "rtf"
	fileKindPDF     FileKind = "pdf"
	fileKindDOC     FileKind = "doc"
	fileKindDOCX    FileKind = "docx"
	fileKindZIP     FileKind = "zip"
	fileKindRAR     FileKind = "rar"
	fileKindImage   FileKind = "image"
)

type ExtractResult struct {
	Kind         FileKind
	Text         string
	HasTextLayer bool
	Warnings     []string
}

type TextExtractor interface {
	Extract(ctx context.Context, filePath string) (ExtractResult, error)
}

type defaultExtractor struct{}

var defaultTextExtractor TextExtractor = defaultExtractor{}

func (defaultExtractor) Extract(ctx context.Context, filePath string) (ExtractResult, error) {
	select {
	case <-ctx.Done():
		return ExtractResult{}, ctx.Err()
	default:
	}

	kind, err := detectFileKind(filePath)
	if err != nil {
		return ExtractResult{}, err
	}

	switch kind {
	case fileKindText, fileKindRTF:
		b, err := os.ReadFile(filePath)
		if err != nil {
			return ExtractResult{}, err
		}
		text := strings.TrimSpace(string(b))
		return ExtractResult{Kind: kind, Text: text, HasTextLayer: text != ""}, nil
	case fileKindPDF:
		text, err := extractTextFromPDF(filePath)
		return ExtractResult{Kind: kind, Text: strings.TrimSpace(text), HasTextLayer: strings.TrimSpace(text) != ""}, err
	case fileKindDOC:
		text, err := extractDOC(filePath)
		return ExtractResult{Kind: kind, Text: strings.TrimSpace(text), HasTextLayer: strings.TrimSpace(text) != ""}, err
	case fileKindDOCX:
		text, err := extractDOCX(filePath)
		return ExtractResult{Kind: kind, Text: strings.TrimSpace(text), HasTextLayer: strings.TrimSpace(text) != ""}, err
	case fileKindZIP:
		text, err := extractTextFromZipFile(filePath, 0)
		return ExtractResult{Kind: kind, Text: strings.TrimSpace(text), HasTextLayer: strings.TrimSpace(text) != ""}, err
	case fileKindRAR:
		text, err := extractTextFromRarFile(filePath, 0)
		return ExtractResult{Kind: kind, Text: strings.TrimSpace(text), HasTextLayer: strings.TrimSpace(text) != ""}, err
	case fileKindImage:
		text, err := extractTextFromImageFile(filePath)
		return ExtractResult{Kind: kind, Text: strings.TrimSpace(text), HasTextLayer: strings.TrimSpace(text) != ""}, err
	default:
		return ExtractResult{}, fmt.Errorf("%w: %s", ErrUnsupportedFormat, filePath)
	}
}

func detectFileKind(filePath string) (FileKind, error) {
	head, err := readFileHeader(filePath, 8)
	if err != nil {
		return fileKindUnknown, err
	}

	switch {
	case bytes.Equal(head, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}):
		return fileKindDOC, nil
	case bytes.HasPrefix(head, []byte("PK\x03\x04")):
		isDOCX, err := looksLikeDOCX(filePath)
		if err != nil {
			return fileKindUnknown, err
		}
		if isDOCX {
			return fileKindDOCX, nil
		}
		return fileKindZIP, nil
	case bytes.HasPrefix(head, []byte("%PDF")):
		return fileKindPDF, nil
	case bytes.HasPrefix(head, []byte("{\\rtf")):
		return fileKindRTF, nil
	case len(head) >= 4 && bytes.Equal(head[:4], []byte("Rar!")):
		return fileKindRAR, nil
	}

	ext := strings.ToLower(filepath.Ext(filePath))
	switch ext {
	case ".txt", ".md", ".markdown":
		return fileKindText, nil
	case ".rtf":
		return fileKindRTF, nil
	case ".pdf":
		return fileKindPDF, nil
	case ".doc":
		return fileKindDOC, nil
	case ".docx":
		return fileKindDOCX, nil
	case ".zip":
		return fileKindZIP, nil
	case ".rar":
		return fileKindRAR, nil
	case ".jpg", ".jpeg", ".png", ".bmp", ".gif", ".tif", ".tiff", ".webp":
		return fileKindImage, nil
	default:
		return fileKindUnknown, nil
	}
}

func looksLikeDOCX(filePath string) (bool, error) {
	reader, err := zip.OpenReader(filePath)
	if err != nil {
		return false, err
	}
	defer reader.Close()

	for _, file := range reader.File {
		if file.Name == "word/document.xml" {
			return true, nil
		}
	}

	return false, nil
}

func readFileHeader(filePath string, size int) ([]byte, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	head := make([]byte, size)
	n, err := file.Read(head)
	if err != nil && n == 0 {
		return nil, err
	}
	return head[:n], nil
}
