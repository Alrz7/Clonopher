package burrow

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewRootCreatesMissingDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "brand-new-root")
	dir, err := NewRoot("brand-new-root", path)
	if err != nil {
		t.Fatal(err)
	}
	if dir.Path != path {
		t.Errorf("got path %q, want %q", dir.Path, path)
	}
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		t.Errorf("directory was not created on disk: %v", err)
	}
}