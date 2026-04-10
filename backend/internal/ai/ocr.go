package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type OCRClient interface {
	RecognizeImage(ctx context.Context, filePath string) (string, error)
}

type ocrClient struct {
	cfg        RuntimeConfig
	httpClient *http.Client
}

type ocrResponse struct {
	TaskID         any    `json:"task_id"`
	Message        string `json:"message"`
	Status         string `json:"status"`
	WordsResultNum int    `json:"words_result_num"`
	WordsResult    []struct {
		Words string `json:"words"`
	} `json:"words_result"`
}

func NewOCRClientFromEnv() (OCRClient, error) {
	return NewOCRClient(LoadRuntimeConfig())
}

func NewOCRClient(cfg RuntimeConfig) (OCRClient, error) {
	if err := cfg.ValidateOCR(); err != nil {
		return nil, err
	}
	return &ocrClient{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: cfg.OCRTimeout,
		},
	}, nil
}

func (c *ocrClient) RecognizeImage(ctx context.Context, filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	part, err := writer.CreateFormFile("file", filepath.Base(filePath))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(part, file); err != nil {
		return "", err
	}
	if err := writer.WriteField("tool_type", c.cfg.OCRToolType); err != nil {
		return "", err
	}
	if err := writer.WriteField("language_type", c.cfg.OCRLanguage); err != nil {
		return "", err
	}
	if err := writer.WriteField("probability", fmt.Sprintf("%t", c.cfg.OCRProbability)); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.OCREndpoint, &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.OCRToken())
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("OCR request failed status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
	}

	var response ocrResponse
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal OCR response: %w", err)
	}
	if response.Message != "" && !strings.EqualFold(response.Message, "success") && response.WordsResultNum == 0 {
		return "", fmt.Errorf("OCR request failed: %s", response.Message)
	}

	lines := make([]string, 0, len(response.WordsResult))
	for _, item := range response.WordsResult {
		if text := strings.TrimSpace(item.Words); text != "" {
			lines = append(lines, text)
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n")), nil
}
