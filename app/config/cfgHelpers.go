package config

import (
	"clonopher/app/providers"
	"clonopher/internal"
	"clonopher/internal/loggy"
	"encoding/json"
	"path/filepath"
	"time"

	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/providers/structs"
	"github.com/knadh/koanf/v2"
)

func (c *Config) SetDefaultValues(AppConfigDir string) {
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

func (c *Config) ToJSON() ([]byte, error) {
	k := koanf.New(".")

	if err := k.Load(structs.Provider(c, "koanf"), nil); err != nil {
		return nil, err
	}

	return json.MarshalIndent(k.Raw(), "", "  ")
}

func (c *Config) Reload(newPath string) error {
	DefaultMu.Lock()
	defer DefaultMu.Unlock()

	var err error
	configPath := c.ConfigPath
	if Has(newPath) {
		_, configPath, err = internal.PreparePaths(newPath)
		if err != nil {
			return err
		}
	}

	next := &Config{}
	next.SetDefaultValues(filepath.Dir(configPath))

	k := koanf.New(".")

	// Load defaults first.
	if err := k.Load(structs.Provider(next, "koanf"), nil); err != nil {
		return err
	}

	// Override defaults with file values.
	if err := k.Load(file.Provider(configPath), yaml.Parser()); err != nil {
		return err
	}

	if err := k.Unmarshal("", next); err != nil {
		return err
	}

	next.ConfigPath = configPath
	next.applyProviderDefaults()

	// Apply only after successful loading.
	*c = *next
	K = k

	return nil
}

func (c *Config) applyProviderDefaults() {
	for title, prv := range c.JevProviders.All {
		if prv == nil {
			continue
		}

		if prv.Name == "" {
			prv.Name = title
		}

		applyDefaultRetry(prv, c.JevProviders.Retryer)
	}

	for title, prv := range c.LlmProviders.All {
		if prv == nil {
			continue
		}

		if prv.Name == "" {
			prv.Name = title
		}

		applyDefaultRetry(prv, c.LlmProviders.Retryer)
	}
}

func CheckSelectedConfig(title string) *Config {
	// default only, for now.
	return &Default
}

func (p *ProviderOptions) GetDefaultOptions(tp string) (*providers.Provider, string, error) {
	if !Has(p.ActiveProvider) {
		return nil, "", loggy.Sayf("No %v-provider was specified directly, and no active %v-provider was found in the configuration.", tp, tp)
	}
	
	if !Has(p.ActiveModel) {
		return nil, "", loggy.Sayf("No %v-Model was specified directly, and no active %v-Model was found in the configuration.", tp, tp)
	}

	prv, ok := p.HasProvider(p.ActiveProvider)
	if ok {
		model, ok := prv.HasModel(p.ActiveModel)
		if ok {
			return prv, model, nil
		}
		return nil, "", loggy.Sayf("active-%v-provider %v does Not have a model called %v", tp, p.ActiveProvider, model)
	}
	return nil, "", loggy.Sayf("%v-provider %v was not found!", tp, p.ActiveProvider)
}

func (p *ProviderOptions) GetModel(tp, model, provider string) (*providers.Provider, string, error) {
	if Has(provider) {
		prv, ok := p.HasProvider(provider)
		if !ok {
			return nil, "", loggy.Sayf("provider %v was not found!", provider)
		}
		_, ok = prv.HasModel(model)
		if ok {
			return prv, model, nil
		} else if !Has(model) {
			return nil, "", loggy.Sayf("no model was selected for %v | selected-%v-provider: %v, selected-%v-model: [empty]!.", provider, tp, provider, tp)
		}
		return nil, "", loggy.Sayf("provider %v does Not have a model called %v", provider, model)
	}

	for _, prv := range p.All {
		model, ok := prv.HasModel(model)
		if ok {
			return prv, model, nil
		}
	}
	return nil, "", loggy.Sayf("model %v was not found under any provider", model)
}

func (p *ProviderOptions) HasProvider(provider string) (*providers.Provider, bool) {
	prv, ok := p.All[provider]
	return prv, ok
}

func (p *ProviderOptions) CheckSelectedOptions(tp string, provider, model string) (*providers.Provider, string, error) {
	if Has(model) || Has(provider) {
		return p.GetModel(tp, model, provider)
	}
	return p.GetDefaultOptions(tp)
}

func Has(s string) bool {
	return s != ""
}
