package hasab

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"the-lions-share/internal/config"
	"the-lions-share/internal/domain"
	"the-lions-share/internal/media"
)

const (
	DefaultBaseURL = "https://api.hasab.ai/api/v1"
	DefaultSpeaker = "Yared"
)

type Client struct {
	BaseURL    string
	APIKey     string
	HTTPClient *http.Client
}

func NewClient(apiKey string) *Client {
	if apiKey == "" {
		apiKey = config.GetEnv("HASAB_API_KEY", "")
	}
	return &Client{
		BaseURL: DefaultBaseURL,
		APIKey:  apiKey,
		HTTPClient: &http.Client{
			Timeout: 45 * time.Second,
		},
	}
}

type synthRequest struct {
	Text        string `json:"text"`
	Language    string `json:"language"`
	SpeakerName string `json:"speaker_name"`
}

// Synthesize sends text to Hasab AI's Amharic TTS API and returns canonical 24kHz mono 16-bit WAV audio.
func (c *Client) Synthesize(ctx context.Context, text, speaker string) ([]byte, error) {
	if c.APIKey == "" {
		return nil, &domain.ConfigError{Message: "HASAB_API_KEY is not set"}
	}
	if speaker == "" {
		speaker = DefaultSpeaker
	}
	// Strip "hasab:" prefix if present
	speaker = strings.TrimPrefix(speaker, "hasab:")

	reqBody := synthRequest{
		Text:        strings.TrimSpace(text),
		Language:    "amh",
		SpeakerName: speaker,
	}

	payload, err := json.Marshal(reqBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	url := fmt.Sprintf("%s/tts/synthesize", c.BaseURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.APIKey))
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, &domain.ProviderError{Message: fmt.Sprintf("hasab API request failed: %v", err), Cause: err}
	}
	defer resp.Body.Close()

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, &domain.ProviderError{
			Message: fmt.Sprintf("hasab API returned status %d: %s", resp.StatusCode, string(bodyBytes)),
		}
	}

	// Hasab returns 16kHz mono WAV. Convert to canonical 24kHz mono 16-bit WAV for pipeline consistency.
	tmpDir, err := os.MkdirTemp("", "hasab_tts_*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	rawWav := filepath.Join(tmpDir, "raw.wav")
	outWav := filepath.Join(tmpDir, "out.wav")
	if err := os.WriteFile(rawWav, bodyBytes, 0644); err != nil {
		return nil, err
	}

	args := []string{
		"-i", rawWav,
		"-ar", "24000",
		"-ac", "1",
		"-c:a", "pcm_s16le",
		outWav,
	}

	if _, err := media.RunFFmpeg(ctx, args, false, ""); err != nil {
		return nil, fmt.Errorf("failed to resample hasab audio: %w", err)
	}

	return os.ReadFile(outWav)
}
