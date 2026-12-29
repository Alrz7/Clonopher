package burrow

import (
	"clonopher/internal/loggy"
	"path/filepath"
	"slices"
	"strings"
)

// DirBrief is a read-only snapshot of one directory for inspection:
// what it is called, where it lives, its stored brief, and its sub-tree.
type DirBrief struct {
	Name     string     `json:"name" jsonschema:"Directory name."`
	Path     string     `json:"path" jsonschema:"Absolute path of the directory."`
	Brief    string     `json:"brief,omitempty" jsonschema:"Stored description, when the directory has one."`
	Explored bool       `json:"explored" jsonschema:"Whether the directory was explored (children are known)."`
	Children []DirBrief `json:"children,omitempty" jsonschema:"Child directories, when within the requested depth."`
}

// InspectRoot returns the sub-tree of a root: either the whole root when
// relPath is empty, or the sub-directory at the relative path. depth caps
// how many child levels are included. Directories are explored on demand so
// briefs and children are filled in.
func InspectRoot(head, relPath string, depth int) (*DirBrief, error) {
	dir, err := CheckSelectedRoot(head)
	if err != nil {
		return nil, err
	}

	relPath = strings.TrimSpace(filepath.ToSlash(relPath))
	for _, part := range strings.Split(relPath, "/") {
		if part == "" || part == "." {
			continue
		}
		if part == ".." {
			return nil, loggy.Say("relative path must not contain '..'")
		}

		dir.Mu.RLock()
		child, ok := dir.Children[part]
		dir.Mu.RUnlock()
		if !ok {
			return nil, loggy.Sayf("directory %v was not found under %v", part, dir.Path)
		}
		dir = child
	}

	return dir.BriefTree(depth)
}

// BriefTree builds the DirBrief sub-tree for one directory, exploring it
// first so children and info are known. Recursion holds no locks across
// calls to avoid blocking other readers for the whole walk.
func (d *Directory) BriefTree(depth int) (*DirBrief, error) {
	if !d.IsExplored() {
		if err := d.Explore(); err != nil {
			return nil, err
		}
	}

	d.Mu.RLock()
	node := DirBrief{
		Name:     filepath.Base(d.Path),
		Path:     d.Path,
		Explored: d.Explored,
	}
	if d.Info != nil {
		node.Brief = d.Info.Brief
	}

	var children []*Directory
	if depth > 0 {
		for name, child := range d.Children {
			if child == nil {
				continue
			}
			node.Children = append(node.Children, DirBrief{Name: name, Path: child.Path})
			children = append(children, child)
		}
	}
	d.Mu.RUnlock()

	for i, child := range children {
		sub, err := child.BriefTree(depth - 1)
		if err != nil {
			return nil, err
		}
		node.Children[i] = *sub
	}

	slices.SortFunc(node.Children, func(a, b DirBrief) int {
		return strings.Compare(a.Name, b.Name)
	})

	return &node, nil
}
