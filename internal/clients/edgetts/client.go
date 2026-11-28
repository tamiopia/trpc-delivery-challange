package edgetts

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"the-lions-share/internal/domain"
	"the-lions-share/internal/media"
)

var geminiToEdgeVoice = map[string]string{
	"Sulafat": "am-ET-MekdesNeural",
	"Fenrir":  "am-ET-AmehaNeural",
	"Charon":  "am-ET-AmehaNeural",
	"Orus":    "am-ET-AmehaNeural",
	"Puck":    "am-ET-AmehaNeural",
}

// Synthesize requests speech from Microsoft Edge Neural TTS and converts to 24 kHz mono 16-bit WAV.
func Synthesize(ctx context.Context, text, voice string) ([]byte, error) {
	edgeVoice := voice
	if !strings.Contains(voice, "Neural") {
		if mapped, ok := geminiToEdgeVoice[voice]; ok {
			edgeVoice = mapped
		} else {
			edgeVoice = "am-ET-AmehaNeural"
		}
	}

	tmpDir, err := os.MkdirTemp("", "edgetts_*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmpDir)

	mp3File := filepath.Join(tmpDir, "take.mp3")
	wavFile := filepath.Join(tmpDir, "take.wav")

	// Execute edge-tts CLI tool with full DRM handling
	cmd := exec.CommandContext(ctx, "edge-tts",
		"--text", text,
		"--voice", edgeVoice,
		"--rate=-4%",
		"--write-media", mp3File,
	)

	out, err := cmd.CombinedOutput()
	if err != nil {
		return nil, &domain.RetryableError{Message: fmt.Sprintf("edge-tts failed: %s (%v)", string(out), err)}
	}

	info, err := os.Stat(mp3File)
	if err != nil || info.Size() == 0 {
		return nil, &domain.RetryableError{Message: "edge-tts returned empty audio"}
	}

	// Convert MP3 to 24 kHz mono 16-bit WAV via FFmpeg
	_, err = media.RunFFmpeg(ctx, []string{"-i", mp3File, "-ar", "24000", "-ac", "1", "-c:a", "pcm_s16le", wavFile}, false, "")
	if err != nil {
		return nil, err
	}

	return os.ReadFile(wavFile)
}
