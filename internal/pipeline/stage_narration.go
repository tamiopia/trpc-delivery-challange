package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"the-lions-share/internal/clients/edgetts"
	"the-lions-share/internal/clients/gemini"
	"the-lions-share/internal/clients/hasab"
	"the-lions-share/internal/config"
	"the-lions-share/internal/domain"
	"the-lions-share/internal/media"
	"the-lions-share/internal/storage"
)

const (
	NarrationStage   = "narration"
	NarrationVersion = "2"
	MinAudioSeconds  = 0.5
	SilenceRMS       = 50.0
	BatchMinShots    = 3
	Separator        = "\n\n<long pause>\n\n"
	PaceTolerance    = 1.3
)

type SynthFunc func(ctx context.Context, text, voice, style string) ([]byte, error)

func textForShot(shot domain.Shot, lang string) (string, error) {
	if lang == shot.Narration.Lang {
		return shot.Narration.Text, nil
	}
	if lang == "en" {
		return shot.Narration.SourceEN, nil
	}
	return "", fmt.Errorf("%s has no narration in '%s' (it has '%s' and 'en')", shot.ID, lang, shot.Narration.Lang)
}

func checkAudioQuality(data []byte) error {
	seconds, rms, err := media.InspectWAV(data)
	if err != nil {
		return &domain.RetryableError{Message: fmt.Sprintf("invalid WAV output: %v", err)}
	}
	if seconds < MinAudioSeconds {
		return &domain.RetryableError{Message: fmt.Sprintf("audio only %.2f s long", seconds)}
	}
	if rms < SilenceRMS {
		return &domain.RetryableError{Message: fmt.Sprintf("audio is silent (RMS %.1f)", rms)}
	}
	return nil
}

func checkPace(clips [][]byte, texts []string) error {
	paces := make([]float64, len(clips))
	for i, clip := range clips {
		sec, _, err := media.InspectWAV(clip)
		if err != nil {
			return err
		}
		charCount := len([]rune(texts[i]))
		if charCount < 1 {
			charCount = 1
		}
		paces[i] = sec / float64(charCount)
	}

	sortedPaces := make([]float64, len(paces))
	copy(sortedPaces, paces)
	sort.Float64s(sortedPaces)
	median := sortedPaces[len(sortedPaces)/2]

	for i, pace := range paces {
		if pace < median/PaceTolerance || pace > median*PaceTolerance {
			return &domain.RetryableError{
				Message: fmt.Sprintf("split looks misaligned at line %d (pace %.3f vs median %.3f s/char)", i+1, pace, median),
			}
		}
	}
	return nil
}

// RunNarration produces or loads narration audio for all shots.
func RunNarration(
	ctx context.Context,
	sb *domain.Storyboard,
	lang, onlyShot string,
	force, batch, waitForQuota bool,
	outDir, logPath string,
	synthOverride SynthFunc,
) (map[string]float64, error) {
	if lang == "" {
		lang = sb.Shots[0].Narration.Lang
	}
	if outDir == "" {
		outDir = filepath.Join("outputs", "narration")
	}
	langFolder := filepath.Join(outDir, lang)
	if err := os.MkdirAll(langFolder, 0755); err != nil {
		return nil, err
	}

	voice := sb.NarrationVoice.Voice
	style := sb.NarrationVoice.StyleInstruction
	useHasab := config.HasEnv("HASAB_API_KEY") || strings.HasPrefix(voice, "hasab:")
	useGemini := !useHasab && (synthOverride != nil || config.HasEnv("GEMINI_API_KEY"))
	provider := "edge-tts"
	if useHasab {
		provider = "hasab"
	} else if useGemini {
		provider = "gemini"
	}

	geminiClient := gemini.NewClient()
	geminiModels := []string{gemini.DefaultTTSModel, gemini.FallbackTTS}

	durations := make(map[string]float64)

	type taskItem struct {
		ID     string
		Text   string
		Key    string
		Output string
	}
	var todo []taskItem

	for _, shot := range sb.Shots {
		if onlyShot != "" && shot.ID != onlyShot {
			continue
		}
		text, err := textForShot(shot, lang)
		if err != nil {
			return nil, err
		}

		key, err := storage.CacheKey(NarrationStage, NarrationVersion, map[string]any{
			"text":              text,
			"lang":              lang,
			"voice":             voice,
			"style_instruction": style,
		}, nil)
		if err != nil {
			return nil, err
		}

		outPath := filepath.Join(langFolder, fmt.Sprintf("%s.wav", shot.ID))
		if !force && storage.IsCached(outPath, key) {
			data, err := os.ReadFile(outPath)
			if err == nil {
				sec, _, _ := media.InspectWAV(data)
				durations[shot.ID] = sec
				fmt.Printf("  narration %s [%s]: cache hit\n", shot.ID, lang)
				continue
			}
		}
		todo = append(todo, taskItem{ID: shot.ID, Text: text, Key: key, Output: outPath})
	}

	if len(todo) == 0 {
		return durations, nil
	}

	saveShot := func(item taskItem, data []byte, model, mode string) error {
		if err := checkAudioQuality(data); err != nil {
			return err
		}
		sec, _, _ := media.InspectWAV(data)
		secRounded := math.Round(sec*1000) / 1000
		meta := map[string]any{
			"shot":    item.ID,
			"lang":    lang,
			"seconds": secRounded,
			"model":   model,
			"mode":    mode,
		}
		if err := storage.WriteOutput(item.Output, data, item.Key, meta); err != nil {
			return err
		}
		durations[item.ID] = sec
		fmt.Printf("  narration %s [%s]: %s take, %.2f s (%s)\n", item.ID, lang, mode, sec, model)
		return nil
	}

	// Batch mode (one-take)
	if useGemini && batch && len(todo) >= BatchMinShots && synthOverride == nil {
		texts := make([]string, len(todo))
		weights := make([]float64, len(todo))
		for i, t := range todo {
			texts[i] = t.Text
			weights[i] = float64(len([]rune(t.Text)))
		}
		joined := strings.Join(texts, Separator)

		var clips [][]byte
		var chosenModel string
		for _, m := range geminiModels {
			res, err := CallWithRetry(
				ctx,
				func() ([][]byte, error) {
					audioData, err := geminiClient.Synthesize(ctx, joined, m, voice, style)
					if err != nil {
						return nil, err
					}
					splitClips, err := media.SplitTake(audioData, len(todo), weights)
					if err != nil {
						return nil, &domain.RetryableError{Message: fmt.Sprintf("split failed: %v", err)}
					}
					if err := checkPace(splitClips, texts); err != nil {
						return nil, err
					}
					return splitClips, nil
				},
				NarrationStage, provider, m,
				map[string]any{"voice": voice, "shots": len(todo), "batch": true},
				"", nil, 3, 0, logPath, nil,
			)
			if err == nil {
				clips = res
				chosenModel = m
				break
			}
		}

		if len(clips) == len(todo) {
			for i, item := range todo {
				_ = saveShot(item, clips[i], chosenModel, "batch")
			}
			todo = nil
		}
	}

	// Individual shot takes
	for _, item := range todo {
		var audioData []byte
		var chosenModel string
		var lastErr error

		if synthOverride != nil {
			data, err := synthOverride(ctx, item.Text, voice, style)
			if err != nil {
				return nil, err
			}
			audioData = data
			chosenModel = "custom"
		} else if useHasab {
			hasabClient := hasab.NewClient("")
			speaker := voice
			if strings.HasPrefix(speaker, "hasab:") {
				speaker = strings.TrimPrefix(speaker, "hasab:")
			}
			if speaker == "" || strings.Contains(speaker, "Neural") {
				speaker = "Yared"
			}
			data, err := CallWithRetry(
				ctx,
				func() ([]byte, error) {
					data, err := hasabClient.Synthesize(ctx, item.Text, speaker)
					if err != nil {
						return nil, err
					}
					if err := checkAudioQuality(data); err != nil {
						return nil, err
					}
					return data, nil
				},
				NarrationStage, provider, fmt.Sprintf("hasab-%s", speaker),
				map[string]any{"speaker": speaker, "text": item.Text},
				item.ID, nil, 3, 0, logPath, nil,
			)
			if err != nil {
				return nil, err
			}
			audioData = data
			chosenModel = fmt.Sprintf("hasab-%s", speaker)
		} else if useGemini {
			for _, m := range geminiModels {
				data, err := CallWithRetry(
					ctx,
					func() ([]byte, error) {
						data, err := geminiClient.Synthesize(ctx, item.Text, m, voice, style)
						if err != nil {
							return nil, err
						}
						if err := checkAudioQuality(data); err != nil {
							return nil, err
						}
						return data, nil
					},
					NarrationStage, provider, m,
					map[string]any{"voice": voice, "text": item.Text},
					item.ID, nil, 3, 0, logPath, nil,
				)
				if err == nil {
					audioData = data
					chosenModel = m
					break
				}
				lastErr = err
			}
		} else {
			// Edge Neural TTS keyless
			data, err := CallWithRetry(
				ctx,
				func() ([]byte, error) {
					data, err := edgetts.Synthesize(ctx, item.Text, voice)
					if err != nil {
						return nil, err
					}
					if err := checkAudioQuality(data); err != nil {
						return nil, err
					}
					return data, nil
				},
				NarrationStage, provider, voice,
				map[string]any{"voice": voice, "text": item.Text},
				item.ID, nil, 3, 0, logPath, nil,
			)
			if err != nil {
				lastErr = err
			} else {
				audioData = data
				chosenModel = voice
			}
		}

		if audioData == nil {
			return nil, fmt.Errorf("narration %s: failed to synthesize audio: %w", item.ID, lastErr)
		}

		if err := saveShot(item, audioData, chosenModel, "individual"); err != nil {
			return nil, err
		}
	}

	// Save durations.json summary
	summaryPath := filepath.Join(langFolder, "durations.json")
	durData, err := json.MarshalIndent(durations, "", "  ")
	if err == nil {
		_ = os.WriteFile(summaryPath, append(durData, '\n'), 0644)
	}

	return durations, nil
}
