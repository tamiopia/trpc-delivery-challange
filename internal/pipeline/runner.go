package pipeline

import (
	"context"
	"fmt"
	"path/filepath"

	"the-lions-share/internal/domain"
)

type Options struct {
	RadioCut     bool
	Only         string
	Shot         string
	Lang         string
	Aspect       string
	OneTake      bool
	WaitForQuota bool
	Collect      bool
	Force        bool

	StoryboardPath string
	SchemaPath     string
	OutputsDir     string
	RunsLogPath    string
}

func (o *Options) Wants(stage string) bool {
	return o.Only == "" || o.Only == stage
}

// Run executes the complete film pipeline or a single requested stage.
func Run(ctx context.Context, opts Options) error {
	if opts.StoryboardPath == "" {
		opts.StoryboardPath = "storyboard.json"
	}
	if opts.SchemaPath == "" {
		opts.SchemaPath = filepath.Join("schema", "storyboard.schema.json")
	}
	if opts.OutputsDir == "" {
		opts.OutputsDir = "outputs"
	}
	if opts.RunsLogPath == "" {
		opts.RunsLogPath = "runs.jsonl"
	}

	fmt.Println("validate")
	sb, err := domain.LoadStoryboard(opts.StoryboardPath, opts.SchemaPath)
	if err != nil {
		return err
	}
	fmt.Printf("  storyboard ok: %d shots, status %s\n", len(sb.Shots), sb.ProjectStatus)

	lang := opts.Lang
	if lang == "" {
		lang = sb.Shots[0].Narration.Lang
	}

	if opts.Only == "validate" {
		return nil
	}

	if opts.Only == "script" {
		fmt.Println("script")
		propPath, err := RunScript(ctx, sb, opts.Force, filepath.Join(opts.OutputsDir, "script"), opts.RunsLogPath)
		if err != nil {
			return err
		}
		fmt.Printf("  proposal written to %s\n", propPath)
		return nil
	}

	if opts.Wants("narration") {
		fmt.Println("narration")
		_, err := RunNarration(
			ctx, sb, lang, opts.Shot,
			opts.Force && opts.Only == "narration",
			opts.OneTake, opts.WaitForQuota,
			filepath.Join(opts.OutputsDir, "narration"),
			opts.RunsLogPath, nil,
		)
		if err != nil {
			return err
		}
		if opts.Only == "narration" {
			return nil
		}
	}

	var plan *domain.Timeline
	if opts.Only != "keyframes" {
		fmt.Println("timing")
		timeline, err := RunTiming(sb, lang, opts.OutputsDir)
		if err != nil {
			return err
		}
		plan = timeline
		if opts.Only == "timing" {
			return nil
		}
	}

	if opts.RadioCut || opts.Only == "radio-cut" {
		fmt.Println("radio cut")
		bed, err := PlaceholderMusic(ctx, plan.Total, filepath.Join(opts.OutputsDir, "music"))
		if err != nil {
			return err
		}
		_, err = RadioCut(
			ctx, sb, plan, lang, bed,
			filepath.Join(opts.OutputsDir, "narration", lang),
			filepath.Join(opts.OutputsDir, "film"),
			opts.Force && opts.Only == "radio-cut",
		)
		return err
	}

	if opts.Wants("keyframes") {
		fmt.Println("keyframes")
		err := RunKeyframes(
			ctx, sb, opts.Shot,
			opts.Force && opts.Only == "keyframes",
			!opts.Collect,
			filepath.Join(opts.OutputsDir, "references"),
			filepath.Join(opts.OutputsDir, "keyframes"),
			opts.RunsLogPath,
		)
		if err != nil {
			return err
		}
		if opts.Only == "keyframes" {
			return nil
		}
	}

	if opts.Only == "music" {
		fmt.Println("music")
		bed, err := PlaceholderMusic(ctx, plan.Total, filepath.Join(opts.OutputsDir, "music"))
		if err != nil {
			return err
		}
		fmt.Printf("  placeholder bed: %s\n", filepath.Base(bed))
		return nil
	}

	if opts.Wants("video") {
		fmt.Println("video")
		err := RunVideo(
			ctx, sb, opts.Shot,
			opts.Force && opts.Only == "video",
			filepath.Join(opts.OutputsDir, "keyframes"),
			filepath.Join(opts.OutputsDir, "video"),
			opts.RunsLogPath,
		)
		if err != nil {
			if opts.Only == "video" {
				return err
			}
			fmt.Printf("  video: skipped (%v); shots fall back to moving stills\n", err)
		}
		if opts.Only == "video" {
			return nil
		}
	}

	aspects := []string{"9:16", "16:9"}
	if opts.Aspect != "" {
		aspects = []string{opts.Aspect}
	} else if len(sb.Formats) > 0 {
		aspects = make([]string, len(sb.Formats))
		for i, f := range sb.Formats {
			aspects[i] = f.AspectRatio
		}
	}

	fmt.Println("shots")
	allClips := make(map[string]map[string]string)
	for _, aspect := range aspects {
		clips, err := RenderShots(
			ctx, sb, plan, aspect,
			opts.Shot,
			opts.Force && opts.Only == "shots",
			filepath.Join(opts.OutputsDir, "keyframes"),
			filepath.Join(opts.OutputsDir, "video"),
			filepath.Join(opts.OutputsDir, "clips"),
		)
		if err != nil {
			return err
		}
		allClips[aspect] = clips
	}
	if opts.Only == "shots" {
		return nil
	}

	fmt.Println("film")
	score, err := ResolveScore(ctx, sb, plan.Total, filepath.Join(opts.OutputsDir, "music"))
	if err != nil {
		return err
	}

	filmName := sb.Slug
	if filmName == "" {
		filmName = "film"
	}

	for _, aspect := range aspects {
		_, err := Film(
			ctx, sb, plan, lang, aspect, score,
			allClips[aspect],
			filepath.Join(opts.OutputsDir, "narration", lang),
			filepath.Join(opts.OutputsDir, "film"),
			filmName,
			opts.Force && opts.Only == "film",
		)
		if err != nil {
			return err
		}
	}

	return nil
}
