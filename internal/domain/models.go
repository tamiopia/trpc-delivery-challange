package domain

// Storyboard represents the root storyboard.json schema.
type Storyboard struct {
	SchemaVersion     string            `json:"schema_version"`
	Title             string            `json:"title"`
	Slug              string            `json:"slug"`
	ProjectStatus     string            `json:"project_status"`
	StoryNote         string            `json:"story_note"`
	SourceNote        string            `json:"source_note"`
	Audience          string            `json:"audience"`
	Intent            string            `json:"intent"`
	NarrationLanguage string            `json:"narration_language"`
	SubtitleLanguage  string            `json:"subtitle_language"`
	NarrationStyle    string            `json:"narration_style"`
	NarrationVoice    NarrationVoice    `json:"narration_voice"`
	VisualStyle       string            `json:"visual_style"`
	StyleBlock        string            `json:"style_block"`
	Characters        []Character       `json:"characters"`
	Formats           []Format          `json:"formats"`
	Music             Music             `json:"music"`
	Shots             []Shot            `json:"shots"`
	EndCard           EndCard           `json:"end_card"`
}

type NarrationVoice struct {
	Voice            string  `json:"voice"`
	StyleInstruction string  `json:"style_instruction"`
	Tempo            float64 `json:"tempo,omitempty"`
}

type Character struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	Noun           string `json:"noun"`
	Description    string `json:"description"`
	Wardrobe       string `json:"wardrobe"`
	ReferenceAsset string `json:"reference_asset,omitempty"`
}

type Format struct {
	AspectRatio string `json:"aspect_ratio"`
	Width       int    `json:"width"`
	Height      int    `json:"height"`
}

type MusicCue struct {
	AtShot    string `json:"at_shot"`
	Direction string `json:"direction"`
}

type Music struct {
	Status       string     `json:"status"`
	Caption      string     `json:"caption"`
	TempoBPM     int        `json:"tempo_bpm"`
	Key          string     `json:"key"`
	Candidates   []string   `json:"candidates"`
	Chosen       *string    `json:"chosen"`
	MixDirection string     `json:"mix_direction"`
	Cues         []MusicCue `json:"cues"`
}

type Narration struct {
	Lang        string `json:"lang"`
	Text        string `json:"text"`
	SourceEN    string `json:"source_en"`
	SubtitleEN  string `json:"subtitle_en"`
}

type Shot struct {
	ID              string            `json:"id"`
	DurationSeconds float64           `json:"duration_seconds"`
	Characters      []string          `json:"characters"`
	Reason          string            `json:"reason"`
	Narration       Narration         `json:"narration"`
	KeyframePrompt  string            `json:"keyframe_prompt"`
	StyleBlock      string            `json:"style_block,omitempty"`
	MotionPrompt    string            `json:"motion_prompt"`
	CameraMove      string            `json:"camera_move"`
	Seed            int               `json:"seed"`
	Render          map[string]string `json:"render"`
}

type EndCard struct {
	DurationSeconds float64 `json:"duration_seconds"`
	Text            string  `json:"text"`
}

// Timeline represents the frame-aligned cut calculated from measured narration.
type Timeline struct {
	FPS     int             `json:"fps"`
	Tempo   float64         `json:"tempo"`
	Shots   []ShotTiming    `json:"shots"`
	EndCard EndCardTiming   `json:"end_card"`
	Total   float64         `json:"total"`
}

type ShotTiming struct {
	ID                string  `json:"id"`
	Start             float64 `json:"start"`
	Duration          float64 `json:"duration"`
	NarrationStart    float64 `json:"narration_start"`
	NarrationDuration float64 `json:"narration_duration"`
	SourceDuration    float64 `json:"source_duration"`
}

type EndCardTiming struct {
	Start    float64 `json:"start"`
	Duration float64 `json:"duration"`
}
