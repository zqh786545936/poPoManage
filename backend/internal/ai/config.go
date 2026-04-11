package ai

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	ProviderDoubao = "doubao"
	ProviderGLM    = "glm"

	OCRProviderBigModel = "bigmodel"
	OCRProviderLocal    = "local"
	TTSProviderWindows  = "windows_sapi"
	TTSProviderDisabled = "disabled"

	defaultLLMProvider    = ProviderDoubao
	defaultDoubaoModel    = "doubao-seed-2-0-pro-260215"
	defaultDoubaoEndpoint = "https://ark.cn-beijing.volces.com/api/v3/chat/completions"
	defaultGLMModel       = "glm-4.7"
	defaultGLMEndpoint    = "https://open.bigmodel.cn/api/paas/v4/chat/completions"
	defaultOCRProvider    = OCRProviderBigModel
	defaultOCREndpoint    = "https://open.bigmodel.cn/api/paas/v4/files/ocr"
	defaultOCRToolType    = "hand_write"
	defaultOCRLanguage    = "CHN_ENG"
	defaultTTSVoice       = ""
)

type RuntimeConfig struct {
	LLMProvider string
	LLMModel    string
	LLMTimeout  time.Duration

	DoubaoAPIKey   string
	DoubaoEndpoint string

	BigModelAPIKey string
	GLMAPIKey      string
	GLMEndpoint    string

	OCRProvider    string
	OCRAPIKey      string
	OCREndpoint    string
	OCRToolType    string
	OCRLanguage    string
	OCRProbability bool
	OCRTimeout     time.Duration

	TTSProvider string
	TTSVoice    string
	TTSRate     int
	TTSTimeout  time.Duration
}

func LoadRuntimeConfig() RuntimeConfig {
	cfg := RuntimeConfig{
		LLMProvider:    normalizeProvider(envOrDefault("LLM_PROVIDER", defaultLLMProvider)),
		DoubaoAPIKey:   strings.TrimSpace(os.Getenv("DOUBAO_API_KEY")),
		DoubaoEndpoint: envOrDefault("DOUBAO_API_URL", defaultDoubaoEndpoint),
		BigModelAPIKey: strings.TrimSpace(os.Getenv("BIGMODEL_API_KEY")),
		GLMAPIKey:      strings.TrimSpace(os.Getenv("GLM_API_KEY")),
		GLMEndpoint:    envOrDefault("GLM_API_URL", defaultGLMEndpoint),
		OCRProvider:    normalizeOCRProvider(envOrDefault("OCR_PROVIDER", defaultOCRProvider)),
		OCRAPIKey:      strings.TrimSpace(os.Getenv("OCR_API_KEY")),
		OCREndpoint:    envOrDefault("OCR_API_URL", defaultOCREndpoint),
		OCRToolType:    envOrDefault("OCR_TOOL_TYPE", defaultOCRToolType),
		OCRLanguage:    envOrDefault("OCR_LANGUAGE_TYPE", defaultOCRLanguage),
		OCRProbability: envBool("OCR_PROBABILITY", true),
		LLMTimeout:     envDurationSeconds("LLM_TIMEOUT_SECONDS", 180),
		OCRTimeout:     envDurationSeconds("OCR_TIMEOUT_SECONDS", 120),
		TTSProvider:    normalizeTTSProvider(envOrDefault("TTS_PROVIDER", defaultTTSProvider())),
		TTSVoice:       envOrDefault("TTS_VOICE_NAME", defaultTTSVoice),
		TTSRate:        envInt("TTS_RATE", 0),
		TTSTimeout:     envDurationSeconds("TTS_TIMEOUT_SECONDS", 60),
	}

	switch cfg.LLMProvider {
	case ProviderDoubao:
		cfg.LLMModel = envOrDefault("LLM_MODEL", envOrDefault("DOUBAO_MODEL", defaultDoubaoModel))
	case ProviderGLM:
		cfg.LLMModel = envOrDefault("LLM_MODEL", envOrDefault("GLM_MODEL", defaultGLMModel))
	default:
		cfg.LLMProvider = defaultLLMProvider
		cfg.LLMModel = envOrDefault("LLM_MODEL", envOrDefault("GLM_MODEL", defaultGLMModel))
	}

	return cfg
}

func (c RuntimeConfig) Summary() string {
	return fmt.Sprintf(
		"llm_provider=%s llm_model=%s ocr_provider=%s tts_provider=%s",
		c.LLMProvider,
		c.LLMModel,
		c.OCRProvider,
		c.TTSProvider,
	)
}

func (c RuntimeConfig) ValidateLLM() error {
	switch c.LLMProvider {
	case ProviderDoubao:
		if c.DoubaoAPIKey == "" {
			return fmt.Errorf("DOUBAO_API_KEY is not set for provider %s", c.LLMProvider)
		}
	case ProviderGLM:
		if c.GLMToken() == "" {
			return fmt.Errorf("BIGMODEL_API_KEY or GLM_API_KEY is not set for provider %s", c.LLMProvider)
		}
	default:
		return fmt.Errorf("unsupported LLM_PROVIDER: %s", c.LLMProvider)
	}
	return nil
}

func (c RuntimeConfig) ValidateOCR() error {
	switch c.OCRProvider {
	case OCRProviderBigModel:
		if c.OCRToken() == "" {
			return fmt.Errorf("BIGMODEL_API_KEY or OCR_API_KEY is not set for OCR provider %s", c.OCRProvider)
		}
	case OCRProviderLocal:
		return nil
	default:
		return fmt.Errorf("unsupported OCR_PROVIDER: %s", c.OCRProvider)
	}
	return nil
}

func (c RuntimeConfig) ValidateTTS() error {
	switch c.TTSProvider {
	case TTSProviderDisabled:
		return fmt.Errorf("TTS provider is disabled")
	case TTSProviderWindows:
		if runtime.GOOS != "windows" {
			return fmt.Errorf("TTS provider %s requires Windows", c.TTSProvider)
		}
	default:
		return fmt.Errorf("unsupported TTS_PROVIDER: %s", c.TTSProvider)
	}
	return nil
}

func (c RuntimeConfig) GLMToken() string {
	if strings.TrimSpace(c.GLMAPIKey) != "" {
		return strings.TrimSpace(c.GLMAPIKey)
	}
	return strings.TrimSpace(c.BigModelAPIKey)
}

func (c RuntimeConfig) OCRToken() string {
	if strings.TrimSpace(c.OCRAPIKey) != "" {
		return strings.TrimSpace(c.OCRAPIKey)
	}
	return strings.TrimSpace(c.BigModelAPIKey)
}

func envOrDefault(key string, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func envBool(key string, fallback bool) bool {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envInt(key string, fallback int) int {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func envDurationSeconds(key string, fallbackSeconds int) time.Duration {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return time.Duration(fallbackSeconds) * time.Second
	}
	seconds, err := strconv.Atoi(value)
	if err != nil || seconds <= 0 {
		return time.Duration(fallbackSeconds) * time.Second
	}
	return time.Duration(seconds) * time.Second
}

func normalizeProvider(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case ProviderDoubao:
		return ProviderDoubao
	case ProviderGLM:
		return ProviderGLM
	default:
		return defaultLLMProvider
	}
}

func normalizeOCRProvider(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case OCRProviderBigModel:
		return OCRProviderBigModel
	case OCRProviderLocal:
		return OCRProviderLocal
	default:
		return defaultOCRProvider
	}
}

func defaultTTSProvider() string {
	if runtime.GOOS == "windows" {
		return TTSProviderWindows
	}
	return TTSProviderDisabled
}

func normalizeTTSProvider(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "", TTSProviderWindows:
		return TTSProviderWindows
	case TTSProviderDisabled:
		return TTSProviderDisabled
	default:
		return defaultTTSProvider()
	}
}
