package config

import (
	"clonopher/app/providers"
	"clonopher/internal"
	"clonopher/internal/loggy"
	"path/filepath"
	"time"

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

	pair := internal.BinPair{Path: configPath,
		GetByte: func() ([]byte, error) {
			c.Init(configDir)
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

	for title, prv := range c.JevProviders.All {
		if prv.Name == "" {
			prv.Name = title
		}
		applyDefaultRetry(prv, c.JevProviders.Retryer)
	}
	for title, prv := range c.LlmProviders.All {
		if prv.Name == "" {
			prv.Name = title
		}
		applyDefaultRetry(prv, c.LlmProviders.Retryer)
	}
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
	c.JevProviders = &ProviderOptions{Retryer: defaultRetryer()}
	c.LlmProviders = &ProviderOptions{Retryer: defaultRetryer()}
}

// defaultRetryer is what a fresh config gets: retry transient network and
// server-side failures, keep 4xx permanent.
func defaultRetryer() loggy.Retryer {
	return loggy.Retryer{
		MaxAttempts: 3,
		Delay:       time.Second,
		Retryables: []loggy.ErTp{
			loggy.ErrHttpDoError,
			loggy.ErrNetworkConn,
			loggy.ErrDNSResolution,
			loggy.ErrConnRefused,
			loggy.ErrConnReset,
			loggy.ErrConnTimeout,
			loggy.ErrTLSShake,
			loggy.ErrTimeout,
			loggy.ErrRateLimited,
			loggy.ErrUnavailable,
			loggy.ErrInternalServer,
		},
	}
}
