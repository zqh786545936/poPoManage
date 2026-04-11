package ai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

type CompletionOptions struct {
	Temperature float64
}

type LLMClient interface {
	Complete(ctx context.Context, prompt string, options CompletionOptions) (string, error)
	Provider() string
	Model() string
}

type llmClient struct {
	cfg        RuntimeConfig
	httpClient *http.Client
}

type chatCompletionResponse struct {
	Choices []struct {
		Message struct {
			Content any `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Error any `json:"error,omitempty"`
}

func NewLLMClientFromEnv() (LLMClient, error) {
	return NewLLMClient(LoadRuntimeConfig())
}

func NewLLMClient(cfg RuntimeConfig) (LLMClient, error) {
	if err := cfg.ValidateLLM(); err != nil {
		return nil, err
	}
	return &llmClient{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: cfg.LLMTimeout,
		},
	}, nil
}

func (c *llmClient) Provider() string {
	return c.cfg.LLMProvider
}

func (c *llmClient) Model() string {
	return c.cfg.LLMModel
}

func (c *llmClient) Complete(ctx context.Context, prompt string, options CompletionOptions) (string, error) {
	switch c.cfg.LLMProvider {
	case ProviderDoubao:
		return c.completeDoubao(ctx, prompt, options)
	case ProviderGLM:
		return c.completeGLM(ctx, prompt, options)
	default:
		return "", fmt.Errorf("unsupported LLM provider: %s", c.cfg.LLMProvider)
	}
}

func BuildCompletionRequestPayload(provider string, model string, prompt string, options CompletionOptions) map[string]any {
	switch provider {
	case ProviderDoubao:
		return map[string]any{
			"model":       model,
			"temperature": options.Temperature,
			"messages": []map[string]any{
				{
					"role": "user",
					"content": []map[string]string{
						{
							"type": "text",
							"text": prompt,
						},
					},
				},
			},
		}
	case ProviderGLM:
		return map[string]any{
			"model":       model,
			"temperature": options.Temperature,
			"messages": []map[string]string{
				{
					"role":    "user",
					"content": prompt,
				},
			},
		}
	default:
		return map[string]any{
			"model":       model,
			"temperature": options.Temperature,
			"prompt":      prompt,
		}
	}
}

func (c *llmClient) completeDoubao(ctx context.Context, prompt string, options CompletionOptions) (string, error) {
	requestBody := BuildCompletionRequestPayload(c.cfg.LLMProvider, c.cfg.LLMModel, prompt, options)
	return c.doCompletionRequest(ctx, c.cfg.DoubaoEndpoint, c.cfg.DoubaoAPIKey, requestBody)
}

func (c *llmClient) completeGLM(ctx context.Context, prompt string, options CompletionOptions) (string, error) {
	requestBody := BuildCompletionRequestPayload(c.cfg.LLMProvider, c.cfg.LLMModel, prompt, options)
	return c.doCompletionRequest(ctx, c.cfg.GLMEndpoint, c.cfg.GLMToken(), requestBody)
}

func (c *llmClient) doCompletionRequest(ctx context.Context, endpoint string, token string, requestBody map[string]any) (string, error) {
	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewBuffer(jsonBody))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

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
		return "", fmt.Errorf("LLM request failed status=%d body=%s", resp.StatusCode, strings.TrimSpace(string(bodyBytes)))
	}

	var response chatCompletionResponse
	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return "", fmt.Errorf("failed to unmarshal completion response: %w", err)
	}
	if len(response.Choices) == 0 {
		return "", fmt.Errorf("no choices returned from %s", c.cfg.LLMProvider)
	}

	content := strings.TrimSpace(extractMessageContent(response.Choices[0].Message.Content))
	if content == "" {
		return "", fmt.Errorf("empty content returned from %s", c.cfg.LLMProvider)
	}
	return content, nil
}

func extractMessageContent(content any) string {
	switch value := content.(type) {
	case string:
		return value
	case []any:
		parts := make([]string, 0, len(value))
		for _, item := range value {
			switch typed := item.(type) {
			case string:
				if trimmed := strings.TrimSpace(typed); trimmed != "" {
					parts = append(parts, trimmed)
				}
			case map[string]any:
				if text, ok := typed["text"].(string); ok && strings.TrimSpace(text) != "" {
					parts = append(parts, strings.TrimSpace(text))
				}
			}
		}
		return strings.Join(parts, "\n")
	default:
		return ""
	}
}
