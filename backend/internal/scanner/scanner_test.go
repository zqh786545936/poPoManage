package scanner

import (
	"archive/zip"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseStructuredFileName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		input      string
		wantRegion string
		wantCode   string
		wantYear   int
	}{
		{
			name:       "city and year",
			input:      "云南省昆明市2016年中考英语真题试题（扫描版，含答案）",
			wantRegion: "昆明市",
			wantCode:   "530100",
			wantYear:   2016,
		},
		{
			name:       "province alias canonicalized",
			input:      "宁夏2016年中考英语真题试题（扫描版，含答案）",
			wantRegion: "宁夏回族自治区",
			wantCode:   "640000",
			wantYear:   2016,
		},
		{
			name:       "special region kept",
			input:      "黑龙江省龙东地区2016年中考英语真题",
			wantRegion: "龙东地区",
			wantCode:   "230000",
			wantYear:   2016,
		},
	}

	for _, testCase := range testCases {
		testCase := testCase
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			region, code, year := parseStructuredFileName(testCase.input)
			if region != testCase.wantRegion {
				t.Fatalf("region mismatch: got %q want %q", region, testCase.wantRegion)
			}
			if code != testCase.wantCode {
				t.Fatalf("code mismatch: got %q want %q", code, testCase.wantCode)
			}
			if year != testCase.wantYear {
				t.Fatalf("year mismatch: got %d want %d", year, testCase.wantYear)
			}
		})
	}
}

func TestDetectFileKind(t *testing.T) {
	t.Parallel()

	tempDir := t.TempDir()

	docPath := filepath.Join(tempDir, "sample.doc")
	if err := os.WriteFile(docPath, []byte{0xD0, 0xCF, 0x11, 0xE0, 0xA1, 0xB1, 0x1A, 0xE1}, 0o600); err != nil {
		t.Fatalf("write doc header: %v", err)
	}

	docxPath := filepath.Join(tempDir, "sample.docx")
	if err := writeTestDOCX(docxPath); err != nil {
		t.Fatalf("write docx: %v", err)
	}

	kind, err := detectFileKind(docPath)
	if err != nil {
		t.Fatalf("detect doc kind: %v", err)
	}
	if kind != fileKindDOC {
		t.Fatalf("doc kind mismatch: got %s", kind)
	}

	kind, err = detectFileKind(docxPath)
	if err != nil {
		t.Fatalf("detect docx kind: %v", err)
	}
	if kind != fileKindDOCX {
		t.Fatalf("docx kind mismatch: got %s", kind)
	}
}

func TestExtractDOCX(t *testing.T) {
	t.Parallel()

	docxPath := filepath.Join(t.TempDir(), "sample.docx")
	if err := writeTestDOCX(docxPath); err != nil {
		t.Fatalf("write docx: %v", err)
	}

	result, err := extractTextFromFile(context.Background(), docxPath)
	if err != nil {
		t.Fatalf("extract docx: %v", err)
	}

	if result.Kind != fileKindDOCX {
		t.Fatalf("kind mismatch: got %s", result.Kind)
	}
	if !strings.Contains(result.Text, "第一行") || !strings.Contains(result.Text, "Second line") {
		t.Fatalf("unexpected docx text: %q", result.Text)
	}
}

func TestExtractDOCFromSample(t *testing.T) {
	samplePath := filepath.Clean(filepath.Join("..", "..", "..", "examData", "2016年全国中考YINGYU99份", "上海市2016年中考英语真题试题（含解析）.doc"))
	if _, err := os.Stat(samplePath); err != nil {
		t.Skipf("sample doc not available: %v", err)
	}

	result, err := extractTextFromFile(context.Background(), samplePath)
	if err != nil {
		t.Fatalf("extract doc: %v", err)
	}
	if result.Kind != fileKindDOC {
		t.Fatalf("kind mismatch: got %s", result.Kind)
	}
	if len(strings.TrimSpace(result.Text)) < 200 {
		t.Fatalf("extracted doc text too short: %d", len(result.Text))
	}
	if strings.Contains(result.Text[:minTest(120, len(result.Text))], "\x00") {
		t.Fatalf("unexpected binary text prefix: %q", result.Text[:minTest(80, len(result.Text))])
	}
}

func TestExtractAnhuiDOCSample(t *testing.T) {
	samplePath := filepath.Clean(filepath.Join("..", "..", "..", "examData", "2016年全国中考YINGYU99份", "安徽省2016年中考英语真题试题（含答案）.doc"))
	if _, err := os.Stat(samplePath); err != nil {
		t.Skipf("sample doc not available: %v", err)
	}

	result, err := extractTextFromFile(context.Background(), samplePath)
	if err != nil {
		t.Fatalf("extract doc: %v", err)
	}
	if result.Kind != fileKindDOC {
		t.Fatalf("kind mismatch: got %s", result.Kind)
	}

	text := strings.TrimSpace(result.Text)
	t.Logf("anhui doc length=%d preview=%q", len(text), text[:minTest(220, len(text))])
	if len(text) < 500 {
		t.Fatalf("extracted doc text too short: %d", len(text))
	}
}

func TestExtractYaAnPDFSample(t *testing.T) {
	samplePath := filepath.Clean(filepath.Join("..", "..", "..", "examData", "2016年全国中考YINGYU99份", "2016四川雅安中考英语试题解析.pdf"))
	if _, err := os.Stat(samplePath); err != nil {
		t.Skipf("sample pdf not available: %v", err)
	}

	result, err := extractTextFromFile(context.Background(), samplePath)
	if err != nil {
		t.Fatalf("extract pdf: %v", err)
	}
	if result.Kind != fileKindPDF {
		t.Fatalf("kind mismatch: got %s", result.Kind)
	}

	text := strings.TrimSpace(result.Text)
	t.Logf("yaan pdf length=%d preview=%q", len(text), text[:minTest(220, len(text))])
	if len(text) < 500 {
		t.Fatalf("extracted pdf text too short: %d", len(text))
	}
}

func writeTestDOCX(filePath string) error {
	file, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := zip.NewWriter(file)
	defer writer.Close()

	document, err := writer.Create("word/document.xml")
	if err != nil {
		return err
	}

	content := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p><w:r><w:t>第一行</w:t></w:r></w:p>
    <w:p><w:r><w:t>Second line</w:t></w:r></w:p>
  </w:body>
</w:document>`
	if _, err := document.Write([]byte(content)); err != nil {
		return err
	}

	types, err := writer.Create("[Content_Types].xml")
	if err != nil {
		return err
	}
	_, err = types.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
  <Default Extension="xml" ContentType="application/xml"/>
</Types>`))
	return err
}

func minTest(a, b int) int {
	if a < b {
		return a
	}
	return b
}
