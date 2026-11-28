package media_test

import (
	"strings"
	"testing"

	"the-lions-share/internal/domain"
	"the-lions-share/internal/media"
)

func TestSubtitles_FormatTimestamp(t *testing.T) {
	tests := []struct {
		input    float64
		expected string
	}{
		{0.0, "0:00:00.00"},
		{1.25, "0:00:01.25"},
		{65.5, "0:01:05.50"},
		{3661.05, "1:01:01.05"},
	}

	for _, tc := range tests {
		actual := media.FormatTimestamp(tc.input)
		if actual != tc.expected {
			t.Errorf("FormatTimestamp(%g) = %q; expected %q", tc.input, actual, tc.expected)
		}
	}
}

func TestSubtitles_WrapSimple(t *testing.T) {
	text := "In the twelfth century, deep in the mountains, a monumental chapter began."
	cues := media.Wrap(text, 30, 2)
	if len(cues) == 0 {
		t.Fatal("expected non-empty cues")
	}

	for _, cue := range cues {
		lines := strings.Split(cue, "\n")
		if len(lines) > 2 {
			t.Errorf("cue has %d lines, expected <= 2: %q", len(lines), cue)
		}
		for _, l := range lines {
			if len(l) > 35 { // Allow slight slack for long words
				t.Errorf("line too long (%d chars): %q", len(l), l)
			}
		}
	}
}

func TestSubtitles_WrapMultipleSentences(t *testing.T) {
	text := "First sentence here. Second sentence follows! Third one concludes?"
	cues := media.Wrap(text, 25, 1)
	if len(cues) < 3 {
		t.Errorf("expected at least 3 cues for 3 sentences with maxLines=1, got %d", len(cues))
	}
}

func TestSubtitles_BuildASSContent(t *testing.T) {
	sb := &domain.Storyboard{
		Title: "Test Film",
		Shots: []domain.Shot{
			{
				ID: "shot_01",
				Narration: domain.Narration{
					Text:       "የመጀመሪያ ምዕራፍ ተጀመረ።",
					SubtitleEN: "The first chapter began.",
				},
			},
		},
		EndCard: domain.EndCard{
			DurationSeconds: 3.0,
			Text:            "Made with AI",
		},
	}

	timing := &domain.Timeline{
		Total: 10.0,
		Shots: []domain.ShotTiming{
			{
				ID:             "shot_01",
				Start:          0.0,
				Duration:       7.0,
				NarrationStart: 0.5,
			},
		},
		EndCard: domain.EndCardTiming{
			Start:    7.0,
			Duration: 3.0,
		},
	}

	ass := media.BuildASS(sb, timing, 1920, 1080, true)
	if !strings.Contains(ass, "[Script Info]") {
		t.Error("ASS missing [Script Info]")
	}
	if !strings.Contains(ass, "PlayResX: 1920") || !strings.Contains(ass, "PlayResY: 1080") {
		t.Error("ASS missing resolution headers")
	}
	if !strings.Contains(ass, "Style: Sub") || !strings.Contains(ass, "Style: Card") {
		t.Error("ASS missing style definitions")
	}
	if !strings.Contains(ass, "The first chapter began.") {
		t.Error("ASS missing subtitle dialogue event")
	}
	if !strings.Contains(ass, "Made with AI") {
		t.Error("ASS missing end card event")
	}
}
