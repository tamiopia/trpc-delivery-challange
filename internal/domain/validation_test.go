package domain_test

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"the-lions-share/internal/domain"
)

func sampleStoryboard() domain.Storyboard {
	return domain.Storyboard{
		SchemaVersion:     "1.1",
		Title:             "The Lion's Share",
		Slug:              "the_lions_share",
		ProjectStatus:     "final",
		StoryNote:         "A fable",
		SourceNote:        "Traditional",
		Audience:          "All",
		Intent:            "Teach wisdom",
		NarrationLanguage: "am",
		SubtitleLanguage:  "en",
		NarrationStyle:    "Storyteller",
		NarrationVoice: domain.NarrationVoice{
			Voice:            "am-ET-AmehaNeural",
			StyleInstruction: "Dramatic",
			Tempo:            1.0,
		},
		VisualStyle: "Savanna",
		StyleBlock:  "Wildlife photography",
		Characters: []domain.Character{
			{ID: "lion", Name: "The Lion", Description: "Large", Wardrobe: "Mane"},
			{ID: "hyena", Name: "The Hyena", Description: "Spotted", Wardrobe: "Coat"},
			{ID: "fox", Name: "The Fox", Description: "Clever", Wardrobe: "Coat"},
		},
		Formats: []domain.Format{
			{AspectRatio: "9:16", Width: 1080, Height: 1920},
			{AspectRatio: "16:9", Width: 1920, Height: 1080},
		},
		Music: domain.Music{
			Status:   "placeholder",
			Caption:  "Strings",
			TempoBPM: 76,
			Key:      "D minor",
			Cues: []domain.MusicCue{
				{AtShot: "shot_01", Direction: "Intro"},
			},
		},
		Shots: []domain.Shot{
			{
				ID:              "shot_01",
				DurationSeconds: 35,
				Characters:      []string{"lion", "hyena"},
				Reason:          "Introduce characters",
				Narration:       domain.Narration{Lang: "am", Text: "text", SourceEN: "text", SubtitleEN: "sub"},
				CameraMove:      "push_in",
				Seed:            1001,
				Render:          map[string]string{"9:16": "still", "16:9": "still"},
			},
			{
				ID:              "shot_02",
				DurationSeconds: 35,
				Characters:      []string{"fox"},
				Reason:          "Introduce fox",
				Narration:       domain.Narration{Lang: "am", Text: "text", SourceEN: "text", SubtitleEN: "sub"},
				CameraMove:      "pan_right",
				Seed:            1002,
				Render:          map[string]string{"9:16": "still", "16:9": "still"},
			},
		},
		EndCard: domain.EndCard{DurationSeconds: 3, Text: "Made with AI"},
	}
}

func TestValidation_ValidStoryboard(t *testing.T) {
	storyboardPath := filepath.Join("..", "..", "storyboard.json")
	schemaPath := filepath.Join("..", "..", "schema", "storyboard.schema.json")
	sb, err := domain.LoadStoryboard(storyboardPath, schemaPath)
	if err != nil {
		t.Fatalf("expected valid storyboard, got error: %v", err)
	}
	if len(sb.Shots) != 9 {
		t.Fatalf("expected 9 shots in Lalibela storyboard, got %d", len(sb.Shots))
	}
}

func TestValidation_UnknownCharacter(t *testing.T) {
	sb := sampleStoryboard()
	sb.Shots[0].Characters = []string{"zebra"}
	data, _ := json.Marshal(sb)
	err := domain.ValidateStoryboard(&sb, data, "")
	if err == nil || !contains(err.Error(), "unknown character 'zebra'") {
		t.Fatalf("expected unknown character error, got: %v", err)
	}
}

func TestValidation_DuplicateShotID(t *testing.T) {
	sb := sampleStoryboard()
	sb.Shots[1].ID = "shot_01"
	data, _ := json.Marshal(sb)
	err := domain.ValidateStoryboard(&sb, data, "")
	if err == nil || !contains(err.Error(), "is used more than once") {
		t.Fatalf("expected duplicate shot id error, got: %v", err)
	}
}

func TestValidation_UnorderedShots(t *testing.T) {
	sb := sampleStoryboard()
	sb.Shots[0].ID = "shot_02"
	sb.Shots[1].ID = "shot_01"
	data, _ := json.Marshal(sb)
	err := domain.ValidateStoryboard(&sb, data, "")
	if err == nil || !contains(err.Error(), "shots are out of order") {
		t.Fatalf("expected out of order error, got: %v", err)
	}
}

func TestValidation_MissingReason(t *testing.T) {
	sb := sampleStoryboard()
	sb.Shots[0].Reason = ""
	data, _ := json.Marshal(sb)
	err := domain.ValidateStoryboard(&sb, data, "")
	if err == nil || !contains(err.Error(), "missing reason") {
		t.Fatalf("expected missing reason error, got: %v", err)
	}
}

func TestValidation_DurationBounds(t *testing.T) {
	sb := sampleStoryboard()
	sb.Shots[0].DurationSeconds = 10
	sb.Shots[1].DurationSeconds = 10
	// 20 + 3 = 23 < 60s
	data, _ := json.Marshal(sb)
	err := domain.ValidateStoryboard(&sb, data, "")
	if err == nil || !contains(err.Error(), "must be 60-90 s") {
		t.Fatalf("expected duration bounds error, got: %v", err)
	}
}

func TestValidation_AspectRatios(t *testing.T) {
	sb := sampleStoryboard()
	sb.Formats = []domain.Format{{AspectRatio: "9:16", Width: 1080, Height: 1920}}
	data, _ := json.Marshal(sb)
	err := domain.ValidateStoryboard(&sb, data, "")
	if err == nil || !contains(err.Error(), "formats must contain exactly 9:16 and 16:9") {
		t.Fatalf("expected format ratios error, got: %v", err)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || filepath.Base(s) != "" && (len(s) > 0 && len(substr) > 0 && (s != "" && substr != "" && (s == substr || len(s) >= len(substr) && stringContains(s, substr)))))
}

func stringContains(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (s[:len(sub)] == sub || stringContains(s[1:], sub)))
}
