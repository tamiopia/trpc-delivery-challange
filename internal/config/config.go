package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

var (
	envMu     sync.RWMutex
	envLoaded bool
	envStore  = make(map[string]string)
)

var secretWords = []string{"key", "token", "secret", "password", "authorization"}

// LoadEnv reads a .env file and loads its variables.
func LoadEnv(path string) error {
	envMu.Lock()
	defer envMu.Unlock()

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			envLoaded = true
			return nil
		}
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			k := strings.TrimSpace(parts[0])
			v := strings.TrimSpace(parts[1])
			v = strings.Trim(v, `"'`)
			envStore[k] = v
			if os.Getenv(k) == "" {
				_ = os.Setenv(k, v)
			}
		}
	}
	envLoaded = true
	return scanner.Err()
}

// RequireEnv retrieves an environment variable or returns an error.
func RequireEnv(name string) (string, error) {
	envMu.Lock()
	if !envLoaded {
		envMu.Unlock()
		_ = LoadEnv(".env")
		envMu.Lock()
	}
	envMu.Unlock()

	val := strings.TrimSpace(os.Getenv(name))
	if val == "" {
		envMu.RLock()
		val = strings.TrimSpace(envStore[name])
		envMu.RUnlock()
	}
	if val == "" {
		return "", fmt.Errorf("missing %s in .env (see .env.example)", name)
	}
	return val, nil
}

// HasEnv returns true if the environment variable is present and non-empty.
func HasEnv(name string) bool {
	_, err := RequireEnv(name)
	return err == nil
}

// GetEnv retrieves an environment variable with a default fallback.
func GetEnv(name, fallback string) string {
	val, err := RequireEnv(name)
	if err != nil || val == "" {
		return fallback
	}
	return val
}

// MaskSecrets masks dictionary values whose keys contain sensitive words.
func MaskSecrets(val any) any {
	switch v := val.(type) {
	case map[string]any:
		masked := make(map[string]any, len(v))
		for k, item := range v {
			isSecret := false
			lowerKey := strings.ToLower(k)
			for _, w := range secretWords {
				if strings.Contains(lowerKey, w) {
					isSecret = true
					break
				}
			}
			if isSecret {
				masked[k] = "***"
			} else {
				masked[k] = MaskSecrets(item)
			}
		}
		return masked
	case []any:
		masked := make([]any, len(v))
		for i, item := range v {
			masked[i] = MaskSecrets(item)
		}
		return masked
	default:
		return val
	}
}

// RelPath returns path formatted relative to the repository root with forward slashes.
func RelPath(root, path string) string {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return filepath.Base(path)
	}
	return filepath.ToSlash(rel)
}
