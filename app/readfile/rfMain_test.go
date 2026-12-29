package readfile

import (
	"clonopher/app/burrow"
	"clonopher/app/providers"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestGetInfoInputLimit(t *testing.T) {
	prv := &providers.Provider{InputLimit: 10}
	_, err := GetInfo(context.Background(), prv, "model", burrow.Assets{})
	if err == nil || !strings.Contains(err.Error(), "below the minimum") {
		t.Fatalf("expected below-minimum error, got %v", err)
	}

	// Unset limit falls back to the default and passes validation; the
	// LLM call then fails on the fake provider, which proves validation
	// let it through.
	prv.InputLimit = 0
	_, err = GetInfo(context.Background(), prv, "model", burrow.Assets{})
	if err != nil && strings.Contains(err.Error(), "below the minimum") {
		t.Fatalf("unset limit should use the default, got %v", err)
	}
}

func TestExtractFile(t *testing.T) {
	dir := t.TempDir()

	t.Run("plain text truncated to budget", func(t *testing.T) {
		path := filepath.Join(dir, "notes.txt")
		long := strings.Repeat("word ", 100)
		if err := os.WriteFile(path, []byte(long), 0o644); err != nil {
			t.Fatal(err)
		}
		fe := extractFile(path, 20)
		if fe.Extraction != extractTruncated || !fe.Truncated {
			t.Errorf("expected truncated, got %q truncated=%v", fe.Extraction, fe.Truncated)
		}
		if n := utf8.RuneCountInString(fe.Content); n > 20 {
			t.Errorf("content exceeds budget: %d runes", n)
		}
		if fe.FileType != "txt" {
			t.Errorf("file_type = %q, want txt", fe.FileType)
		}
	})

	t.Run("plain text fits budget", func(t *testing.T) {
		path := filepath.Join(dir, "short.txt")
		if err := os.WriteFile(path, []byte("hello"), 0o644); err != nil {
			t.Fatal(err)
		}
		fe := extractFile(path, 500)
		if fe.Extraction != extractFull || fe.Truncated {
			t.Errorf("expected full, got %q truncated=%v", fe.Extraction, fe.Truncated)
		}
		if fe.Content != "hello" {
			t.Errorf("content = %q, want hello", fe.Content)
		}
	})

	t.Run("binary sniffed as unavailable", func(t *testing.T) {
		path := filepath.Join(dir, "image.png")
		if err := os.WriteFile(path, []byte{0x89, 0x50, 0x4E, 0x47, 0x00, 0x01, 0x02}, 0o644); err != nil {
			t.Fatal(err)
		}
		fe := extractFile(path, 500)
		if fe.Extraction != extractUnavailable || fe.Content != "" {
			t.Errorf("expected unavailable, got %q content=%q", fe.Extraction, fe.Content)
		}
	})

	t.Run("extensionless text still contributes", func(t *testing.T) {
		path := filepath.Join(dir, "Makefile")
		if err := os.WriteFile(path, []byte("all:\n\techo hi\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		fe := extractFile(path, 500)
		if fe.Extraction != extractFull {
			t.Errorf("expected full, got %q", fe.Extraction)
		}
	})
}
