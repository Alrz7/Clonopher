package burrow

import (
	"clonopher/app/config"
	"clonopher/internal/loggy"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Directory struct {
	Mu       *sync.RWMutex         `yaml:"-"`
	Submited bool                  `yaml:"-"`
	Explored bool                  `yaml:"-"`
	Path     string                `yaml:"path"`
	Children map[string]*Directory `yaml:"children"`
	Files    []string              `yaml:"existingFiles"`
	Info     *DirInfo              `yaml:"info"`
}

type InfoProvider struct {
	Provider string `yaml:"provider" json:"provider"`
	Model    string `yaml:"model" json:"model"`
}

type DirInfo struct {
	DirId     string        `yaml:"dir_id" json:"dirId"`
	Path      string        `yaml:"path" json:"path"`
	CreatedAt time.Time     `yaml:"created_at" json:"created_at"`
	UpdatedAt time.Time     `yaml:"updated_at" json:"updated_at"`
	Version   int           `yaml:"version" json:"version"`
	Brief     string        `yaml:"brief" json:"brief"`
	Creator   *InfoProvider `yaml:"creator,omitempty" json:"creator,omitempty"`
	Modifier  *InfoProvider `yaml:"modifier,omitempty" json:"modifier,omitempty"`
}

type DirBase struct {
	Mu  *sync.RWMutex
	All map[string]*Directory
}

func New(path string) *Directory {
	new := &Directory{
		Path:     path,
		Children: map[string]*Directory{},
		Mu:       &sync.RWMutex{},
	}
	new.AddToAll()
	return new
}

// new with options...

var DB = DirBase{
	Mu:  &sync.RWMutex{},
	All: make(map[string]*Directory),
}

func (d *Directory) AddToAll() {
	DB.Mu.Lock()
	defer DB.Mu.Unlock()
	DB.All[d.Path] = d
}

func GetFromAll(path string) (*Directory, bool) {
	DB.Mu.RLock()
	defer DB.Mu.RUnlock()
	res, ok := DB.All[path]
	return res, ok
}

func (d *Directory) IsExplored() bool {
	d.Mu.RLock()
	defer d.Mu.RUnlock()
	return d.Explored
}

// ----< Roots >----

var Roots = DirBase{
	Mu:  &sync.RWMutex{},
	All: make(map[string]*Directory),
}

func (d *Directory) SetAsRoot(title string) error {
	Roots.Mu.Lock()
	defer Roots.Mu.Unlock()
	if title == "" {
		var err error
		title, err = filepath.Abs(filepath.Clean(d.Path))
		if err != nil {
			return err
		}
	}
	Roots.All[title] = d
	return nil
}

func NewRoot(title, path string) (*Directory, error) {
	info, err := os.Stat(path)
	head := New(path)
	if err != nil {
		switch {
		case os.IsNotExist(err):
			err := head.Submit()
			if err != nil {
				return nil, err
			}
		default:
			return nil, loggy.Sayf("invalid path %q: %v", path, err)
		}
	} else if !info.IsDir() {
		return nil, loggy.Sayf("invalid path %q is not a valid directory", path)
	}

	head.Submited = true
	err = head.SetAsRoot(title)
	if err != nil {
		return nil, err
	}
	err = head.ExploreByDepth(config.Default.App.RootExploringDepth)
	if err != nil {
		return nil, err
	}
	return head, nil
}

func GetFromRoots(title string) (*Directory, bool) {
	Roots.Mu.RLock()
	defer Roots.Mu.RUnlock()
	res, ok := Roots.All[title]
	return res, ok
}

func GetAllRoots() map[string]*Directory {
	res := make(map[string]*Directory)
	Roots.Mu.RLock()
	defer Roots.Mu.RUnlock()
	maps.Copy(res, Roots.All)
	return res
}

func CheckSelectedRoot(head string) (*Directory, error) {
	dir, ok := GetFromRoots(head)
	if !ok {
		var err error
		dir, err = NewRoot("", head)
		if err != nil {
			return nil, err
		}
	}
	return dir, nil
}

func (d *Directory) GetFilesAsPaths() []string {
	var res []string
	d.Mu.RLock()
	defer d.Mu.RUnlock()
	for _, file := range d.Files {
		res = append(res, filepath.Join(d.Path, file))
	}
	return res
}
