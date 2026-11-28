package pipeline

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"

	"the-lions-share/internal/domain"
	"the-lions-share/internal/media"
	"the-lions-share/internal/storage"
)

const (
	MusicVersion = "2"
	PadExpr      = "0.10*(sin(2*PI*146.83*t)+0.8*sin(2*PI*220.00*t)+0.7*sin(2*PI*293.66*t)+0.35*sin(2*PI*369.99*t))*(0.65+0.35*sin(2*PI*0.08*t))"
)

// PlaceholderMusic synthesizes a deterministic ambient D-major bed using FFmpeg lavfi aevalsrc.
func PlaceholderMusic(ctx context.Context, duration float64, outDir string) (string, error) {
	if outDir == "" {
		outDir = filepath.Join("outputs", "music")
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return "", err
	}

	outputPath := filepath.Join(outDir, "placeholder.wav")
	seconds := math.Round((duration+1.0)*100) / 100

	key, err := storage.CacheKey("music_placeholder", MusicVersion, map[string]any{
		"seconds": seconds,
		"expr":    PadExpr,
	}, nil)
	if err != nil {
		return "", err
	}

	if storage.IsCached(outputPath, key) {
		fmt.Println("  music placeholder: cache hit")
		return outputPath, nil
	}

	fadeOut := math.Max(0.0, seconds-3.0)
	filterChain := fmt.Sprintf("lowpass=f=1400,aecho=0.6:0.5:120|240:0.3|0.2,afade=t=in:d=2,afade=t=out:st=%.2f:d=3", fadeOut)

	args := []string{
		"-f", "lavfi",
		"-i", fmt.Sprintf("aevalsrc=%s:s=48000:d=%.2f", PadExpr, seconds),
		"-af", filterChain,
		"-ac", "2",
		"-c:a", "pcm_s16le",
		outputPath,
	}

	if _, err := media.RunFFmpeg(ctx, args, false, ""); err != nil {
		return "", err
	}

	if err := storage.MarkOutput(outputPath, key, map[string]any{
		"kind":    "placeholder",
		"seconds": seconds,
		"note":    "FFmpeg synthesis, not a model",
	}); err != nil {
		return "", err
	}

	fmt.Printf("  music placeholder: synthesised %.1f s\n", seconds)
	return outputPath, nil
}

// ResolveScore selects the chosen music score file if available, or synthesizes the placeholder bed.
func ResolveScore(ctx context.Context, sb *domain.Storyboard, total float64, outDir string) (string, error) {
	if outDir == "" {
		outDir = filepath.Join("outputs", "music")
	}
	if sb.Music.Chosen != nil && *sb.Music.Chosen != "" {
		chosenPath := filepath.Join(outDir, *sb.Music.Chosen)
		if info, err := os.Stat(chosenPath); err == nil && info.Size() > 0 {
			return chosenPath, nil
		}
	}
	fmt.Println("  music: no score chosen yet, using the placeholder bed")
	return PlaceholderMusic(ctx, total, outDir)
}
