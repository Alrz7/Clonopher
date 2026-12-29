package providers

import (
	"clonopher/internal/helpers"
	"clonopher/internal/loggy"
)

type Provider struct {
	Name        string        `koanf:"name"`
	Url         string        `koanf:"url"`
	Models      []string      `koanf:"models"`
	ApiKey      string        `koanf:"api_key,omitempty"`
	ActiveModel string        `koanf:"active_model,omitempty"`
	Retry       loggy.Retryer `koanf:"retry"`
	QaLimit     int           `koanf:"question_limit"`
	CrtLimit    int           `koanf:"criteria_limit"`
	// InputLimit caps how much extracted file content (in characters, per
	// file) is fed to the LLM when payload info is inferred from content.
	// Lower it for weaker models; see MinInputLimit.
	InputLimit int `koanf:"input_limit"`
	// AdditionalHeaders map[string]string `koanf:"headers"`
}

const (
	// DefaultInputLimit fits headings plus a few meaningful chunks of a
	// typical document.
	DefaultInputLimit = 1500
	// MinInputLimit is the smallest useful content budget: below it the
	// extracted text is smaller than the per-file wrapper, so the LLM would
	// mostly be working from filenames alone.
	MinInputLimit = 300
)

type ProviderPack struct {
	JevProvider *Provider
	JevModel    string
	LlmProvider *Provider
	LlmModel    string
}

type JevQaTypes string

const (
	JevQAChoice JevQaTypes = "choice"
	JevQAScore  JevQaTypes = "score"
	JevQANoul   JevQaTypes = "noul"
)

type JevQuestion struct {
	Type         JevQaTypes        `json:"type"`
	Instructions string            `json:"instructions"`
	Criteria     map[string]string `json:"criteria,omitempty"`
}

type JevAnswer struct {
	Type          JevQaTypes         `json:"type"`
	Choice        string             `json:"choice,omitempty"`
	Noul          *float64           `json:"noul,omitempty"`
	Score         *float64           `json:"score,omitempty"`
	Probabilities map[string]float64 `json:"probabilities,omitempty"`
	Confidence    float64            `json:"confidence,omitempty"`
}

type JevRequest struct {
	Provider  *Provider              `json:"-"`
	Model     string                 `json:"model"`
	State     string                 `json:"state"`
	Questions map[string]JevQuestion `json:"questions"`
}

type JevResponse struct {
	Model   string               `json:"model"`
	Answers map[string]JevAnswer `json:"answers"`
	Usage   struct {
		InputTokens  int `json:"input_tokens"`
		OutputTokens int `json:"output_tokens"`
	} `json:"usage"`
}

type LlmMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type LlmFunction struct {
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type LlmTool struct {
	Type     string      `json:"type"`
	Function LlmFunction `json:"function"`
}

type LlmRequest struct {
	Provider   *Provider    `json:"-"`
	Model      string       `json:"model"`
	Stream     bool         `json:"stream"`
	Messages   []LlmMessage `json:"messages"`
	Tools      []LlmTool    `json:"tools,omitempty"`
	ToolChoice string       `json:"tool_choice,omitempty"`
}

func (r JevResponse) IsValid() bool {
	return r.Model != "" && len(r.Answers) > 0
}

func (p *Provider) HasModel(model string) (string, bool) {
	if helpers.IsOneOfs(model, p.Models) {
		return model, true
	}
	return "", false
}
