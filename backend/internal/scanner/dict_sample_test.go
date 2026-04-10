package scanner

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestExtractJuniorDictSample(t *testing.T) {
	samplePath := filepath.Clean(filepath.Join("..", "..", "..", "dict", "ju", "（赠）中考英语1600词汇详解版.doc"))
	if _, err := os.Stat(samplePath); err != nil {
		t.Skipf("dict sample not available: %v", err)
	}

	result, err := extractTextFromFile(context.Background(), samplePath)
	if err != nil {
		t.Fatalf("extract dict doc: %v", err)
	}

	text := strings.TrimSpace(result.Text)
	t.Logf("dict doc length=%d preview=%q", len(text), text[:minTest(1200, len(text))])
	if len(text) < 500 {
		t.Fatalf("extracted dict text too short: %d", len(text))
	}
}
