package media

import (
	"fmt"
	"math"
	"strings"

	"the-lions-share/internal/domain"
)

const (
	MaxChars       = 40
	MaxLines       = 2
	PortraitChars  = 30
	LandscapeChars = 42
	HoldAfter      = 0.3
)

// splitSentences splits text at whitespace following punctuation [.!?…”\"], matching Python's lookbehind split.
func splitSentences(text string) []string {
	var sentences []string
	var current strings.Builder
	runes := []rune(strings.TrimSpace(text))
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		current.WriteRune(r)
		if strings.ContainsRune(".!?…”\"", r) {
			if i+1 < len(runes) && (runes[i+1] == ' ' || runes[i+1] == '\t' || runes[i+1] == '\n') {
				sentences = append(sentences, strings.TrimSpace(current.String()))
				current.Reset()
				for i+1 < len(runes) && (runes[i+1] == ' ' || runes[i+1] == '\t' || runes[i+1] == '\n') {
					i++
				}
			}
		}
	}
	if current.Len() > 0 {
		if s := strings.TrimSpace(current.String()); s != "" {
			sentences = append(sentences, s)
		}
	}
	return sentences
}

func wrapWords(text string, maxChars int) []string {
	var lines []string
	var current string
	for _, word := range strings.Fields(text) {
		candidate := word
		if current != "" {
			candidate = current + " " + word
		}
		if len(candidate) <= maxChars || current == "" {
			current = candidate
		} else {
			lines = append(lines, current)
			current = word
		}
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

// Wrap splits a narration line into cues of at most two lines, breaking at sentence boundaries.
func Wrap(text string, maxChars, maxLines int) []string {
	if maxChars <= 0 {
		maxChars = MaxChars
	}
	if maxLines <= 0 {
		maxLines = MaxLines
	}
	sentences := splitSentences(text)
	var cues []string
	var pending string

	for _, s := range sentences {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		candidate := s
		if pending != "" {
			candidate = pending + " " + s
		}
		if len(wrapWords(candidate, maxChars)) <= maxLines {
			pending = candidate
			continue
		}
		if pending != "" {
			cues = append(cues, strings.Join(wrapWords(pending, maxChars), "\n"))
		}
		lines := wrapWords(s, maxChars)
		for len(lines) > maxLines {
			cues = append(cues, strings.Join(lines[:maxLines], "\n"))
			lines = lines[maxLines:]
		}
		pending = strings.Join(lines, " ")
	}
	if pending != "" {
		cues = append(cues, strings.Join(wrapWords(pending, maxChars), "\n"))
	}
	return cues
}

// MarginV returns the dynamic bottom margin based on aspect ratio (portrait vs landscape).
func MarginV(width, height int) int {
	if height > width {
		return int(math.Round(float64(height) * 0.18))
	}
	return int(math.Round(float64(height) * 0.10))
}

// FormatTimestamp formats seconds into ASS timestamp format H:MM:SS.cs.
func FormatTimestamp(seconds float64) string {
	return formatTimestamp(seconds)
}

func formatTimestamp(seconds float64) string {
	centis := int(math.Round(seconds * 100))
	if centis < 0 {
		centis = 0
	}
	hours := centis / 360000
	centis %= 360000
	minutes := centis / 6000
	centis %= 6000
	secs := centis / 100
	cs := centis % 100
	return fmt.Sprintf("%d:%02d:%02d.%02d", hours, minutes, secs, cs)
}

// BuildASS produces complete, valid ASS v4.00+ subtitles burned into the video.
func BuildASS(sb *domain.Storyboard, timing *domain.Timeline, width, height int, extras bool) string {
	marginH := int(math.Round(float64(width) * 0.075))
	maxChars := LandscapeChars
	if height > width {
		maxChars = PortraitChars
	}
	fontSize := int(math.Min(
		math.Round(float64(width-2*marginH)/(float64(maxChars)*0.55)),
		math.Round(math.Max(float64(width), float64(height))*0.03),
	))
	outlineSize := int(math.Max(2, math.Round(float64(fontSize)/16.0)))

	styleFormat := "Format: Name, Fontname, Fontsize, PrimaryColour, SecondaryColour, OutlineColour, BackColour, " +
		"Bold, Italic, Underline, StrikeOut, ScaleX, ScaleY, Spacing, Angle, BorderStyle, Outline, Shadow, " +
		"Alignment, MarginL, MarginR, MarginV, Encoding"

	subStyle := fmt.Sprintf("Style: Sub,Arial,%d,&H00FFFFFF,&H00FFFFFF,&H00000000,&H78000000,1,0,0,0,100,100,0,0,1,%d,1,2,%d,%d,%d,1",
		fontSize, outlineSize, marginH, marginH, MarginV(width, height))

	styles := []string{subStyle}
	var events []string

	byID := make(map[string]domain.Shot, len(sb.Shots))
	for _, s := range sb.Shots {
		byID[s.ID] = s
	}

	for _, slot := range timing.Shots {
		shot := byID[slot.ID]
		start := slot.NarrationStart
		dur := slot.NarrationDuration
		if dur <= 0 {
			dur = slot.Duration - 0.8
			if dur <= 0 {
				dur = 1.0
			}
		}
		windowEnd := math.Min(start+dur+HoldAfter, slot.Start+slot.Duration)

		amText := strings.TrimSpace(shot.Narration.Text)
		enText := strings.TrimSpace(shot.Narration.SubtitleEN)

		var formattedText string
		if amText != "" && enText != "" {
			fsAm := int(math.Round(float64(fontSize) * 1.05))
			fsEn := int(math.Round(float64(fontSize) * 0.82))
			formattedText = fmt.Sprintf(`{\fnNyala\fs%d\b1}%s\N{\fnArial\fs%d\b0}%s`, fsAm, amText, fsEn, enText)
		} else if amText != "" {
			formattedText = fmt.Sprintf(`{\fnNyala\b1}%s`, amText)
		} else {
			cues := Wrap(enText, maxChars, MaxLines)
			formattedText = strings.ReplaceAll(strings.Join(cues, `\N`), "\n", `\N`)
		}

		events = append(events, fmt.Sprintf("Dialogue: 0,%s,%s,Sub,,0,0,0,,%s", formatTimestamp(start), formatTimestamp(windowEnd), formattedText))
	}

	if extras {
		cardSize := int(math.Round(math.Min(float64(width), float64(height)) * 0.055))
		cardStyle := fmt.Sprintf("Style: Card,Arial,%d,&H00FFFFFF,&H00FFFFFF,&H00000000,&H00000000,0,0,0,0,100,100,2,0,1,0,0,5,%d,%d,0,1",
			cardSize, marginH, marginH)
		styles = append(styles, cardStyle)

		card := timing.EndCard
		title := sb.Title
		var cardLines []string
		if title != "" {
			cardLines = append(cardLines, fmt.Sprintf(`{\fs%d\b1}%s{\b0\fs%d}`, int(math.Round(float64(cardSize)*1.5)), title, cardSize))
			cardLines = append(cardLines, "")
		}
		cardLines = append(cardLines, sb.EndCard.Text)
		cardContent := `{\fad(400,0)}` + strings.Join(cardLines, `\N`)

		events = append(events, fmt.Sprintf("Dialogue: 2,%s,%s,Card,,0,0,0,,%s",
			formatTimestamp(card.Start), formatTimestamp(card.Start+card.Duration), cardContent))
	}

	var sbText strings.Builder
	sbText.WriteString("[Script Info]\n")
	sbText.WriteString("ScriptType: v4.00+\n")
	sbText.WriteString(fmt.Sprintf("PlayResX: %d\n", width))
	sbText.WriteString(fmt.Sprintf("PlayResY: %d\n", height))
	sbText.WriteString("WrapStyle: 2\n")
	sbText.WriteString("ScaledBorderAndShadow: yes\n\n")

	sbText.WriteString("[V4+ Styles]\n")
	sbText.WriteString(styleFormat + "\n")
	for _, s := range styles {
		sbText.WriteString(s + "\n")
	}
	sbText.WriteString("\n[Events]\n")
	sbText.WriteString("Format: Layer, Start, End, Style, Name, MarginL, MarginR, MarginV, Effect, Text\n")
	for _, e := range events {
		sbText.WriteString(e + "\n")
	}

	return sbText.String()
}
