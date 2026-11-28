package media_test

import (
	"math"
	"testing"

	"the-lions-share/internal/media"
)

func generateTone(durationSec float64, rate int, freq float64, amplitude int16) []int16 {
	totalSamples := int(durationSec * float64(rate))
	samples := make([]int16, totalSamples)
	for i := 0; i < totalSamples; i++ {
		t := float64(i) / float64(rate)
		samples[i] = int16(float64(amplitude) * math.Sin(2*math.Pi*freq*t))
	}
	return samples
}

func TestWAV_EncodeDecodeRoundtrip(t *testing.T) {
	rate := 24000
	samples := generateTone(1.5, rate, 440.0, 8000)
	wavBytes, err := media.EncodeWAV(samples, rate, 1)
	if err != nil {
		t.Fatalf("failed to encode WAV: %v", err)
	}

	decoded, decRate, err := media.DecodeWAV(wavBytes)
	if err != nil {
		t.Fatalf("failed to decode WAV: %v", err)
	}
	if decRate != rate {
		t.Errorf("expected rate %d, got %d", rate, decRate)
	}
	if len(decoded) != len(samples) {
		t.Fatalf("expected %d samples, got %d", len(samples), len(decoded))
	}
	for i := range samples {
		if samples[i] != decoded[i] {
			t.Fatalf("sample mismatch at %d: %d != %d", i, samples[i], decoded[i])
		}
	}
}

func TestWAV_InspectDurationAndRMS(t *testing.T) {
	rate := 24000
	samples := generateTone(2.0, rate, 440.0, 10000)
	wavBytes, err := media.EncodeWAV(samples, rate, 1)
	if err != nil {
		t.Fatalf("failed to encode: %v", err)
	}

	sec, rms, err := media.InspectWAV(wavBytes)
	if err != nil {
		t.Fatalf("failed to inspect: %v", err)
	}
	if math.Abs(sec-2.0) > 0.01 {
		t.Errorf("expected duration 2.0s, got %g", sec)
	}
	// RMS of sine wave with peak A is A / sqrt(2) ≈ 10000 / 1.414 ≈ 7071
	expectedRMS := 10000.0 / math.Sqrt(2.0)
	if math.Abs(rms-expectedRMS) > 50.0 {
		t.Errorf("expected RMS ~%g, got %g", expectedRMS, rms)
	}
}
