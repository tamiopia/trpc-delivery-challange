package pipeline

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"runtime"

	"golang.org/x/sync/errgroup"
	"the-lions-share/internal/domain"
	"the-lions-share/internal/media"
	"the-lions-share/internal/storage"
)

const (
	ShotsStage   = "shots"
	ShotsVersion = "1"
	ZoomRatio    = 0.10
	Oversample   = 2
)

func CameraMoveFilter(move string, frames, width, height int) string {
	bigW := width * Oversample
	bigH := height * Oversample
	progress := fmt.Sprintf("(on/%d)", int(math.Max(1, float64(frames-1))))
	centreX := "iw/2-(iw/zoom/2)"
	centreY := "ih/2-(ih/zoom/2)"
	travelX := "(iw-iw/zoom)"
	travelY := "(ih-ih/zoom)"
	fixed := fmt.Sprintf("%g", 1.0+ZoomRatio)

	var zoom, x, y string
	switch move {
	case "push_in":
		zoom = fmt.Sprintf("1+%g*%s", ZoomRatio, progress)
		x, y = centreX, centreY
	case "pull_out":
		zoom = fmt.Sprintf("%s-%g*%s", fixed, ZoomRatio, progress)
		x, y = centreX, centreY
	case "pan_right":
		zoom = fixed
		x = fmt.Sprintf("%s*%s", travelX, progress)
		y = centreY
	case "pan_left":
		zoom = fixed
		x = fmt.Sprintf("%s*(1-%s)", travelX, progress)
		y = centreY
	case "tilt_down":
		zoom = fixed
		x = centreX
		y = fmt.Sprintf("%s*%s", travelY, progress)
	case "tilt_up":
		zoom = fixed
		x = centreX
		y = fmt.Sprintf("%s*(1-%s)", travelY, progress)
	default: // "static"
		zoom = "1"
		x, y = "0", "0"
	}

	return fmt.Sprintf(
		"scale=%d:%d:force_original_aspect_ratio=increase:flags=lanczos,crop=%d:%d,"+
			"zoompan=z='%s':x='%s':y='%s':d=%d:s=%dx%d:fps=%d,"+
			"setsar=1,format=yuv420p",
		bigW, bigH, bigW, bigH, zoom, x, y, frames, width, height, domain.DefaultFPS,
	)
}

func encodeArgs() []string {
	return []string{
		"-c:v", "libx264",
		"-preset", "medium",
		"-crf", "17",
		"-pix_fmt", "yuv420p",
		"-r", fmt.Sprintf("%d", domain.DefaultFPS),
		"-an",
	}
}

// RenderShots renders all shot clips for a given aspect ratio with bounded concurrency.
func RenderShots(
	ctx context.Context,
	sb *domain.Storyboard,
	timing *domain.Timeline,
	aspect string,
	onlyShot string,
	force bool,
	keyframesDir, videoDir, outDir string,
) (map[string]string, error) {
	if outDir == "" {
		outDir = filepath.Join("outputs", "clips")
	}
	if err := os.MkdirAll(outDir, 0755); err != nil {
		return nil, err
	}

	var width, height int
	for _, f := range sb.Formats {
		if f.AspectRatio == aspect {
			width = f.Width
			height = f.Height
			break
		}
	}
	if width == 0 {
		return nil, fmt.Errorf("aspect ratio %s not defined in storyboard formats", aspect)
	}

	slots := make(map[string]domain.ShotTiming, len(timing.Shots))
	for _, s := range timing.Shots {
		slots[s.ID] = s
	}

	clips := make(map[string]string, len(sb.Shots))
	for _, s := range sb.Shots {
		clips[s.ID] = filepath.Join(outDir, fmt.Sprintf("%s_%s.mp4", s.ID, AspectTag(aspect)))
	}

	g, gCtx := errgroup.WithContext(ctx)
	// Bounded concurrency: limit to 2 concurrent FFmpeg video encoders to avoid memory/GPU thrashing
	concurrency := 2
	if runtime.NumCPU() < 2 {
		concurrency = 1
	}
	g.SetLimit(concurrency)

	for _, shot := range sb.Shots {
		shot := shot
		if onlyShot != "" && shot.ID != onlyShot {
			continue
		}

		g.Go(func() error {
			output := clips[shot.ID]
			duration := slots[shot.ID].Duration
			frames := int(math.Round(duration * float64(domain.DefaultFPS)))

			still := KeyframePath(shot.ID, aspect, keyframesDir)
			video := VideoSourcePath(shot.ID, aspect, videoDir)

			wantsVideo := shot.Render != nil && shot.Render[aspect] == "video"
			_, videoStatErr := os.Stat(video)
			useVideo := wantsVideo && videoStatErr == nil

			if wantsVideo && !useVideo {
				fmt.Printf("  shot %s [%s]: no generated clip yet, falling back to a moving still\n", shot.ID, aspect)
			}

			source := still
			mode := "still"
			if useVideo {
				source = video
				mode = "video"
			}

			if _, err := os.Stat(source); err != nil {
				return fmt.Errorf("%s [%s]: missing %s; run keyframes stage first", shot.ID, aspect, filepath.Base(source))
			}

			key, err := storage.CacheKey(
				ShotsStage, ShotsVersion,
				map[string]any{
					"mode":   mode,
					"move":   shot.CameraMove,
					"frames": frames,
					"width":  width,
					"height": height,
					"zoom":   ZoomRatio,
				},
				[]string{source},
			)
			if err != nil {
				return err
			}

			if !force && storage.IsCached(output, key) {
				fmt.Printf("  shot %s [%s]: cache hit\n", shot.ID, aspect)
				return nil
			}

			tmpOutput := filepath.Join(filepath.Dir(output), filepath.Base(output)+".tmp.mp4")
			var args []string

			if useVideo {
				have, probeErr := media.ProbeDuration(gCtx, video)
				if probeErr != nil {
					return probeErr
				}
				stretch := math.Min(1.25, math.Max(1.0, duration/have))
				chain := fmt.Sprintf(
					"setpts=%g*PTS,scale=%d:%d:force_original_aspect_ratio=increase:flags=lanczos,"+
						"crop=%d:%d,fps=%d,tpad=stop_mode=clone:stop_duration=%.2f,setsar=1,format=yuv420p",
					stretch, width, height, width, height, domain.DefaultFPS, duration,
				)
				args = append([]string{"-i", video, "-vf", chain, "-t", fmt.Sprintf("%.2f", duration)}, encodeArgs()...)
			} else {
				chain := CameraMoveFilter(shot.CameraMove, frames, width, height)
				args = append([]string{"-loop", "1", "-i", still, "-vf", chain, "-frames:v", fmt.Sprintf("%d", frames)}, encodeArgs()...)
			}

			args = append(args, tmpOutput)
			if _, err := media.RunFFmpeg(gCtx, args, false, ""); err != nil {
				return err
			}

			_ = os.Rename(tmpOutput, output)
			if err := storage.MarkOutput(output, key, map[string]any{
				"shot":    shot.ID,
				"aspect":  aspect,
				"mode":    mode,
				"seconds": duration,
			}); err != nil {
				return err
			}

			fmt.Printf("  shot %s [%s]: rendered %s, %.2f s\n", shot.ID, aspect, mode, duration)
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}
	return clips, nil
}
