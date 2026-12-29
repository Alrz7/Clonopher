package burrow

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInspectRoot(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Root")
	sub := filepath.Join(root, "Sub")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	if _, err := NewRoot("inspect-test", root); err != nil {
		t.Fatalf("NewRoot: %v", err)
	}

	// whole root: one level of children
	tree, err := InspectRoot("inspect-test", "", 1)
	if err != nil {
		t.Fatalf("InspectRoot: %v", err)
	}
	if tree.Name != filepath.Base(root) {
		t.Errorf("root name = %v, want %v", tree.Name, filepath.Base(root))
	}
	if len(tree.Children) != 1 || tree.Children[0].Name != "Sub" {
		t.Fatalf("children = %v, want [Sub]", tree.Children)
	}

	// relative sub-path, no children needed
	tree, err = InspectRoot("inspect-test", "Sub", 0)
	if err != nil {
		t.Fatalf("InspectRoot(Sub): %v", err)
	}
	if tree.Path != sub {
		t.Errorf("sub path = %v, want %v", tree.Path, sub)
	}

	// an unknown relative path errors instead of panicking
	if _, err := InspectRoot("inspect-test", "Nope", 1); err == nil {
		t.Error("unknown relative path should return an error")
	}

	// a raw path also works as a head
	tree, err = InspectRoot(root, "", 0)
	if err != nil {
		t.Fatalf("InspectRoot(raw path): %v", err)
	}
	if tree.Path != root {
		t.Errorf("raw head path = %v, want %v", tree.Path, root)
	}
}
