package internal

import (
	"clonopher/internal/loggy"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/adrg/xdg"
	"github.com/spf13/fileflow"
)

const (
	ConfgDirName   = "clonopher"
	ClsDirName     = "classifiers"
	ActionsDirName = "actions"
	UploadDirName  = "ClonopherUploads"
)

func SetAppDir() (string, error) {
	baseConfigDir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	configDir := filepath.Join(baseConfigDir, ConfgDirName)
	clsDir := filepath.Join(configDir, ClsDirName)
	ActionDir := filepath.Join(configDir, ActionsDirName)

	for _, dir := range []string{configDir, clsDir, ActionDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return "", err
		}
	}

	return configDir, nil
}

func IsDir(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, loggy.Sayf("invalid path %q: %w", path, err)
	}
	return info.IsDir(), nil
}

func IsFile(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, loggy.Sayf("invalid path %q: %w", path, err)
	} else if !fileflow.Exists(path) {
		return false, loggy.Sayf("file <%v> is not defined or accessble!", path)
	}
	return info.Mode().IsRegular(), nil
}

type BinPair struct {
	Path    string
	Byte    []byte
	GetByte func() ([]byte, error)
	Res     bool
}

func (pair *BinPair) InitIfNotExists() error {
	_, err := os.Stat(pair.Path)

	switch {
	case err == nil:
		pair.Res = true
		return nil

	case errors.Is(err, fs.ErrNotExist):
		var B []byte

		switch {
		case pair.Byte != nil:
			B = pair.Byte

		case pair.GetByte != nil:
			B, err = pair.GetByte()
			if err != nil {
				return loggy.Sayf("failed to get Bytes for <%v> while initiating UnExisting file, err: %v", pair.Path, err.Error())
			}

		default:
			return loggy.Sayf("empty byte in pair while initiating for UnExisting file <%v>", pair.Path)
		}

		err = os.WriteFile(pair.Path, B, 0600)
		if err != nil {
			return loggy.Sayf("failed to Initite UnExisting file <%v>, err: %v", pair.Path, err.Error())
		}

	default:
		return err
	}
	return nil

}

func DefaultRoots() map[string]string {
	return map[string]string{
		"Desktop":   xdg.UserDirs.Desktop,
		"Downloads": xdg.UserDirs.Download,
		"Documents": xdg.UserDirs.Documents,
		"Videos":    xdg.UserDirs.Videos,
		"Pictures":  xdg.UserDirs.Pictures,
		"Music":     xdg.UserDirs.Music,
		"Public":    xdg.UserDirs.PublicShare,
		"Templates": xdg.UserDirs.Templates,
	}
}

func PreparePaths(path string) (string, string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return "", "", loggy.Sayf("invalid path %q: %w", path, err)
	}
	if info.IsDir() {
		return path, filepath.Join(path, ConfigFileName), nil
	}
	return filepath.Dir(path), path, nil
}
