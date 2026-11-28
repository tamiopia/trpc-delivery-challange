package pipeline

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"the-lions-share/internal/domain"
)

// RunTiming calculates the film cut from measured narration durations and saves outputs/timing_<lang>.json.
func RunTiming(sb *domain.Storyboard, lang, outDir string) (*domain.Timeline, error) {
	if lang == "" {
		lang = sb.Shots[0].Narration.Lang
	}
	if outDir == "" {
		outDir = "outputs"
	}

	summaryPath := filepath.Join(outDir, "narration", lang, "durations.json")
	data, err := os.ReadFile(summaryPath)
	if err != nil {
		return nil, &domain.TimingError{Message: fmt.Sprintf("no narration for '%s' yet; run the narration stage first", lang)}
	}

	var durations map[string]float64
	if err := json.Unmarshal(data, &durations); err != nil {
		return nil, &domain.TimingError{Message: fmt.Sprintf("invalid durations.json: %v", err)}
	}

	timeline, err := domain.BuildTiming(sb, durations, 0, 0)
	if err != nil {
		return nil, err
	}

	if err := domain.CheckTotal(timeline, 0, 0); err != nil {
		return nil, err
	}

	outPath := filepath.Join(outDir, fmt.Sprintf("timing_%s.json", lang))
	timelineData, err := json.MarshalIndent(timeline, "", "  ")
	if err != nil {
		return nil, err
	}

	if err := os.WriteFile(outPath, append(timelineData, '\n'), 0644); err != nil {
		return nil, err
	}

	fmt.Printf("  timing [%s]: %.1f s total (voice tempo %g)\n", lang, timeline.Total, timeline.Tempo)
	return timeline, nil
}
