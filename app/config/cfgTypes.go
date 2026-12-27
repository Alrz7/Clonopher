package config

import (
	"clonopher/app/providers"
	"clonopher/internal/loggy"
)

type Config struct {
	App          *App             `koanf:"app"`
	Api          *ApiOptions      `koanf:"api"`
	Cli          *CliOptions      `koanf:"-"`
	JevProviders *ProviderOptions `koanf:"jev_providers"`
	LlmProviders *ProviderOptions `koanf:"llm_providers"`
}

type App struct {
	Roots              map[string]string `koanf:"roots"`
	DefaultRoot        string            `koanf:"default_root"`
	AppConfigDir       string            `koanf:"config_dir"`
	DefaultUploadDir   string            `koanf:"default_upload_dir"`
	Version            string            `koanf:"version"`
	Env                string            `koanf:"env"`
	RunMode            string            `koanf:"run_mode"`
	ActionPolicy       string            `koanf:"action_policy"`
	RootExploringDepth int               `koanf:"root_exploring_depth"`
}

type ProviderOptions struct {
	All            map[string]*providers.Provider `koanf:"all"`
	ActiveProvider string                         `koanf:"active_provider"`
	ActiveModel    string                         `koanf:"active_model"`
	Retryer        loggy.Retryer                  `koanf:"retryer"`
}

type CliOptions struct {
	LogLevel string
}
type ApiOptions struct {
	Port int `koanf:"port"`
}

func CheckSelectedConfig(title string) *Config {
	// default only, for now.
	return &Default
}

func (c *Config) GetActiveJevProvider() (*providers.Provider, error) {
	provider, ok := c.JevProviders.All[c.JevProviders.ActiveProvider]
	if !ok {
		return nil, loggy.Sayf("Active-JevProvider <%v> Is NOT initiated inside configs...", c.JevProviders.ActiveProvider)
	}
	return provider, nil
}
func (c *Config) GetActiveLlmProvider() (*providers.Provider, error) {
	provider, ok := c.LlmProviders.All[c.LlmProviders.ActiveProvider]
	if !ok {
		return nil, loggy.Sayf("Active-LlmProvider <%v> Is NOT initiated inside configs...", c.LlmProviders.ActiveProvider)
	}
	return provider, nil
}

func (p *ProviderOptions) GetModel(model, provider string) (*providers.Provider, string, error) {
	if Has(provider) {
		prv, ok := p.HasProvider(provider)
		if !ok {
			return nil, "", loggy.Sayf("provider %v was not found!", provider)
		}
		model, ok := prv.HasModel(model)
		if ok {
			return prv, model, nil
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

func (p *ProviderOptions) CheckSelectedOptions(provider, model string) (*providers.Provider, string, error) {
	switch {
	case Has(model):
		return p.GetModel(model, provider)

	case Has(provider) && !Has(model):
		prv, ok := p.HasProvider(provider)
		if ok {
			return prv, p.ActiveModel, nil
		}
		return nil, "", loggy.Sayf("provider %v was not found!", provider)

	default:
		prv, ok := p.HasProvider(p.ActiveProvider)
		if ok {
			model, ok := prv.HasModel(model)
			if ok {
				return prv, model, nil
			}
			return nil, model, loggy.Sayf("provider %v does Not have a model called %v", provider, model)
		}
		return nil, "", loggy.Sayf("active-Provider [%v] was not Found in Provider-list", p.ActiveProvider)
	}
}

func Has(s string) bool {
	return s != ""
}
