package config

import (
	"clonopher/internal"
	"path/filepath"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
	"github.com/knadh/koanf/v2"
	yml "go.yaml.in/yaml/v3"
)

// ---------- < Main Functions > ------------
func (c *Config) Setup(configDir string) (bool, error) {
	DefaultConfigFilePath := filepath.Join(configDir, internal.ConfigFileName)

	pair := internal.BinPair{Path: DefaultConfigFilePath,
		GetByte: func() ([]byte, error) {
			c.Init(configDir)
			return yml.Marshal(c)
		}}

	err := pair.InitIfNotExists()
	if err != nil {
		return false, err
	}

	if pair.Res {
		err = K.Load(
			file.Provider(DefaultConfigFilePath), yaml.Parser())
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

	for title, prv := range c.JevProviders.All {
		if prv.Name == "" {
			prv.Name = title
		}
	}
	for title, prv := range c.LlmProviders.All {
		if prv.Name == "" {
			prv.Name = title
		}
	}
	return true, nil
}

// ------- <Default Config> ------
var K = koanf.New(".")
var Default = Config{
	App:          &App{Roots: map[string]string{}},
	Api:          &ApiOptions{},
	Cli:          &CliOptions{},
	JevProviders: &ProviderOptions{},
	LlmProviders: &ProviderOptions{},
}

func (c *Config) Init(AppConfigDir string) {
	defaultRoots := internal.DefaultRoots()

	var defaultUploadDir string
	if downloads, ok := defaultRoots["Downloads"]; ok {
		defaultUploadDir = filepath.Join(downloads, internal.UploadDirName)

	}
	c.App = &App{
		Env:              "Development",
		Version:          "v0.1.3",
		AppConfigDir:     AppConfigDir,
		Roots:            defaultRoots,
		DefaultRoot:      "",
		DefaultUploadDir: defaultUploadDir,
		RunMode:          internal.ApiMode,
		ActionPolicy:     internal.PlcNotify,
	}
	c.Api = &ApiOptions{
		Port: 6520,
	}
	c.Cli = &CliOptions{
		LogLevel: "all",
	}
	c.JevProviders = &ProviderOptions{}
	c.LlmProviders = &ProviderOptions{}
}
