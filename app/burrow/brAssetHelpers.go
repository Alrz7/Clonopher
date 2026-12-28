package burrow

import (
	"crypto/rand"
	"path/filepath"
	"sync"
)

func GenAssetByGroup(src []string) (Assets, string) {
	var assets Assets
	if len(src) == 0 {
		return assets, ""
	}
	name := filepath.Base(src[0])
	nameRunes := []rune(name)

	if len(nameRunes) > 35 {
		name = string(nameRunes[:35]) + "..."
	}
	for _, src := range src {
		asset := Asset{
			Mu:       &sync.RWMutex{},
			ID:       rand.Text(),
			FileName: name,
			Src:      src,
			Status:   StgActive,
		}
		assets = append(assets, &asset)
	}
	return assets, name
}
