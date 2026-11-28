package pipeline

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"the-lions-share/internal/domain"
	"the-lions-share/internal/media"
	"the-lions-share/internal/storage"
)

const (
	AssembleVersion = "2"
	TargetLUFS      = -14.0
	TruePeak        = -1.5
	DuckingFilter   = "sidechaincompress=threshold=0.02:ratio=6:attack=300:release=1500"
	MusicGainDB     = -14.0
	FadeInDuration  = 0.6
	FadeToCardDur   = 0.5
)

var loudnormRegex = regexp.MustCompile(`\{[^{}]*"input_i"[^{}]*\}`)

type LoudnessData struct {
	InputI       string `json:"input_i"`
	InputTP      string `json:"input_tp"`
	InputLRA     string `json:"input_lra"`
	InputThresh  string `json:"input_thresh"`
	TargetOffset string `json:"target_offset"`
}

func MixFilter(timing *domain.Timeline, musicIndex int) string {
	var parts []string
	var labels []string
	tempo := timing.Tempo
	var faster string
	if tempo > 0 && tempo != 1.0 {
		faster = fmt.Sprintf("atempo=%g,", tempo)
	}

	for i, slot := range timing.Shots {
		delay := int(math.Round(slot.NarrationStart * 1000))
		parts = append(parts, fmt.Sprintf("[%d:a]aresample=48000,%saformat=channel_layouts=stereo,adelay=%d:all=1[n%d]",
			i, faster, delay, i))
		labels = append(labels, fmt.Sprintf("[n%d]", i))
	}

	total := timing.Total
	parts = append(parts, fmt.Sprintf("%samix=inputs=%d:normalize=0:duration=longest,apad=whole_dur=%.2f,atrim=0:%.2f,asplit=2[voice][key]",
		strings.Join(labels, ""), len(labels), total, total))

	fadeOut := math.Max(0.0, total-2.5)
	parts = append(parts, fmt.Sprintf("[%d:a]aresample=48000,aformat=channel_layouts=stereo,atrim=0:%.2f,volume=%gdB,afade=t=out:st=%.2f:d=2.5[bed]",
		musicIndex, total, MusicGainDB, fadeOut))

	parts = append(parts, fmt.Sprintf("[bed][key]%s[ducked]", DuckingFilter))
	parts = append(parts, "[voice][ducked]amix=inputs=2:normalize=0[mix]")

	return strings.Join(parts, ";")
}

func MeasureLoudness(ctx context.Context, wavPath string) (*LoudnessData, error) {
	args := []string{
		"-i", wavPath,
		"-vn",
		"-af", fmt.Sprintf("loudnorm=I=%g:TP=%g:LRA=11:print_format=json", TargetLUFS, TruePeak),
		"-f", "null",
		"-",
	}
	stderr, err := media.RunFFmpeg(ctx, args, true, "")
	if err != nil {
		return nil, err
	}

	matches := loudnormRegex.FindAllString(stderr, -1)
	if len(matches) == 0 {
		return nil, &domain.ProviderError{Message: "could not read loudness measurement from FFmpeg"}
	}

	var ld LoudnessData
	if err := json.Unmarshal([]byte(matches[len(matches)-1]), &ld); err != nil {
		return nil, err
	}
	return &ld, nil
}

func loudnormFilter(measured *LoudnessData) string {
	return fmt.Sprintf("loudnorm=I=%g:TP=%g:LRA=11:measured_I=%s:measured_TP=%s:measured_LRA=%s:measured_thresh=%s:offset=%s:linear=true",
		TargetLUFS, TruePeak, measured.InputI, measured.InputTP, measured.InputLRA, measured.InputThresh, measured.TargetOffset)
}

func premixAudio(ctx context.Context, timing *domain.Timeline, narrationFiles []string, musicFile, outputFile string) (*LoudnessData, error) {
	var inputs []string
	for _, clip := range narrationFiles {
		inputs = append(inputs, "-i", clip)
	}
	inputs = append(inputs, "-i", musicFile)

	args := append(inputs,
		"-filter_complex", MixFilter(timing, len(narrationFiles)),
		"-map", "[mix]",
		"-c:a", "pcm_s24le",
		outputFile,
	)
	if _, err := media.RunFFmpeg(ctx, args, false, ""); err != nil {
		return nil, err
	}
	return MeasureLoudness(ctx, outputFile)
}

func audioArgs(measured *LoudnessData) []string {
	return []string{
		"-af", loudnormFilter(measured),
		"-c:a", "aac",
		"-b:a", "192k",
		"-ar", "48000",
	}
}

func videoArgs() []string {
	return []string{
		"-c:v", "libx264",
		"-preset", "medium",
		"-crf", "19",
		"-pix_fmt", "yuv420p",
		"-r", fmt.Sprintf("%d", domain.DefaultFPS),
	}
}

// RadioCut assembles narration and music over black video with burned-in subtitles.
func RadioCut(
	ctx context.Context,
	sb *domain.Storyboard,
	timing *domain.Timeline,
	lang, musicFile, narrationDir, outDir string,
	force bool,
) (string, error) {
	if narrationDir == "" {
		narrationDir = filepath.Join("outputs", "narration", lang)
	}
	if outDir == "" {
		outDir = filepath.Join("outputs", "film")
	}
	workDir := filepath.Join(outDir, "work")
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return "", err
	}

	output := filepath.Join(outDir, fmt.Sprintf("radio_cut_%s.mp4", lang))
	clips := make([]string, len(timing.Shots))
	for i, slot := range timing.Shots {
		clips[i] = filepath.Join(narrationDir, fmt.Sprintf("%s.wav", slot.ID))
	}

	width, height := 1080, 1920
	assText := media.BuildASS(sb, timing, width, height, false)

	keyMaterial := map[string]any{
		"timing":     timing,
		"ass":        assText,
		"ducking":    DuckingFilter,
		"music_gain": MusicGainDB,
		"lufs":       TargetLUFS,
		"true_peak":  TruePeak,
	}
	allInputs := append(clips, musicFile)
	key, err := storage.CacheKey("radio_cut", AssembleVersion, keyMaterial, allInputs)
	if err != nil {
		return "", err
	}

	if !force && storage.IsCached(output, key) {
		fmt.Printf("  radio cut [%s]: cache hit\n", lang)
		return output, nil
	}

	assName := fmt.Sprintf("radio_cut_%s.ass", lang)
	assPath := filepath.Join(workDir, assName)
	if err := os.WriteFile(assPath, []byte(assText), 0644); err != nil {
		return "", err
	}

	premixName := fmt.Sprintf("radio_cut_%s_premix.wav", lang)
	premixPath := filepath.Join(workDir, premixName)
	measured, err := premixAudio(ctx, timing, clips, musicFile, premixPath)
	if err != nil {
		return "", err
	}

	total := timing.Total
	tmpOutput := filepath.Join(outDir, fmt.Sprintf("radio_cut_%s.tmp.mp4", lang))

	absTmpOutput, _ := filepath.Abs(tmpOutput)
	args := []string{
		"-f", "lavfi",
		"-i", fmt.Sprintf("color=c=black:s=%dx%d:r=%d:d=%.2f", width, height, domain.DefaultFPS, total),
		"-i", premixName,
		"-vf", fmt.Sprintf("subtitles=%s", assName),
	}
	args = append(args, audioArgs(measured)...)
	args = append(args, videoArgs()...)
	args = append(args, "-t", fmt.Sprintf("%.2f", total), "-movflags", "+faststart", absTmpOutput)

	if _, err := media.RunFFmpeg(ctx, args, false, workDir); err != nil {
		return "", err
	}

	_ = os.Rename(tmpOutput, output)
	if err := storage.MarkOutput(output, key, map[string]any{
		"kind":                "radio_cut",
		"lang":                lang,
		"seconds":             math.Round(total*1000) / 1000,
		"measured_input_lufs": measured.InputI,
		"target_lufs":         TargetLUFS,
	}); err != nil {
		return "", err
	}

	fmt.Printf("  radio cut [%s]: wrote %s (%.1f s)\n", lang, filepath.Base(output), total)
	return output, nil
}

// Film assembles the complete final film in one aspect ratio.
func Film(
	ctx context.Context,
	sb *domain.Storyboard,
	timing *domain.Timeline,
	lang, aspect, musicFile string,
	clipFiles map[string]string,
	narrationDir, outDir, name string,
	force bool,
) (string, error) {
	if name == "" {
		name = sb.Slug
		if name == "" {
			name = "film"
		}
	}
	if narrationDir == "" {
		narrationDir = filepath.Join("outputs", "narration", lang)
	}
	if outDir == "" {
		outDir = filepath.Join("outputs", "film")
	}
	workDir := filepath.Join(outDir, "work")
	if err := os.MkdirAll(workDir, 0755); err != nil {
		return "", err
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
		return "", fmt.Errorf("aspect ratio %s not defined in formats", aspect)
	}

	tag := AspectTag(aspect)
	output := filepath.Join(outDir, fmt.Sprintf("%s_%s.mp4", name, tag))

	narration := make([]string, len(timing.Shots))
	pictures := make([]string, len(timing.Shots))
	for i, slot := range timing.Shots {
		narration[i] = filepath.Join(narrationDir, fmt.Sprintf("%s.wav", slot.ID))
		pictures[i] = clipFiles[slot.ID]
	}

	assText := media.BuildASS(sb, timing, width, height, true)

	keyMaterial := map[string]any{
		"timing":       timing,
		"ass":          assText,
		"aspect":       aspect,
		"fade_in":      FadeInDuration,
		"fade_to_card": FadeToCardDur,
		"ducking":      DuckingFilter,
		"music_gain":   MusicGainDB,
		"lufs":         TargetLUFS,
		"true_peak":    TruePeak,
	}

	allInputs := make([]string, 0, len(pictures)+len(narration)+1)
	allInputs = append(allInputs, pictures...)
	allInputs = append(allInputs, narration...)
	allInputs = append(allInputs, musicFile)

	key, err := storage.CacheKey("film", AssembleVersion, keyMaterial, allInputs)
	if err != nil {
		return "", err
	}

	if !force && storage.IsCached(output, key) {
		fmt.Printf("  film [%s]: cache hit\n", aspect)
		return output, nil
	}

	assName := fmt.Sprintf("%s_%s.ass", name, tag)
	assPath := filepath.Join(workDir, assName)
	if err := os.WriteFile(assPath, []byte(assText), 0644); err != nil {
		return "", err
	}

	premixName := fmt.Sprintf("%s_%s_premix.wav", name, tag)
	premixPath := filepath.Join(workDir, premixName)
	measured, err := premixAudio(ctx, timing, narration, musicFile, premixPath)
	if err != nil {
		return "", err
	}

	card := timing.EndCard
	total := timing.Total

	var inputs []string
	for _, pic := range pictures {
		absPic, _ := filepath.Abs(pic)
		inputs = append(inputs, "-i", absPic)
	}
	inputs = append(inputs, "-f", "lavfi", "-i", fmt.Sprintf("color=c=black:s=%dx%d:r=%d:d=%.2f", width, height, domain.DefaultFPS, card.Duration))
	inputs = append(inputs, "-i", premixName)

	count := len(pictures) + 1
	var concatLabels strings.Builder
	for i := 0; i < count; i++ {
		concatLabels.WriteString(fmt.Sprintf("[%d:v]", i))
	}
	fadeToCardStart := card.Start - FadeToCardDur

	videoChain := fmt.Sprintf("%sconcat=n=%d:v=1:a=0,fade=t=in:st=0:d=%g,fade=t=out:st=%.2f:d=%g,subtitles=%s[v]",
		concatLabels.String(), count, FadeInDuration, fadeToCardStart, FadeToCardDur, assName)

	tmpOutput := filepath.Join(outDir, fmt.Sprintf("%s_%s.tmp.mp4", name, tag))
	absTmpOutput, _ := filepath.Abs(tmpOutput)

	args := append(inputs,
		"-filter_complex", videoChain,
		"-map", "[v]",
		"-map", fmt.Sprintf("%d:a", count),
	)
	args = append(args, audioArgs(measured)...)
	args = append(args, videoArgs()...)
	args = append(args, "-t", fmt.Sprintf("%.2f", total), "-movflags", "+faststart", absTmpOutput)

	if _, err := media.RunFFmpeg(ctx, args, false, workDir); err != nil {
		return "", err
	}

	_ = os.Rename(tmpOutput, output)
	if err := storage.MarkOutput(output, key, map[string]any{
		"kind":                "film",
		"aspect":              aspect,
		"seconds":             math.Round(total*1000) / 1000,
		"measured_input_lufs": measured.InputI,
		"target_lufs":         TargetLUFS,
	}); err != nil {
		return "", err
	}

	fmt.Printf("  film [%s]: wrote %s (%.1f s)\n", aspect, filepath.Base(output), total)
	return output, nil
}
