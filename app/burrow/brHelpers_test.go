package burrow

import (
	"os"
	"path/filepath"
	"testing"

	"clonopher/internal"
)

// Submit must create the directory once, write the helper file when there is
// info, and be a no-op on the second call.
func TestSubmitWritesOnceAndMarksSubmitted(t *testing.T) {
	dir := New(filepath.Join(t.TempDir(), "New"))
	dir.SetInfo(&DirInfo{Path: dir.Path, Brief: "a brief"})

	if dir.Submited {
		t.Fatal("a freshly created Directory reports Submited = true")
	}
	if err := dir.Submit(); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if !dir.Submited {
		t.Fatal("Submit did not set Submited")
	}
	if _, err := os.Stat(dir.Path); err != nil {
		t.Fatalf("directory was not created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir.Path, internal.HelperFileName)); err != nil {
		t.Fatalf("helper file was not written: %v", err)
	}

	// Remove the helper file; a second Submit must not recreate it.
	helper := filepath.Join(dir.Path, internal.HelperFileName)
	if err := os.Remove(helper); err != nil {
		t.Fatalf("removing helper: %v", err)
	}
	if err := dir.Submit(); err != nil {
		t.Fatalf("second Submit: %v", err)
	}
	if _, err := os.Stat(helper); !os.IsNotExist(err) {
		t.Fatal("second Submit rewrote the helper file, Submited guard did not hold")
	}
}

// An explored directory already exists on disk, so Submit must not write a
// helper file for it even when it carries no Info.
func TestSubmitWithoutInfoOnlyCreatesDir(t *testing.T) {
	dir := New(filepath.Join(t.TempDir(), "NoInfo"))
	if err := dir.Submit(); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	if _, err := os.Stat(dir.Path); err != nil {
		t.Fatalf("directory was not created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir.Path, internal.HelperFileName)); !os.IsNotExist(err) {
		t.Fatal("Submit wrote a helper file without any Info")
	}
}

// An asset must land inside the destination directory under its own base name.
func TestAssetCopyHereUsesBaseName(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "note.md")
	if err := os.WriteFile(src, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}
	dst := New(filepath.Join(base, "dst"))

	a := &Asset{Src: src}
	if err := a.CopyHere(dst); err != nil {
		t.Fatalf("CopyHere: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst.Path, "note.md")); err != nil {
		t.Fatalf("file was not copied under its base name: %v", err)
	}
}

// The staging file is trashed after a successful commit, so a commit must
// either write a copy and leave staging intact (Copy) or consume it (Move).
// A policy that never commits must never reach the cleanup.
func TestCommitLeavesNoWayToLoseTheOnlyCopy(t *testing.T) {
	base := t.TempDir()
	stage := filepath.Join(base, "ClonopherUploads")
	if err := os.MkdirAll(stage, 0755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(stage, "doc.md")
	if err := os.WriteFile(src, []byte("payload"), 0644); err != nil {
		t.Fatal(err)
	}

	dst := New(filepath.Join(base, "Dest"))
	if err := (Assets{{Src: src}}).CopyAll(dst); err != nil {
		t.Fatalf("CopyAll: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dst.Path, "doc.md")); err != nil {
		t.Fatalf("destination copy missing: %v", err)
	}
	if _, err := os.Stat(src); err != nil {
		t.Fatalf("CopyAll must leave the staging file for the cleanup step: %v", err)
	}

	if err := (Assets{{Src: src}}).MoveAll(dst); err != nil {
		t.Fatalf("MoveAll: %v", err)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatal("MoveAll must consume the staging file")
	}
}
