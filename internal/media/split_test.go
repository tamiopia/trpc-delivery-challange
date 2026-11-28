package media_test

import (
	"testing"

	"the-lions-share/internal/media"
)

func generateAudioWithSilences(durations []float64, isTone []bool, rate int) []int16 {
	var total []int16
	for i, dur := range durations {
		samples := int(dur * float64(rate))
		chunk := make([]int16, samples)
		if isTone[i] {
			for j := 0; j < samples; j++ {
				chunk[j] = 8000 // tone
			}
		}
		total = append(total, chunk...)
	}
	return total
}

func TestSplit_FindSilences(t *testing.T) {
	rate := 24000
	// 1s tone, 0.4s silence, 1s tone
	durations := []float64{1.0, 0.4, 1.0}
	isTone := []bool{true, false, true}
	samples := generateAudioWithSilences(durations, isTone, rate)

	wavBytes, err := media.EncodeWAV(samples, rate, 1)
	if err != nil {
		t.Fatalf("failed to encode: %v", err)
	}

	silences, err := media.FindSilences(wavBytes)
	if err != nil {
		t.Fatalf("failed to find silences: %v", err)
	}

	if len(silences) != 1 {
		t.Fatalf("expected 1 interior silence, got %d", len(silences))
	}
	if silences[0].Start < 0.95 || silences[0].Start > 1.05 {
		t.Errorf("silence start %g outside expected ~1.0", silences[0].Start)
	}
}

func TestSplitTake_Unweighted(t *testing.T) {
	rate := 24000
	// Tone 1.0s, silence 0.5s, Tone 1.0s
	durations := []float64{1.0, 0.5, 1.0}
	isTone := []bool{true, false, true}
	samples := generateAudioWithSilences(durations, isTone, rate)

	wavBytes, err := media.EncodeWAV(samples, rate, 1)
	if err != nil {
		t.Fatalf("failed to encode: %v", err)
	}

	clips, err := media.SplitTake(wavBytes, 2, nil)
	if err != nil {
		t.Fatalf("failed to split take: %v", err)
	}

	if len(clips) != 2 {
		t.Fatalf("expected 2 clips, got %d", len(clips))
	}
}

func TestSplitTake_InsufficientSilencesError(t *testing.T) {
	rate := 24000
	// Only 1 tone with no silence
	samples := generateTone(2.0, rate, 440.0, 8000)
	wavBytes, _ := media.EncodeWAV(samples, rate, 1)

	_, err := media.SplitTake(wavBytes, 3, nil)
	if err == nil {
		t.Fatal("expected error for insufficient silences, got nil")
	}
}
