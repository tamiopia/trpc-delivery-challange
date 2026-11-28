package domain_test

import (
	"math"
	"testing"

	"the-lions-share/internal/domain"
)

func storyboardForTiming(n int, endCard float64) *domain.Storyboard {
	shots := make([]domain.Shot, n)
	for i := 0; i < n; i++ {
		shots[i] = domain.Shot{ID: "shot_0" + string(rune('1'+i))}
	}
	return &domain.Storyboard{
		Shots:   shots,
		EndCard: domain.EndCard{DurationSeconds: endCard, Text: "Made with AI"},
	}
}

func durationsForTiming(seconds float64, n int) map[string]float64 {
	d := make(map[string]float64, n)
	for i := 0; i < n; i++ {
		d["shot_0"+string(rune('1'+i))] = seconds
	}
	return d
}

func approxEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestTiming_ContiguousAndFrameAligned(t *testing.T) {
	sb := storyboardForTiming(8, 3.0)
	durations := durationsForTiming(7.013, 8)
	timeline, err := domain.BuildTiming(sb, durations, 0.35, 0.55)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var cursor float64
	for _, shot := range timeline.Shots {
		if !approxEqual(shot.Start, cursor, 1e-6) {
			t.Errorf("shot start %g != expected cursor %g", shot.Start, cursor)
		}
		frames := shot.Duration * float64(domain.DefaultFPS)
		if !approxEqual(frames, math.Round(frames), 1e-6) {
			t.Errorf("shot duration %g not frame aligned", shot.Duration)
		}
		cursor += shot.Duration
	}
	if !approxEqual(timeline.EndCard.Start, cursor, 1e-6) {
		t.Errorf("end card start %g != cursor %g", timeline.EndCard.Start, cursor)
	}
}

func TestTiming_LeadNarrationTailLength(t *testing.T) {
	sb := storyboardForTiming(8, 3.0)
	durations := durationsForTiming(7.013, 8)
	timeline, err := domain.BuildTiming(sb, durations, 0.4, 0.7)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	shot := timeline.Shots[0]
	minExpected := 0.4 + 7.013 + 0.7
	if shot.Duration < minExpected {
		t.Errorf("duration %g < min %g", shot.Duration, minExpected)
	}
	if shot.Duration >= minExpected+1.0/float64(domain.DefaultFPS) {
		t.Errorf("duration %g padded beyond 1 frame", shot.Duration)
	}
}

func TestTiming_TempoScaling(t *testing.T) {
	sb := storyboardForTiming(8, 3.0)
	sb.NarrationVoice.Tempo = 1.1
	durations := durationsForTiming(11.0, 8)
	timeline, err := domain.BuildTiming(sb, durations, 0.35, 0.55)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if timeline.Tempo != 1.1 {
		t.Errorf("expected tempo 1.1, got %g", timeline.Tempo)
	}
	if !approxEqual(timeline.Shots[0].NarrationDuration, 10.0, 1e-6) {
		t.Errorf("expected narration duration 10.0, got %g", timeline.Shots[0].NarrationDuration)
	}
}

func TestTiming_BoundsCheckOverrun(t *testing.T) {
	sb := storyboardForTiming(8, 3.0)
	durations := durationsForTiming(11.0, 8)
	timeline, _ := domain.BuildTiming(sb, durations, 0.35, 0.55)
	err := domain.CheckTotal(timeline, 60, 90)
	if err == nil {
		t.Fatal("expected overrun error, got nil")
	}
}

func TestTiming_BoundsCheckUnderrun(t *testing.T) {
	sb := storyboardForTiming(8, 3.0)
	durations := durationsForTiming(4.0, 8)
	timeline, _ := domain.BuildTiming(sb, durations, 0.35, 0.55)
	err := domain.CheckTotal(timeline, 60, 90)
	if err == nil {
		t.Fatal("expected underrun error, got nil")
	}
}
