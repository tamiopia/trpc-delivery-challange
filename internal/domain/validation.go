package domain

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	MinPlannedSeconds = 60.0
	MaxPlannedSeconds = 90.0
)

// ValidateStoryboard performs JSON Schema validation and domain semantic checks.
func ValidateStoryboard(sb *Storyboard, rawJSON []byte, schemaPath string) error {
	var errs []string

	// 1. JSON Schema validation (Draft 2020-12)
	if schemaPath != "" {
		if schemaData, err := os.ReadFile(schemaPath); err == nil {
			var schemaObj any
			if err := json.Unmarshal(schemaData, &schemaObj); err == nil {
				c := jsonschema.NewCompiler()
				if err := c.AddResource("schema.json", schemaObj); err == nil {
					schema, err := c.Compile("schema.json")
					if err == nil {
						var val any
						if err := json.Unmarshal(rawJSON, &val); err == nil {
							if err := schema.Validate(val); err != nil {
								errs = append(errs, fmt.Sprintf("schema validation error: %v", err))
							}
						}
					}
				}
			}
		}
	}

	// If schema failed, return immediately
	if len(errs) > 0 {
		return &StoryboardError{Message: fmt.Sprintf("storyboard.json is invalid:\n  - %s", strings.Join(errs, "\n  - "))}
	}

	// 2. Semantic checks
	knownCharacters := make(map[string]struct{}, len(sb.Characters))
	for _, c := range sb.Characters {
		knownCharacters[c.ID] = struct{}{}
	}

	shotIDs := make([]string, len(sb.Shots))
	idCounts := make(map[string]int, len(sb.Shots))
	for i, s := range sb.Shots {
		shotIDs[i] = s.ID
		idCounts[s.ID]++
	}

	// Unique shot IDs
	var duplicates []string
	for id, count := range idCounts {
		if count > 1 {
			duplicates = append(duplicates, id)
		}
	}
	sort.Strings(duplicates)
	for _, id := range duplicates {
		errs = append(errs, fmt.Sprintf("shot id %s is used more than once", id))
	}

	// Sorted shot IDs
	sortedIDs := make([]string, len(shotIDs))
	copy(sortedIDs, shotIDs)
	sort.Strings(sortedIDs)
	shotsOutOfOrder := false
	for i := range shotIDs {
		if shotIDs[i] != sortedIDs[i] {
			shotsOutOfOrder = true
			break
		}
	}
	if shotsOutOfOrder {
		errs = append(errs, fmt.Sprintf("shots are out of order: %s", strings.Join(shotIDs, ", ")))
	}

	// Unknown character in shot
	for _, shot := range sb.Shots {
		for _, charID := range shot.Characters {
			if _, ok := knownCharacters[charID]; !ok {
				errs = append(errs, fmt.Sprintf("%s: unknown character '%s'", shot.ID, charID))
			}
		}
		if strings.TrimSpace(shot.Reason) == "" {
			errs = append(errs, fmt.Sprintf("%s: missing reason", shot.ID))
		}
		if shot.Render == nil || shot.Render["9:16"] == "" || shot.Render["16:9"] == "" {
			errs = append(errs, fmt.Sprintf("%s: must specify render mode for both 9:16 and 16:9", shot.ID))
		}
	}

	// Music cues
	shotIDSet := make(map[string]struct{}, len(shotIDs))
	for _, id := range shotIDs {
		shotIDSet[id] = struct{}{}
	}
	for _, cue := range sb.Music.Cues {
		if _, ok := shotIDSet[cue.AtShot]; !ok {
			errs = append(errs, fmt.Sprintf("music cue points at unknown shot '%s'", cue.AtShot))
		}
	}

	// Formats exactly 9:16 and 16:9
	ratios := make(map[string]struct{}, len(sb.Formats))
	for _, f := range sb.Formats {
		ratios[f.AspectRatio] = struct{}{}
	}
	if len(ratios) != 2 || ratios["9:16"] != struct{}{} || ratios["16:9"] != struct{}{} {
		errs = append(errs, "formats must contain exactly 9:16 and 16:9")
	}

	// Planned duration
	var totalDuration float64
	for _, s := range sb.Shots {
		totalDuration += s.DurationSeconds
	}
	totalDuration += sb.EndCard.DurationSeconds
	if totalDuration < MinPlannedSeconds || totalDuration > MaxPlannedSeconds {
		errs = append(errs, fmt.Sprintf("planned shots plus end card total %g s; the film must be %g-%g s",
			totalDuration, MinPlannedSeconds, MaxPlannedSeconds))
	}

	if len(errs) > 0 {
		return &StoryboardError{Message: fmt.Sprintf("storyboard.json is invalid:\n  - %s", strings.Join(errs, "\n  - "))}
	}
	return nil
}

// LoadStoryboard reads, parses, and validates storyboard.json.
func LoadStoryboard(path, schemaPath string) (*Storyboard, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, &StoryboardError{Message: fmt.Sprintf("%s not found", path)}
	}
	var sb Storyboard
	if err := json.Unmarshal(data, &sb); err != nil {
		return nil, &StoryboardError{Message: fmt.Sprintf("%s is not valid JSON: %v", path, err)}
	}
	if err := ValidateStoryboard(&sb, data, schemaPath); err != nil {
		return nil, err
	}
	return &sb, nil
}
