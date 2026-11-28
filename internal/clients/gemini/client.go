package gemini

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"the-lions-share/internal/config"
	"the-lions-share/internal/domain"
)

const (
	Endpoint         = "https://generativelanguage.googleapis.com/v1beta/interactions"
	DefaultTextModel = "gemini-3.8-flash"
	FallbackText     = "gemini-3.5-flash-lite"
	DefaultTTSModel  = "gemini-3.8-flash-tts"
	FallbackTTS      = "gemini-3.8-flash-lite-tts"
	TimeoutSeconds   = 180
)

var retryRegex = regexp.MustCompile(`retry in (?:(\d+)h)?(?:(\d+)m)?(?:(\d+(?:\.\d+)?)s)?`)

var edgeToGeminiVoice = map[string]string{
	"am-ET-AmehaNeural":  "Fenrir",
	"am-ET-MekdesNeural": "Sulafat",
}

type Client struct {
	HTTPClient *http.Client
}

func NewClient() *Client {
	return &Client{
		HTTPClient: &http.Client{
			Timeout: TimeoutSeconds * time.Second,
		},
	}
}

func parseRetryDelay(msg string) time.Duration {
	match := retryRegex.FindStringSubmatch(msg)
	if len(match) == 0 {
		return 0
	}
	var hours, minutes, seconds float64
	if match[1] != "" {
		hours, _ = strconv.ParseFloat(match[1], 64)
	}
	if match[2] != "" {
		minutes, _ = strconv.ParseFloat(match[2], 64)
	}
	if match[3] != "" {
		seconds, _ = strconv.ParseFloat(match[3], 64)
	}
	totalSec := hours*3600 + minutes*60 + seconds
	return time.Duration(totalSec * float64(time.Second))
}

func raiseForStatus(statusCode int, bodyText string) error {
	if statusCode == 200 {
		return nil
	}
	if statusCode == 429 {
		delay := parseRetryDelay(bodyText)
		if strings.Contains(bodyText, "per day") {
			return &domain.QuotaError{Message: fmt.Sprintf("HTTP 429: %s", bodyText), RetryAfter: delay}
		}
		return &domain.RetryableError{Message: fmt.Sprintf("HTTP 429: %s", bodyText), RetryAfter: delay}
	}
	if statusCode >= 500 {
		return &domain.RetryableError{Message: fmt.Sprintf("HTTP %d: %s", statusCode, bodyText)}
	}
	return &domain.ProviderError{Message: fmt.Sprintf("HTTP %d: %s", statusCode, bodyText)}
}

func (c *Client) post(ctx context.Context, body any) (map[string]any, error) {
	apiKey, err := config.RequireEnv("GEMINI_API_KEY")
	if err != nil {
		return nil, &domain.ConfigError{Message: err.Error()}
	}

	payload, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", Endpoint, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("x-goog-api-key", apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, &domain.RetryableError{Message: fmt.Sprintf("network error: %v", err)}
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, &domain.RetryableError{Message: fmt.Sprintf("read error: %v", err)}
	}

	if err := raiseForStatus(resp.StatusCode, string(respBytes)); err != nil {
		return nil, err
	}

	var result map[string]any
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, &domain.RetryableError{Message: fmt.Sprintf("invalid JSON response: %v", err)}
	}
	return result, nil
}

func lastContent(result map[string]any, kind string) (map[string]any, error) {
	steps, _ := result["steps"].([]any)
	for i := len(steps) - 1; i >= 0; i-- {
		step, ok := steps[i].(map[string]any)
		if !ok || step["type"] != "model_output" {
			continue
		}
		contents, _ := step["content"].([]any)
		for j := len(contents) - 1; j >= 0; j-- {
			content, ok := contents[j].(map[string]any)
			if ok && content["type"] == kind {
				return content, nil
			}
		}
	}
	return nil, &domain.RetryableError{Message: fmt.Sprintf("response contained no %s output", kind)}
}

// GenerateText drafts text using Gemini text generation.
func (c *Client) GenerateText(ctx context.Context, prompt, model, systemInstruction string) (string, error) {
	if model == "" {
		model = config.GetEnv("GEMINI_TEXT_MODEL", DefaultTextModel)
	}
	body := map[string]any{
		"model": model,
		"input": prompt,
		"store": false,
	}
	if systemInstruction != "" {
		body["system_instruction"] = systemInstruction
	}

	resp, err := c.post(ctx, body)
	if err != nil {
		return "", err
	}
	content, err := lastContent(resp, "text")
	if err != nil {
		return "", err
	}
	text, _ := content["text"].(string)
	return strings.TrimSpace(text), nil
}

// Synthesize produces complete 24 kHz mono 16-bit WAV speech audio.
func (c *Client) Synthesize(ctx context.Context, text, model, voice, styleInstruction string) ([]byte, error) {
	if model == "" {
		model = config.GetEnv("GEMINI_TTS_MODEL", DefaultTTSModel)
	}
	if gVoice, ok := edgeToGeminiVoice[voice]; ok {
		voice = gVoice
	}

	annotation := map[string]any{"type": "speech_metadata"}
	if styleInstruction != "" {
		annotation["style"] = styleInstruction
	}

	body := map[string]any{
		"model": model,
		"input": []any{
			map[string]any{
				"type": "user_input",
				"content": []any{
					map[string]any{
						"type":        "text",
						"text":        text,
						"annotations": []any{annotation},
					},
				},
			},
		},
		"response_format": map[string]any{"type": "audio"},
		"generation_config": map[string]any{
			"speech_config": []any{
				map[string]any{"voice": voice},
			},
		},
		"store": false,
	}

	resp, err := c.post(ctx, body)
	if err != nil {
		return nil, err
	}

	content, err := lastContent(resp, "audio")
	if err != nil {
		return nil, err
	}

	dataStr, _ := content["data"].(string)
	audioData, err := base64.StdEncoding.DecodeString(dataStr)
	if err != nil {
		return nil, &domain.RetryableError{Message: fmt.Sprintf("failed to decode base64 audio: %v", err)}
	}
	if !bytes.HasPrefix(audioData, []byte("RIFF")) {
		return nil, &domain.RetryableError{Message: "TTS response was not a WAV file"}
	}
	return audioData, nil
}
