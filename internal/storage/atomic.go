package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"
)

// MetaPath returns the sidecar .meta.json path for an output file.
func MetaPath(outputPath string) string {
	dir := filepath.Dir(outputPath)
	base := filepath.Base(outputPath)
	return filepath.Join(dir, base+".meta.json")
}

// IsCached returns true if output exists, is non-empty, and has a matching valid key in its .meta.json.
func IsCached(outputPath, expectedKey string) bool {
	info, err := os.Stat(outputPath)
	if err != nil || info.Size() == 0 {
		return false
	}
	metaFile := MetaPath(outputPath)
	data, err := os.ReadFile(metaFile)
	if err != nil {
		return false
	}
	var record struct {
		Key string `json:"key"`
	}
	if err := json.Unmarshal(data, &record); err != nil {
		return false
	}
	return record.Key == expectedKey
}

// MarkOutput records the cache key and metadata alongside an existing output file.
func MarkOutput(outputPath, key string, meta map[string]any) error {
	record := make(map[string]any, len(meta)+2)
	record["key"] = key
	record["written"] = time.Now().UTC().Format(time.RFC3339)
	for k, v := range meta {
		record[k] = v
	}

	data, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(MetaPath(outputPath), data, 0644)
}

// WriteOutput writes file contents atomically via a temporary file and records its metadata.
func WriteOutput(outputPath string, data []byte, key string, meta map[string]any) error {
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	// Remove any stale meta first
	_ = os.Remove(MetaPath(outputPath))

	// Write to .tmp file
	tmpPath := filepath.Join(dir, filepath.Base(outputPath)+".tmp")
	if err := os.WriteFile(tmpPath, data, 0644); err != nil {
		return err
	}

	// Rename into place
	if err := os.Rename(tmpPath, outputPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}

	return MarkOutput(outputPath, key, meta)
}
