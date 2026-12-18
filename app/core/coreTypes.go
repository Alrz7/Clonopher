package core

import (
	"clonopher/app/burrow"
	"clonopher/app/config"
	"clonopher/app/providers"
	"clonopher/internal"
	"crypto/rand"
	"sync"
	"time"
)

// payload is a high value load that is carried by a worker;
// each one has its own file, bin, desctiption, etc...
type Payload struct {
	Assets      burrow.Assets
	Head        string
	Dir         *burrow.Directory
	Info        *ObjectInfo
	JevProvider *providers.Provider
	LlmProvider *providers.Provider
	Submit      bool
	Commit      func(dst *burrow.Directory) error
	Status      *Status
}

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

func New(c *config.Config, name, head string, assets []*burrow.Asset, desc string, submit bool, commit func(dst *burrow.Directory) error) (*Payload, error) {
	// need to do the validation here
	dir, ok := burrow.GetFromGlobals(head)
	if !ok {
		var err error
		dir, err = burrow.NewGlobal("", head)
		if err != nil {
			return nil, err
		}
	}

	id := rand.Text()

	defJevProvider, err := c.GetActiveJevProvider()
	if err != nil {
		return nil, err
	}
	defLlmProvider, err := c.GetActiveLlmProvider()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	status := Status{
		Mu:        &sync.RWMutex{},
		Id:        id,
		Name:      name,
		State:     PayloadStateQueued,
		Directory: dir,
		StartedAt: now,
		UpdatedAt: now,
	}

	Payload := Payload{
		Head:   head,
		Assets: assets,
		Info: &ObjectInfo{
			Description: desc,
		},
		Dir:         dir,
		JevProvider: defJevProvider,
		LlmProvider: defLlmProvider,
		Status:      &status,
		Submit:      submit,
		Commit:      commit,
	}
	PDB.Insert(&Payload)
	// Stats.AddNew(id, name, dir)

	return &Payload, nil
}
