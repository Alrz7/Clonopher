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
