package storage

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"

	"the-lions-share/internal/config"
)

var runLogMu sync.Mutex

// LogRun appends a single attempt execution line to runs.jsonl with secret masking.
func LogRun(record map[string]any, logPath string) error {
	runLogMu.Lock()
	defer runLogMu.Unlock()

	dir := filepath.Dir(logPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	line := make(map[string]any, len(record)+1)
	line["ts"] = time.Now().UTC().Format(time.RFC3339)
	for k, v := range config.MaskSecrets(record).(map[string]any) {
		line[k] = v
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(line); err != nil {
		return err
	}

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.Write(buf.Bytes())
	return err
}
