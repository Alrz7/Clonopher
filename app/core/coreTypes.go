package core

import (
	"clonopher/app/burrow"
	"clonopher/app/providers"
	"clonopher/internal"
	"sync"
)

// payload is a high value load that is carried by a worker;
// each one has its own file, bin, desctiption, etc...
type Payload struct {
	Assets    burrow.Assets
	Head      string
	Dir       *burrow.Directory
	Info      *ObjectInfo
	Providers providers.ProviderPack
	Submit    bool
	Commit    CommitFunc
	Status    *Status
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
	// AddRoots     bool                    `yaml:"add_roots_to_Criteria" koanf:"add_roots_to_criteria"`
	// Power        float64                 `yaml:"-" koanf:"-"`
}

type CstmCriteria struct {
	Description string `yaml:"description" koanf:"description"`
	ActionTitle string `yaml:"action" koanf:"action"`
	Action      Action `yaml:"-" koanf:"-"`
}

type ObjectInfo struct {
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
	// Config       string              `json:"config"` // we Have To specify which it optional and which is essensial, and we better specify a lowlevel and high level tag to each one lows are direct ones and highs are auto generateds
	Config       string        `json:"-"`
	Name         string        `json:"name"`
	Head         string        `json:"head"`
	Description  string        `json:"description"`
	Assets       []string      `json:"assets"`
	ActionPolicy string        `json:"ActionPolicy"`
	Submit       *bool         `json:"submit"`
	Commit       string        `json:"commit"`
	CommitFunc   CommitFunc    `json:"-"`
	JevProvider  string        `json:"jevProvider"`
	LlmProvider  string        `json:"llmProvider"`
	JevModel     string        `json:"jevModel"`
	LlmModel     string        `json:"llmModel"`
}
type PayloadInputs []*PayloadInput
