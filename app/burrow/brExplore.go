package burrow

import (
	"io/fs"
	"math"
	"path/filepath"
)

func (s *Directory) Explore() error {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	if s.Explored {
		return nil
	}

	err := filepath.WalkDir(s.Path, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		isDir := d.IsDir()
		if isDir {
			if ShouldSkip(d.Name()) {
				return filepath.SkipDir
			}
			if path != s.Path {
				root := New(path)
				root.Submited = true
				err = root.ReadHelperFile()
				if err != nil {
					return err
				}
				s.addRootLocked(d.Name(), root)
				return filepath.SkipDir
			} else {
				err = s.readHelperFileLocked()
				if err != nil {
					return err
				}
			}
		} else {
			if d.Type().IsRegular() {
				s.addFileLocked(d.Name())
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.Explored = true
	s.Submited = true
	return nil
}

/*
Pre-Explores an Directory, its mainly used for Roots(Heads)
depth == 0 --> only explores Head itself
depth < 0  --> explores till end (every sub-Directories)
*/
func (d *Directory) ExploreByDepth(depth int) error {
	if depth < 0 {
		// negative means explore the whole tree; recurse until it runs out.
		depth = math.MaxInt
	}
	err := d.Explore()
	if err != nil {
		return err
	}
	if depth == 0 || d.Children == nil {
		return nil
	}
	for _, child := range d.Children {
		if child == nil {
			continue
		}
		err := child.ExploreByDepth(depth - 1)
		if err != nil {
			return err
		}
	}
	return nil
}
