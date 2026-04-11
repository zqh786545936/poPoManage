package ai

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

type TTSRequest struct {
	Text       string
	OutputPath string
	VoiceName  string
}

type TTSResult struct {
	VoiceName string
	Format    string
}

type TTSClient interface {
	Synthesize(ctx context.Context, request TTSRequest) (TTSResult, error)
	Provider() string
}

type ttsClient struct {
	cfg RuntimeConfig
}

func NewTTSClientFromEnv() (TTSClient, error) {
	return NewTTSClient(LoadRuntimeConfig())
}

func NewTTSClient(cfg RuntimeConfig) (TTSClient, error) {
	if err := cfg.ValidateTTS(); err != nil {
		return nil, err
	}
	switch cfg.TTSProvider {
	case TTSProviderWindows:
		return &ttsClient{cfg: cfg}, nil
	default:
		return nil, fmt.Errorf("unsupported TTS provider: %s", cfg.TTSProvider)
	}
}

func (c *ttsClient) Provider() string {
	return c.cfg.TTSProvider
}

func (c *ttsClient) Synthesize(ctx context.Context, request TTSRequest) (TTSResult, error) {
	switch c.cfg.TTSProvider {
	case TTSProviderWindows:
		return c.synthesizeWindows(ctx, request)
	default:
		return TTSResult{}, fmt.Errorf("unsupported TTS provider: %s", c.cfg.TTSProvider)
	}
}

func (c *ttsClient) synthesizeWindows(ctx context.Context, request TTSRequest) (TTSResult, error) {
	text := strings.TrimSpace(request.Text)
	outputPath := strings.TrimSpace(request.OutputPath)
	if text == "" {
		return TTSResult{}, fmt.Errorf("tts text is empty")
	}
	if outputPath == "" {
		return TTSResult{}, fmt.Errorf("tts output path is empty")
	}

	voiceName := strings.TrimSpace(request.VoiceName)
	if voiceName == "" {
		voiceName = strings.TrimSpace(c.cfg.TTSVoice)
	}

	command := buildWindowsTTSCommand(text, outputPath, voiceName, c.cfg.TTSRate)
	cmd := exec.CommandContext(ctx, "powershell", "-NoProfile", "-NonInteractive", "-Command", command)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return TTSResult{}, fmt.Errorf("windows tts failed: %w output=%s", err, strings.TrimSpace(string(output)))
	}

	selectedVoice := strings.TrimSpace(string(output))
	return TTSResult{
		VoiceName: selectedVoice,
		Format:    "wav",
	}, nil
}

func buildWindowsTTSCommand(text string, outputPath string, voiceName string, rate int) string {
	textLiteral := escapePowerShellSingleQuoted(text)
	pathLiteral := escapePowerShellSingleQuoted(outputPath)
	voiceLiteral := escapePowerShellSingleQuoted(voiceName)

	return fmt.Sprintf(`
Add-Type -AssemblyName System.Speech
$synth = New-Object System.Speech.Synthesis.SpeechSynthesizer
$selectedVoice = ''
$preferredVoice = '%s'
if ($preferredVoice -ne '') {
  try {
    $synth.SelectVoice($preferredVoice)
    $selectedVoice = $preferredVoice
  } catch {
  }
}
if ($selectedVoice -eq '') {
  $englishVoice = $synth.GetInstalledVoices() |
    ForEach-Object { $_.VoiceInfo } |
    Where-Object { $_.Culture.Name -like 'en-*' } |
    Select-Object -First 1
  if ($englishVoice) {
    $synth.SelectVoice($englishVoice.Name)
    $selectedVoice = $englishVoice.Name
  }
}
$synth.Rate = %d
$synth.SetOutputToWaveFile('%s')
$synth.Speak('%s')
$synth.Dispose()
Write-Output $selectedVoice
`, voiceLiteral, rate, pathLiteral, textLiteral)
}

func escapePowerShellSingleQuoted(value string) string {
	return strings.ReplaceAll(value, "'", "''")
}
