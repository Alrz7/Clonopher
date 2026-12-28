package config

import (
	"clonopher/app/providers"
	"clonopher/internal"
	"clonopher/internal/loggy"
	"sync"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
	"github.com/knadh/koanf/v2"
	yml "go.yaml.in/yaml/v3"
)

// ---------- < Main Functions > ------------
func (c *Config) Setup(path string) (bool, error) {
	configDir, configPath, err := internal.PreparePaths(path)
	if err != nil {
		return false, err
	}
	c.ConfigPath = configPath

	pair := internal.BinPair{Path: configPath,
		GetByte: func() ([]byte, error) {
			c.SetDefaultValues(configDir)
			return yml.Marshal(c)
		}}

	err = pair.InitIfNotExists()
	if err != nil {
		return false, err
	}

	if pair.Res {
		err = K.Load(
			file.Provider(configPath), yaml.Parser())
		if err != nil {
			return false, err
		}
		err = K.Unmarshal("", c)
		if err != nil {
			return false, err
		}

	} else {
		err = K.Load(
			structs.Provider(c, "koanf"), nil)
		if err != nil {
			return false, err
		}
	}

	c.applyProviderDefaults()
	return true, nil
}

// applyDefaultRetry makes retry settings written once under provider options
// apply to every provider that does not override them itself.
func applyDefaultRetry(p *providers.Provider, def loggy.Retryer) {
	if p == nil || p.Retry.MaxAttempts != 0 || len(p.Retry.Retryables) != 0 {
		return
	}
	p.Retry = def
}

// ------- <Default Config> ------
// the goal is to have multiple configs within a list but for now, a single default config is enough.
var K = koanf.New(".")
var Default = Config{
	App:          &App{Roots: map[string]string{}},
	Api:          &ApiOptions{},
	Cli:          &CliOptions{},
	JevProviders: &ProviderOptions{},
	LlmProviders: &ProviderOptions{},
}
var DefaultMu = sync.RWMutex{}
