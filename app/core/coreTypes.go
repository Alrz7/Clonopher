package core

import (
	"clonopher/app/burrow"
	"clonopher/app/providers"
	"clonopher/internal"
	"context"
	"sync"
)

// payload is a high value load that is carried by a worker;
// each one has its own file, bin, desctiption, etc...
type Payload struct {
	Assets    burrow.Assets
	Head      string
	Dir       *burrow.Directory
	Info      *Info
	Providers providers.ProviderPack
	Submit    bool
	Commit    CommitFunc
	Status    *Status
	// Classifiers holds the relevant classifiers selected for this payload.
	Classifiers *releventCls

	Ctx    context.Context
	Cancel context.CancelFunc
}
type CommitFunc func(dst *burrow.Directory) error
type Payloads struct {
	Mu  *sync.RWMutex
	All map[string]*Payload
}

var PDB = Payloads{
	Mu:  &sync.RWMutex{},
	All: map[string]*Payload{},
}

func (db *Payloads) Insert(p *Payload) {
	db.Mu.Lock()
	defer db.Mu.Unlock()
	db.All[p.Status.Id] = p
}

// Remove drops a payload from the database, used when generation fails
// after the payload was already inserted (e.g. Info inference errors), so
// a payload that never gets served does not linger in the db.
func (db *Payloads) Remove(id string) {
	db.Mu.Lock()
	defer db.Mu.Unlock()
	delete(db.All, id)
}

type ClsConfig struct {
	Classifiers map[string]*Classifier `yaml:"classifiers"`
}

type releventCls []struct {
	Cls   *Classifier
	Power float64
}

type Classifier struct {
	Name         string                   `yaml:"-" koanf:"-"` // its the cls.title thats important, not the key/title inside map
	Type         providers.JevQaTypes     `yaml:"type" koanf:"type"`
	Instructions string                   `yaml:"instructions" koanf:"instructions"`
	Brief        string                   `yaml:"brief" koanf:"brief"`
	Criteria     map[string]*CstmCriteria `yaml:"criteria" koanf:"criteria"`
	// Generate carries optional overrides for Clonopher's generative (LLM)
	// steps; empty fields fall back to the built-in defaults.
	Generate *ClsGenerate `yaml:"generate,omitempty" koanf:"generate"`
	// AddRoots     bool                    `yaml:"add_roots_to_Criteria" koanf:"add_roots_to_criteria"`
	// Power        float64                 `yaml:"-" koanf:"-"`
}

// ClsGenerate holds optional system-prompt overrides for the two LLM-driven
// directory steps. Example in a .cls.yaml classifier:
//
//	generate:
//	  infer_prompt: "..."   // describes an existing directory (InferDirInfo)
//	  compose_prompt: "..." // proposes a new directory (NewDirectoryWithInfo)
type ClsGenerate struct {
	// InferPrompt overrides the prompt used to describe an existing directory.
	InferPrompt string `yaml:"infer_prompt,omitempty" koanf:"infer_prompt"`
	// ComposePrompt overrides the prompt used to propose a new directory's
	// name and brief.
	ComposePrompt string `yaml:"compose_prompt,omitempty" koanf:"compose_prompt"`
}

type CstmCriteria struct {
	Description string `yaml:"description" koanf:"description"`
	ActionTitle string `yaml:"action" koanf:"action"`
	Action      Action `yaml:"-" koanf:"-"`
}

type Info struct {
	Description string            `json:"description"`
	Options     internal.Envelope `json:"options"`
}
type Options struct {
	ActionPolicy string
}

var ExistingCls = ClsConfig{
	Classifiers: map[string]*Classifier{},
}

type Action interface {
	Run(p *Payload) (bool, error)
	Body() *ActionBody
}

type ActionBody struct {
	Name        string              `koanf:"name"`
	Type        internal.ActionType `koanf:"type"`
	Description string              `koanf:"description"`
	Reserve     bool                `koanf:"reserve"`
}
type ActionDefinition struct {
	Type   internal.ActionType `koanf:"type"`
	Action internal.Envelope   `koanf:"action"`
}
type ActionConfig map[string]Action

type PayloadInput struct {
	// Internal-only fields
	Config       string        `json:"-"`
	CommitFunc   CommitFunc    `json:"-"`
	ParsedAssets burrow.Assets `json:"-"`

	// Required direct inputs
	Name         string   `json:"name" jsonschema:"[DIRECT] Required payload name."`
	Head         string   `json:"head" jsonschema:"[DIRECT] Required payload heading."`
	Description  string   `json:"description" jsonschema:"[DIRECT] Required description of the payload."`
	Assets       []string `json:"assets" jsonschema:"[DIRECT] Required list of asset file paths."`
	ActionPolicy string   `json:"actionPolicy" jsonschema:"[DIRECT] Required policy controlling how actions are handled."`

	// Optional direct overrides
	Submit *bool  `json:"submit,omitempty" jsonschema:"[OPTIONAL] Whether to submit the payload immediately. Omit to use the default behavior."`
	Commit string `json:"commit,omitempty" jsonschema:"[OPTIONAL] Custom commit message or value. Omit to use the default behavior."`

	// Optional auto-resolved overrides
	JevProvider string `json:"jevProvider,omitempty" jsonschema:"[OPTIONAL] Override the JEV provider. If omitted, Clonopher resolves it automatically."`
	LlmProvider string `json:"llmProvider,omitempty" jsonschema:"[OPTIONAL] Override the LLM provider. If omitted, Clonopher resolves it automatically."`
	JevModel    string `json:"jevModel,omitempty" jsonschema:"[OPTIONAL] Override the JEV model. If omitted, Clonopher resolves it automatically."`
	LlmModel    string `json:"llmModel,omitempty" jsonschema:"[OPTIONAL] Override the LLM model. If omitted, Clonopher resolves it automatically."`
}

type PayloadInputs []*PayloadInput
