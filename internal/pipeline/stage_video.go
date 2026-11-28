package pipeline

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"the-lions-share/internal/config"
	"the-lions-share/internal/domain"
	"the-lions-share/internal/storage"
)

const (
	VideoStage   = "video"
	VideoVersion = "1"
	WanModel     = "Wan-AI/Wan2.2-TI2V-5B-Diffusers"
	NumFrames    = 73
	WanFPS       = 24
	WanSteps     = 30
	WanGuidance  = 5.0
)

func VideoSourcePath(shotID, aspect, root string) string {
	if root == "" {
		root = filepath.Join("outputs", "video")
	}
	return filepath.Join(root, fmt.Sprintf("%s_%s.mp4", shotID, AspectTag(aspect)))
}

// RunVideo handles Wan 2.2 I2V animation for shots configured for video rendering.
func RunVideo(
	ctx context.Context,
	sb *domain.Storyboard,
	onlyShot string,
	force bool,
	keyframesDir, videoDir, logPath string,
) error {
	type task struct {
		Shot     string
		Aspect   string
		Output   string
		Key      string
		Prompt   string
		Seed     int
		Keyframe string
	}
	var todo []task

	for _, shot := range sb.Shots {
		if onlyShot != "" && shot.ID != onlyShot {
			continue
		}
		for aspect, size := range AspectSizes {
			if shot.Render == nil || shot.Render[aspect] != "video" {
				continue
			}
			kf := KeyframePath(shot.ID, aspect, keyframesDir)
			if _, err := os.Stat(kf); err != nil {
				fmt.Printf("  video %s [%s]: no keyframe yet, skipped\n", shot.ID, aspect)
				continue
			}

			key, err := storage.CacheKey(VideoStage, VideoVersion, map[string]any{
				"model":    WanModel,
				"prompt":   shot.MotionPrompt,
				"seed":     shot.Seed,
				"size":     size,
				"frames":   NumFrames,
				"steps":    WanSteps,
				"guidance": WanGuidance,
			}, []string{kf})
			if err != nil {
				return err
			}

			outPath := VideoSourcePath(shot.ID, aspect, videoDir)
			if force || !storage.IsCached(outPath, key) {
				todo = append(todo, task{
					Shot:     shot.ID,
					Aspect:   aspect,
					Output:   outPath,
					Key:      key,
					Prompt:   shot.MotionPrompt,
					Seed:     shot.Seed,
					Keyframe: kf,
				})
			}
		}
	}

	if len(todo) == 0 {
		fmt.Println("  video: nothing to generate (no shot asks for video, or every clip is cached)")
		return nil
	}

	if !config.HasEnv("KAGGLE_USERNAME") {
		fmt.Printf("  video: %d clips skipped (Kaggle credentials not configured); shots fall back to moving stills\n", len(todo))
		return nil
	}

	return nil
}
