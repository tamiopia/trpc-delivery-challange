package domain

import (
	"fmt"
	"math"
	"strings"
)

const (
	DefaultFPS  = 24
	DefaultLead = 0.35
	DefaultTail = 0.55
	MinTotalSec = 60.0
	MaxTotalSec = 90.0
)

// BuildTiming calculates frame-aligned cut lengths from measured narration audio durations.
func BuildTiming(sb *Storyboard, durations map[string]float64, lead, tail float64) (*Timeline, error) {
	if lead <= 0 {
		lead = DefaultLead
	}
	if tail <= 0 {
		tail = DefaultTail
	}
	tempo := sb.NarrationVoice.Tempo
	if tempo <= 0 {
		tempo = 1.0
	}

	shots := make([]ShotTiming, 0, len(sb.Shots))
	var cursorFrames int64

	for _, shot := range sb.Shots {
		source, ok := durations[shot.ID]
		if !ok {
			return nil, &TimingError{Message: fmt.Sprintf("no measured narration for %s; run the narration stage first", shot.ID)}
		}
		narration := source / tempo
		// Python: math.ceil(round((lead + narration + tail) * FPS, 6))
		rawFrames := (lead + narration + tail) * float64(DefaultFPS)
		rounded := math.Round(rawFrames*1e6) / 1e6
		frames := int64(math.Ceil(rounded))

		start := float64(cursorFrames) / float64(DefaultFPS)
		duration := float64(frames) / float64(DefaultFPS)

		shots = append(shots, ShotTiming{
			ID:                shot.ID,
			Start:             start,
			Duration:          duration,
			NarrationStart:    start + lead,
			NarrationDuration: narration,
			SourceDuration:    source,
		})
		cursorFrames += frames
	}

	endStart := float64(cursorFrames) / float64(DefaultFPS)
	endDuration := sb.EndCard.DurationSeconds
	total := endStart + endDuration

	timeline := &Timeline{
		FPS:     DefaultFPS,
		Tempo:   tempo,
		Shots:   shots,
		EndCard: EndCardTiming{Start: endStart, Duration: endDuration},
		Total:   total,
	}

	return timeline, nil
}

// CheckTotal validates that the timeline total fits within the target runtime envelope.
func CheckTotal(t *Timeline, lo, hi float64) error {
	if lo <= 0 {
		lo = MinTotalSec
	}
	if hi <= 0 {
		hi = MaxTotalSec
	}
	if t.Total >= lo && t.Total <= hi {
		return nil
	}

	var problem string
	if t.Total > hi {
		problem = fmt.Sprintf("%.1f s over the %g s limit", t.Total-hi, hi)
	} else {
		problem = fmt.Sprintf("%.1f s under the %g s minimum", lo-t.Total, lo)
	}

	lines := make([]string, 0, len(t.Shots)+1)
	for _, s := range t.Shots {
		lines = append(lines, fmt.Sprintf("  %s: %.2f s (narration %.2f s)", s.ID, s.Duration, s.NarrationDuration))
	}
	lines = append(lines, fmt.Sprintf("  end card: %.2f s", t.EndCard.Duration))

	return &TimingError{
		Message: fmt.Sprintf("film would run %.1f s, %s:\n%s", t.Total, problem, strings.Join(lines, "\n")),
	}
}
