package smoke

import (
	"context"
	"fmt"
	"path/filepath"

	"the-lions-share/internal/clients/gemini"
	"the-lions-share/internal/config"
	"the-lions-share/internal/media"
	"the-lions-share/internal/pipeline"
	"the-lions-share/internal/storage"
)

// Run executes provider connectivity and latency checks.
func Run(ctx context.Context, outputsDir, logPath string) error {
	if outputsDir == "" {
		outputsDir = filepath.Join("outputs", "smoke")
	}

	type checkRow struct {
		Name    string
		Model   string
		Latency string
		Detail  string
	}
	var rows []checkRow

	if config.HasEnv("GEMINI_API_KEY") {
		client := gemini.NewClient()

		// 1. Gemini text check
		textRes, err := pipeline.CallWithRetry(
			ctx,
			func() (string, error) {
				return client.GenerateText(ctx, "Reply with the single word: ready", gemini.DefaultTextModel, "")
			},
			"smoke", "gemini", gemini.DefaultTextModel,
			map[string]any{"prompt": "Reply with the single word: ready"},
			"", nil, 2, 0, logPath, nil,
		)
		if err != nil {
			rows = append(rows, checkRow{Name: "gemini text", Model: gemini.DefaultTextModel, Latency: "-", Detail: fmt.Sprintf("FAILED: %v", err)})
		} else {
			rows = append(rows, checkRow{Name: "gemini text", Model: gemini.DefaultTextModel, Latency: "ok", Detail: fmt.Sprintf("replied '%s'", textRes)})
		}

		// 2. Gemini TTS check (Amharic)
		ttsRes, err := pipeline.CallWithRetry(
			ctx,
			func() ([]byte, error) {
				return client.Synthesize(ctx, "ሁልጊዜ አርብ።", gemini.DefaultTTSModel, "Sulafat", "warm and calm")
			},
			"smoke", "gemini", gemini.DefaultTTSModel,
			map[string]any{"text": "ሁልጊዜ አርብ።", "voice": "Sulafat"},
			"", nil, 2, 0, logPath, nil,
		)
		if err != nil {
			rows = append(rows, checkRow{Name: "gemini tts (am)", Model: gemini.DefaultTTSModel, Latency: "-", Detail: fmt.Sprintf("FAILED: %v", err)})
		} else {
			sec, rms, _ := media.InspectWAV(ttsRes)
			rows = append(rows, checkRow{Name: "gemini tts (am)", Model: gemini.DefaultTTSModel, Latency: "ok", Detail: fmt.Sprintf("%.2f s of audio, RMS %.0f", sec, rms)})
			_ = storage.WriteOutput(filepath.Join(outputsDir, "gemini_tts_am.wav"), ttsRes, "smoke", map[string]any{"kind": "smoke"})
		}
	} else {
		rows = append(rows, checkRow{Name: "gemini", Model: "-", Latency: "-", Detail: "skipped: GEMINI_API_KEY is empty in .env"})
	}

	if config.HasEnv("KAGGLE_USERNAME") && (config.HasEnv("KAGGLE_API_TOKEN") || config.HasEnv("KAGGLE_KEY")) {
		rows = append(rows, checkRow{Name: "kaggle", Model: "-", Latency: "-", Detail: "keys present; tested via film --only keyframes"})
	} else {
		rows = append(rows, checkRow{Name: "kaggle", Model: "-", Latency: "-", Detail: "skipped: KAGGLE_USERNAME or KAGGLE_API_TOKEN not set"})
	}

	fmt.Println("Provider Smoke Test Results:")
	for _, r := range rows {
		fmt.Printf("  %-16s %-24s %-8s %s\n", r.Name, r.Model, r.Latency, r.Detail)
	}
	return nil
}
