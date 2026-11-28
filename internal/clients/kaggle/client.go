package kaggle

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"the-lions-share/internal/config"
	"the-lions-share/internal/domain"
)

const (
	PollInterval    = 30 * time.Second
	MaxDroppedPolls = 10
	MaxScriptBytes  = 900000
)

type Client struct{}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) kaggleEnv() ([]string, error) {
	username, err := config.RequireEnv("KAGGLE_USERNAME")
	if err != nil {
		return nil, &domain.ConfigError{Message: err.Error()}
	}
	token, err := config.RequireEnv("KAGGLE_API_TOKEN")
	if err != nil {
		token, err = config.RequireEnv("KAGGLE_KEY")
		if err != nil {
			return nil, &domain.ConfigError{Message: "missing KAGGLE_API_TOKEN or KAGGLE_KEY in .env"}
		}
	}

	env := os.Environ()
	env = append(env, fmt.Sprintf("KAGGLE_USERNAME=%s", username))
	env = append(env, fmt.Sprintf("KAGGLE_API_TOKEN=%s", token))
	env = append(env, fmt.Sprintf("KAGGLE_KEY=%s", token))
	return env, nil
}

func (c *Client) runCLI(ctx context.Context, args []string) (string, error) {
	env, err := c.kaggleEnv()
	if err != nil {
		return "", err
	}

	// Prefer direct kaggle executable, then uvx wrapper
	var cmd *exec.Cmd
	if _, err := exec.LookPath("kaggle"); err == nil {
		cmd = exec.CommandContext(ctx, "kaggle", args...)
	} else if _, err := exec.LookPath("uvx"); err == nil {
		fullArgs := append([]string{"--with", "six", "kaggle@latest"}, args...)
		cmd = exec.CommandContext(ctx, "uvx", fullArgs...)
	} else {
		return "", &domain.ConfigError{Message: "neither 'kaggle' nor 'uvx' was found on PATH"}
	}

	cmd.Env = env
	out, err := cmd.CombinedOutput()
	outputStr := strings.TrimSpace(string(out))
	if err != nil {
		return outputStr, &domain.ProviderError{
			Message: fmt.Sprintf("kaggle %s failed: %s", strings.Join(args, " "), outputStr),
			Cause:   err,
		}
	}
	return outputStr, nil
}

// Push uploads a Python script as a Kaggle private kernel and starts it.
func (c *Client) Push(ctx context.Context, slug, scriptPath string) (string, error) {
	username, _ := config.RequireEnv("KAGGLE_USERNAME")
	ref := fmt.Sprintf("%s/%s", username, slug)

	tmpDir, err := os.MkdirTemp("", "kaggle_push_*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(tmpDir)

	scriptData, err := os.ReadFile(scriptPath)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "job.py"), scriptData, 0644); err != nil {
		return "", err
	}

	metadata := map[string]any{
		"id":                  ref,
		"title":               slug,
		"code_file":           "job.py",
		"language":            "python",
		"kernel_type":         "script",
		"is_private":          true,
		"enable_gpu":          true,
		"enable_internet":     true,
		"dataset_sources":     []string{},
		"competition_sources": []string{},
		"kernel_sources":      []string{},
		"model_sources":       []string{},
	}
	metaBytes, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(tmpDir, "kernel-metadata.json"), metaBytes, 0644); err != nil {
		return "", err
	}

	out, err := c.runCLI(ctx, []string{"kernels", "push", "-p", tmpDir})
	if err != nil {
		return "", err
	}
	if strings.Contains(strings.ToLower(out), "error") && !strings.Contains(strings.ToLower(out), "successfully") {
		return "", &domain.ProviderError{Message: fmt.Sprintf("kaggle push refused: %s", out)}
	}
	return ref, nil
}

// Status returns the current status string (queued, running, complete, error, cancel).
func (c *Client) Status(ctx context.Context, ref string) (string, error) {
	out, err := c.runCLI(ctx, []string{"kernels", "status", ref})
	if err != nil {
		return "", err
	}
	lower := strings.ToLower(out)
	for _, word := range []string{"complete", "error", "cancel", "running", "queued"} {
		if strings.Contains(lower, word) {
			return word, nil
		}
	}
	return lower, nil
}

// Wait blocks until the kernel run finishes or times out.
func (c *Client) Wait(ctx context.Context, ref string, timeout time.Duration) (float64, error) {
	started := time.Now()
	dropped := 0

	for {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		default:
		}

		elapsed := time.Since(started)
		if elapsed > timeout {
			return elapsed.Minutes(), &domain.ProviderError{Message: fmt.Sprintf("kaggle job %s timed out after %v", ref, timeout)}
		}

		state, err := c.Status(ctx, ref)
		if err != nil {
			dropped++
			if dropped > MaxDroppedPolls {
				return elapsed.Minutes(), &domain.ProviderError{Message: fmt.Sprintf("lost contact with Kaggle polling %s: %v", ref, err)}
			}
			time.Sleep(PollInterval)
			continue
		}
		dropped = 0

		if state == "complete" {
			return elapsed.Minutes(), nil
		}
		if state == "error" || state == "cancel" {
			return elapsed.Minutes(), &domain.ProviderError{Message: fmt.Sprintf("kaggle job %s ended with status '%s'", ref, state)}
		}

		time.Sleep(PollInterval)
	}
}

// Download brings all files produced by the kernel into the specified directory.
func (c *Client) Download(ctx context.Context, ref, intoDir string) error {
	if err := os.MkdirAll(intoDir, 0755); err != nil {
		return err
	}
	_, err := c.runCLI(ctx, []string{"kernels", "output", ref, "-p", intoDir})
	return err
}

// RunScriptJob embeds the manifest into the script template, pushes, waits, and downloads the output.
func (c *Client) RunScriptJob(ctx context.Context, slug, templatePath string, manifest any, workDir string, start bool, timeout time.Duration) (string, map[string]any, error) {
	username, _ := config.RequireEnv("KAGGLE_USERNAME")
	ref := fmt.Sprintf("%s/%s", username, slug)
	downloadDir := filepath.Join(workDir, "output")

	if start {
		_ = os.RemoveAll(workDir)
		if err := os.MkdirAll(workDir, 0755); err != nil {
			return "", nil, err
		}

		manifestJSON, err := json.Marshal(manifest)
		if err != nil {
			return "", nil, err
		}
		encoded := base64.StdEncoding.EncodeToString(manifestJSON)

		source, err := os.ReadFile(templatePath)
		if err != nil {
			return "", nil, err
		}
		sourceStr := string(source)
		marker := `MANIFEST_B64 = ""`
		if !strings.Contains(sourceStr, marker) {
			return "", nil, &domain.ConfigError{Message: fmt.Sprintf("%s has no MANIFEST_B64 line to fill in", filepath.Base(templatePath))}
		}
		filledScript := strings.Replace(sourceStr, marker, fmt.Sprintf(`MANIFEST_B64 = "%s"`, encoded), 1)

		scriptFile := filepath.Join(workDir, "job.py")
		if err := os.WriteFile(scriptFile, []byte(filledScript), 0644); err != nil {
			return "", nil, err
		}

		if len(filledScript) > MaxScriptBytes {
			return "", nil, &domain.ProviderError{Message: fmt.Sprintf("job script is %.2f MB; Kaggle limit is ~1MB", float64(len(filledScript))/1e6)}
		}

		fmt.Printf("  kaggle: pushed %s; waiting for the GPU\n", slug)
		if _, err := c.Push(ctx, slug, scriptFile); err != nil {
			return "", nil, err
		}
	} else {
		fmt.Printf("  kaggle: collecting the job already pushed as %s\n", slug)
		_ = os.RemoveAll(downloadDir)
	}

	minutes, err := c.Wait(ctx, ref, timeout)
	if err != nil {
		return "", nil, err
	}

	if err := c.Download(ctx, ref, downloadDir); err != nil {
		return "", nil, err
	}

	facts := map[string]any{
		"job_minutes": minutes,
		"job":         slug,
		"collected":   !start,
	}
	return downloadDir, facts, nil
}
