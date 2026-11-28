package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
)

// SHA256File returns the lowercase hex SHA-256 digest of a file on disk.
func SHA256File(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hasher := sha256.New()
	buf := make([]byte, 1024*1024)
	if _, err := io.CopyBuffer(hasher, file, buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

// CanonicalJSON marshals an object into compact JSON with sorted map keys and unescaped HTML characters.
func CanonicalJSON(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	data := buf.Bytes()
	// Strip trailing newline added by Encoder
	if len(data) > 0 && data[len(data)-1] == '\n' {
		data = data[:len(data)-1]
	}
	return data, nil
}

// CacheKey computes the deterministic SHA-256 key matching Python's cache_key().
func CacheKey(stage, version string, payload any, inputFiles []string) (string, error) {
	inputs := make([]string, 0, len(inputFiles))
	for _, p := range inputFiles {
		h, err := SHA256File(p)
		if err != nil {
			return "", err
		}
		inputs = append(inputs, h)
	}

	material := map[string]any{
		"stage":   stage,
		"version": version,
		"payload": payload,
		"inputs":  inputs,
	}

	canonical, err := CanonicalJSON(material)
	if err != nil {
		return "", err
	}

	hash := sha256.Sum256(canonical)
	return hex.EncodeToString(hash[:]), nil
}
