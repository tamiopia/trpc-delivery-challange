package pipeline

import (
	"context"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"the-lions-share/internal/clients/kaggle"
	"the-lions-share/internal/config"
	"the-lions-share/internal/domain"
	"the-lions-share/internal/media"
	"the-lions-share/internal/storage"
)

const (
	KeyframesStage   = "keyframes"
	KeyframesVersion = "2"
	FluxModel        = "black-forest-labs/FLUX.2-klein-4B"
	FluxSteps        = 4
	FluxGuidance     = 1.0
	RefCandidates    = 3
	RefMaxSide       = 512
	SendScale        = 0.8334
	KeyframesSlug    = "the-lions-share-keyframes"
)

var (
	RefSize     = [2]int{864, 1152}
	AspectSizes = map[string][2]int{
		"9:16": {864, 1536},
		"16:9": {1536, 864},
	}
)

func AspectTag(aspect string) string {
	return strings.ReplaceAll(aspect, ":", "x")
}

func KeyframePath(shotID, aspect, root string) string {
	if root == "" {
		root = filepath.Join("outputs", "keyframes")
	}
	return filepath.Join(root, fmt.Sprintf("%s_%s.jpg", shotID, AspectTag(aspect)))
}

func ReferenceCandidates(character domain.Character, root string) []string {
	if root == "" {
		root = filepath.Join("outputs", "references")
	}
	res := make([]string, RefCandidates)
	for i := 1; i <= RefCandidates; i++ {
		res[i-1] = filepath.Join(root, fmt.Sprintf("%s_c%d.jpg", character.ID, i))
	}
	return res
}

func ChosenReference(character domain.Character, root string) string {
	if character.ReferenceAsset != "" {
		base := filepath.Base(character.ReferenceAsset)
		if root == "" {
			root = filepath.Join("outputs", "references")
		}
		return filepath.Join(root, base)
	}
	return ReferenceCandidates(character, root)[0]
}

func ReferencePrompt(character domain.Character, styleBlock string) string {
	return fmt.Sprintf("Character reference portrait of %s: %s Wearing: %s Waist-up, facing the camera, relaxed neutral expression, plain softly lit warm grey background, even light on the face. %s",
		character.Name, character.Description, character.Wardrobe, styleBlock)
}

func KeyframePrompt(shot domain.Shot, characters map[string]domain.Character, styleBlock, aspect string) string {
	cast := make([]domain.Character, 0, len(shot.Characters))
	for _, cID := range shot.Characters {
		if c, ok := characters[cID]; ok {
			cast = append(cast, c)
		}
	}

	var who string
	if len(cast) == 1 {
		c := cast[0]
		noun := c.Noun
		if noun == "" {
			noun = "person"
		}
		who = fmt.Sprintf("%s is the %s from reference image 1: same face, same hair, %s", c.Name, noun, c.Wardrobe)
	} else if len(cast) > 1 {
		sides := []string{"on the left", "on the right", "third from the left", "fourth from the left"}
		var parts []string
		parts = append(parts, "The reference image shows the people side by side.")
		for i, c := range cast {
			noun := c.Noun
			if noun == "" {
				noun = "person"
			}
			side := sides[i%len(sides)]
			parts = append(parts, fmt.Sprintf("%s is the %s %s of the reference image: same face, same hair, %s", c.Name, noun, side, c.Wardrobe))
		}
		who = strings.Join(parts, " ")
	}

	framing := "Wide horizontal frame, subject centred."
	if aspect == "9:16" {
		framing = "Vertical frame, subject centred."
	}

	shotStyle := shot.StyleBlock
	if shotStyle == "" {
		shotStyle = styleBlock
	}

	parts := []string{shot.KeyframePrompt, who, framing, shotStyle}
	var clean []string
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			clean = append(clean, trimmed)
		}
	}
	return strings.Join(clean, " ")
}

type KeyframeTask struct {
	Kind       string
	File       string
	Output     string
	Key        string
	Prompt     string
	Seed       int
	Width      int
	Height     int
	References []string
	Shot       string
	Aspect     string
}

func PlanKeyframes(sb *domain.Storyboard, referencesDir, keyframesDir, onlyShot string, force bool) ([]KeyframeTask, error) {
	style := sb.StyleBlock
	characters := make(map[string]domain.Character, len(sb.Characters))
	for _, c := range sb.Characters {
		characters[c.ID] = c
	}

	var todo []KeyframeTask
	refKeys := make(map[string]string)

	for idx, char := range sb.Characters {
		for n, outPath := range ReferenceCandidates(char, referencesDir) {
			seed := 7000 + 100*idx + (n + 1)
			key, err := storage.CacheKey(KeyframesStage, KeyframesVersion, map[string]any{
				"kind":     "reference",
				"model":    FluxModel,
				"steps":    FluxSteps,
				"guidance": FluxGuidance,
				"prompt":   ReferencePrompt(char, style),
				"seed":     seed,
				"size":     RefSize,
			}, nil)
			if err != nil {
				return nil, err
			}

			if outPath == ChosenReference(char, referencesDir) {
				refKeys[char.ID] = key
			}

			if (force && onlyShot == "") || !storage.IsCached(outPath, key) {
				todo = append(todo, KeyframeTask{
					Kind:       "reference",
					File:       filepath.Base(outPath),
					Output:     outPath,
					Key:        key,
					Prompt:     ReferencePrompt(char, style),
					Seed:       seed,
					Width:      RefSize[0],
					Height:     RefSize[1],
					References: []string{},
				})
			}
		}
	}

	for _, shot := range sb.Shots {
		if onlyShot != "" && shot.ID != onlyShot {
			continue
		}
		for aspect, size := range AspectSizes {
			prompt := KeyframePrompt(shot, characters, style, aspect)
			charRefs := make([]string, 0, len(shot.Characters))
			refNames := make([]string, 0, len(shot.Characters))
			for _, cID := range shot.Characters {
				charRefs = append(charRefs, refKeys[cID])
				refNames = append(refNames, filepath.Base(ChosenReference(characters[cID], referencesDir)))
			}

			key, err := storage.CacheKey(KeyframesStage, KeyframesVersion, map[string]any{
				"kind":               "keyframe",
				"model":              FluxModel,
				"steps":              FluxSteps,
				"guidance":           FluxGuidance,
				"prompt":             prompt,
				"seed":               shot.Seed,
				"size":               size,
				"reference_max_side": RefMaxSide,
				"references":         charRefs,
			}, nil)
			if err != nil {
				return nil, err
			}

			outPath := KeyframePath(shot.ID, aspect, keyframesDir)
			if force || !storage.IsCached(outPath, key) {
				todo = append(todo, KeyframeTask{
					Kind:       "keyframe",
					File:       filepath.Base(outPath),
					Output:     outPath,
					Key:        key,
					Prompt:     prompt,
					Seed:       shot.Seed,
					Width:      size[0],
					Height:     size[1],
					References: refNames,
					Shot:       shot.ID,
					Aspect:     aspect,
				})
			}
		}
	}

	return todo, nil
}

// RunKeyframes generates missing character references and keyframes.
func RunKeyframes(
	ctx context.Context,
	sb *domain.Storyboard,
	onlyShot string,
	force, push bool,
	referencesDir, keyframesDir, logPath string,
) error {
	todo, err := PlanKeyframes(sb, referencesDir, keyframesDir, onlyShot, force)
	if err != nil {
		return err
	}
	if len(todo) == 0 {
		fmt.Println("  keyframes: all references and keyframes are cached")
		return nil
	}

	if !config.HasEnv("KAGGLE_USERNAME") {
		fmt.Printf("  keyframes: %d images missing; Kaggle credentials not configured, skipping generation\n", len(todo))
		return nil
	}

	client := kaggle.NewClient()
	scriptPath := filepath.Join("gpu_jobs", "flux_keyframes.py")
	workDir := filepath.Join("outputs", "tmp", "keyframes_job")

	embedded := make(map[string]string)
	refDir := referencesDir
	if refDir == "" {
		refDir = filepath.Join("outputs", "references")
	}

	for _, item := range todo {
		for _, name := range item.References {
			if _, ok := embedded[name]; !ok {
				imgPath := filepath.Join(refDir, name)
				if imgData, err := media.SmallJPEG(ctx, imgPath, RefMaxSide); err == nil {
					embedded[name] = base64.StdEncoding.EncodeToString(imgData)
				}
			}
		}
	}

	type manifestItem struct {
		File       string   `json:"file"`
		Prompt     string   `json:"prompt"`
		Seed       int      `json:"seed"`
		References []string `json:"references"`
		Width      int      `json:"width"`
		Height     int      `json:"height"`
	}

	mItems := make([]manifestItem, len(todo))
	for i, item := range todo {
		w, h := item.Width, item.Height
		if item.Kind != "reference" {
			w = int(float64(w)*SendScale) / 16 * 16
			h = int(float64(h)*SendScale) / 16 * 16
		}
		mItems[i] = manifestItem{
			File:       item.File,
			Prompt:     item.Prompt,
			Seed:       item.Seed,
			References: item.References,
			Width:      w,
			Height:     h,
		}
	}

	manifest := map[string]any{
		"model":              FluxModel,
		"steps":              FluxSteps,
		"guidance_scale":     FluxGuidance,
		"embedded":           embedded,
		"reference_max_side": RefMaxSide,
		"ladders": map[string]any{
			"from_text":   [][]any{{512, 1.0}, {512, 0.9}},
			"conditioned": [][]any{{384, 1.0}, {320, 1.0}, {320, 0.9}},
		},
		"items": mItems,
	}

	outFolder, _, err := client.RunScriptJob(ctx, KeyframesSlug, scriptPath, manifest, workDir, push, 150*60*1e9)
	if err != nil {
		return err
	}

	// Copy produced files and mark cache
	for _, item := range todo {
		src := filepath.Join(outFolder, item.File)
		if info, err := os.Stat(src); err == nil && info.Size() > 0 {
			data, err := os.ReadFile(src)
			if err == nil {
				_ = storage.WriteOutput(item.Output, data, item.Key, map[string]any{
					"kind":   item.Kind,
					"shot":   item.Shot,
					"aspect": item.Aspect,
					"seed":   item.Seed,
					"model":  FluxModel,
				})
			}
		}
	}
	return nil
}
