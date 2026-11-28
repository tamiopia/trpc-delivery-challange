package media

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"the-lions-share/internal/domain"
)

var durationRegex = regexp.MustCompile(`Duration:\s*(\d+):(\d+):(\d+(?:\.\d+)?)`)

// ToolPath searches for the named binary on PATH and standard Windows WinGet locations.
func ToolPath(name string) (string, error) {
	if path, err := exec.LookPath(name); err == nil {
		return path, nil
	}

	// Windows fallback locations
	if os.Getenv("LOCALAPPDATA") != "" {
		localApp := os.Getenv("LOCALAPPDATA")
		linkPath := filepath.Join(localApp, "Microsoft", "WinGet", "Links", name+".exe")
		if _, err := os.Stat(linkPath); err == nil {
			return linkPath, nil
		}

		packagesPattern := filepath.Join(localApp, "Microsoft", "WinGet", "Packages", "Gyan.FFmpeg*", "*", "bin", name+".exe")
		matches, err := filepath.Glob(packagesPattern)
		if err == nil && len(matches) > 0 {
			return matches[0], nil
		}
	}

	return "", &domain.ConfigError{Message: fmt.Sprintf("%s was not found on PATH. Install FFmpeg and try again.", name)}
}

// RunFFmpeg runs ffmpeg with args. Returns stderr when capture is true.
func RunFFmpeg(ctx context.Context, args []string, capture bool, cwd string) (string, error) {
	tool, err := ToolPath("ffmpeg")
	if err != nil {
		return "", err
	}

	fullArgs := append([]string{"-hide_banner", "-nostdin", "-y"}, args...)
	cmd := exec.CommandContext(ctx, tool, fullArgs...)
	if cwd != "" {
		cmd.Dir = cwd
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	runErr := cmd.Run()
	if runErr != nil {
		lines := strings.Split(strings.TrimSpace(stderr.String()), "\n")
		tailCount := 12
		if len(lines) < tailCount {
			tailCount = len(lines)
		}
		tail := strings.Join(lines[len(lines)-tailCount:], "\n")
		return "", &domain.ProviderError{Message: fmt.Sprintf("ffmpeg failed:\n%s", tail), Cause: runErr}
	}

	if capture {
		return stderr.String(), nil
	}
	return "", nil
}

// ProbeDuration reads the media duration in seconds via ffprobe or ffmpeg.
func ProbeDuration(ctx context.Context, path string) (float64, error) {
	ffprobe, err := ToolPath("ffprobe")
	if err == nil {
		cmd := exec.CommandContext(ctx, ffprobe, "-v", "error", "-show_entries", "format=duration",
			"-of", "default=noprint_wrappers=1:nokey=1", path)
		out, runErr := cmd.Output()
		if runErr == nil && len(strings.TrimSpace(string(out))) > 0 {
			val, parseErr := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
			if parseErr == nil {
				return val, nil
			}
		}
	}

	// Fallback to ffmpeg -i parsing
	ffmpeg, err := ToolPath("ffmpeg")
	if err != nil {
		return 0, err
	}
	cmd := exec.CommandContext(ctx, ffmpeg, "-hide_banner", "-i", path)
	out, _ := cmd.CombinedOutput()
	match := durationRegex.FindStringSubmatch(string(out))
	if len(match) != 4 {
		return 0, &domain.ProviderError{Message: fmt.Sprintf("could not read duration of %s", path)}
	}

	h, _ := strconv.Atoi(match[1])
	m, _ := strconv.Atoi(match[2])
	s, _ := strconv.ParseFloat(match[3], 64)
	return float64(h*3600+m*60) + s, nil
}

// SmallJPEG scales an image down to at most `longest` pixels on its longest edge.
func SmallJPEG(ctx context.Context, inputPath string, longest int) ([]byte, error) {
	tmpDir, err := os.MkdirTemp("", "small_jpeg_*")
	if err != nil {
		return os.ReadFile(inputPath)
	}
	defer os.RemoveAll(tmpDir)

	target := filepath.Join(tmpDir, "small.jpg")
	filter := fmt.Sprintf("scale='if(gt(iw,ih),min(%d,iw),-2)':'if(gt(iw,ih),-2,min(%d,ih))'", longest, longest)
	_, err = RunFFmpeg(ctx, []string{"-i", inputPath, "-vf", filter, "-q:v", "3", target}, false, "")
	if err != nil {
		return os.ReadFile(inputPath)
	}
	return os.ReadFile(target)
}
