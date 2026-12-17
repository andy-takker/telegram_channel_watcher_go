package state

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFileStorePersistsAcrossInstances(t *testing.T) {
	path := filepath.Join(t.TempDir(), "last_seen.json")

	s, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	if got := s.Get(); got != 0 {
		t.Fatalf("initial Get = %d, want 0", got)
	}
	s.Set(42)

	reopened, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore (reopen): %v", err)
	}
	if got := reopened.Get(); got != 42 {
		t.Fatalf("Get after reopen = %d, want 42", got)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Fatalf("temporary file left behind: %v", err)
	}
}

func TestFileStoreIgnoresCorruptFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "last_seen.json")
	if err := os.WriteFile(path, []byte("not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	s, err := NewFileStore(path)
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	if got := s.Get(); got != 0 {
		t.Fatalf("Get = %d, want 0", got)
	}
}
