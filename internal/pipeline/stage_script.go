package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"the-lions-share/internal/clients/gemini"
	"the-lions-share/internal/config"
	"the-lions-share/internal/domain"
	"the-lions-share/internal/storage"
)

const (
	ScriptSystem = "You are an Ethiopian voice-over writer. Translate the English narration line into natural, " +
		"warm, spoken Amharic for a storyteller reading aloud. Use everyday words and short sentences, " +
		"write personal names in Ge'ez script, keep quoted speech as quoted speech, and keep " +
		"the meaning and length close to the English. Reply with the Amharic line only, in Ge'ez script."
)

// RunScript drafts Amharic narration proposals for all shots using Gemini.
func RunScript(ctx context.Context, sb *domain.Storyboard, force bool, outDir, logPath string) (string, error) {
	if outDir == "" {
		outDir = filepath.Join("outputs", "script")
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return "", err
	}

	client := gemini.NewClient()
	models := []string{gemini.DefaultTextModel, gemini.FallbackText}

	type row struct {
		Shot       string `json:"shot"`
		SourceEN   string `json:"source_en"`
		ProposedAM string `json:"proposed_am"`
		Model      string `json:"model"`
	}
	var rows []row

	for _, shot := range sb.Shots {
		source := shot.Narration.SourceEN
		key, err := storage.CacheKey("script", "3", map[string]any{"source_en": source, "system": ScriptSystem}, nil)
		if err != nil {
			return "", err
		}

		outPath := filepath.Join(outDir, fmt.Sprintf("%s.am.json", shot.ID))
		if !force && storage.IsCached(outPath, key) {
			fmt.Printf("  script %s: cache hit\n", shot.ID)
		} else {
			var proposed string
			var chosenModel string
			var lastErr error

			for _, m := range models {
				proposed, err = CallWithRetry(
					ctx,
					func() (string, error) {
						return client.GenerateText(ctx, source, m, ScriptSystem)
					},
					"script", "gemini", m,
					map[string]any{"source_en": source},
					shot.ID, nil, 3, 0, logPath,
					map[string]any{"output": config.RelPath(".", outPath), "cost_usd": 0.0},
				)
				if err == nil {
					chosenModel = m
					break
				}
				lastErr = err
				fmt.Printf("  script %s: %s unavailable, trying the next model\n", shot.ID, m)
			}
			if chosenModel == "" {
				return "", fmt.Errorf("script %s: every text model failed: %w", shot.ID, lastErr)
			}

			rec := row{Shot: shot.ID, SourceEN: source, ProposedAM: proposed, Model: chosenModel}
			recBytes, _ := json.MarshalIndent(rec, "", "  ")
			if err := storage.WriteOutput(outPath, append(recBytes, '\n'), key, map[string]any{"model": chosenModel}); err != nil {
				return "", err
			}
			fmt.Printf("  script %s: drafted by %s\n", shot.ID, chosenModel)
		}

		data, err := os.ReadFile(outPath)
		if err != nil {
			return "", err
		}
		var r row
		if err := json.Unmarshal(data, &r); err == nil {
			rows = append(rows, r)
		}
	}

	proposalPath := filepath.Join(outDir, "proposal.md")
	var doc strings.Builder
	doc.WriteString("# Amharic narration proposal\n\nDrafted by Gemini. Not used until the author approves or edits each line.\n\n")
	for _, r := range rows {
		doc.WriteString(fmt.Sprintf("## %s\n\nEnglish: %s\n\nአማርኛ: %s\n\n", r.Shot, r.SourceEN, r.ProposedAM))
	}

	if err := os.WriteFile(proposalPath, []byte(doc.String()), 0644); err != nil {
		return "", err
	}
	return proposalPath, nil
}
