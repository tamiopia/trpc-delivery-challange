package storage_test

import (
	"os"
	"path/filepath"
	"testing"

	"the-lions-share/internal/storage"
)

func TestCanonicalJSON_DeterminismAndKeySorting(t *testing.T) {
	map1 := map[string]any{
		"z": 100,
		"a": "hello",
		"m": map[string]any{
			"beta":  2,
			"alpha": 1,
		},
	}

	map2 := map[string]any{
		"a": "hello",
		"m": map[string]any{
			"alpha": 1,
			"beta":  2,
		},
		"z": 100,
	}

	bytes1, err := storage.CanonicalJSON(map1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	bytes2, err := storage.CanonicalJSON(map2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if string(bytes1) != string(bytes2) {
		t.Fatalf("canonical JSON mismatch:\n1: %s\n2: %s", string(bytes1), string(bytes2))
	}

	expected := `{"a":"hello","m":{"alpha":1,"beta":2},"z":100}`
	if string(bytes1) != expected {
		t.Errorf("expected %s, got %s", expected, string(bytes1))
	}
}

func TestCanonicalJSON_NoHTMLEscaping(t *testing.T) {
	payload := map[string]string{
		"text": "<p>Hello & 'world'</p>",
	}

	data, err := storage.CanonicalJSON(payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := `{"text":"<p>Hello & 'world'</p>"}`
	if string(data) != expected {
		t.Errorf("expected %s, got %s", expected, string(data))
	}
}

func TestCacheKey_FileHashInclusion(t *testing.T) {
	tmpDir := t.TempDir()
	filePath := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(filePath, []byte("some audio content"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	key1, err := storage.CacheKey("stage1", "v1", map[string]any{"arg": 42}, []string{filePath})
	if err != nil {
		t.Fatalf("failed to compute key1: %v", err)
	}

	// Change file content
	if err := os.WriteFile(filePath, []byte("modified audio content"), 0644); err != nil {
		t.Fatalf("failed to rewrite test file: %v", err)
	}

	key2, err := storage.CacheKey("stage1", "v1", map[string]any{"arg": 42}, []string{filePath})
	if err != nil {
		t.Fatalf("failed to compute key2: %v", err)
	}

	if key1 == key2 {
		t.Fatalf("cache keys should differ when input file changes, got same key %s", key1)
	}
}

func TestAtomicWriteAndMeta(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "sample.bin")
	content := []byte("binary payload")
	key := "abc123hash"

	if err := storage.WriteOutput(outPath, content, key, map[string]any{"note": "test"}); err != nil {
		t.Fatalf("failed to write output: %v", err)
	}

	if !storage.IsCached(outPath, key) {
		t.Fatalf("expected output to be cached with key %s", key)
	}

	if storage.IsCached(outPath, "different_key") {
		t.Fatalf("should not be cached with a different key")
	}
}
