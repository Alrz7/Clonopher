package core

import (
	"clonopher/app/burrow"
	"clonopher/app/config"
	"clonopher/app/providers"
	"clonopher/internal"
	"clonopher/internal/helpers"
	"clonopher/internal/loggy"
	"context"
	"crypto/rand"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// ----- Payloads -----

func (p PayloadInputs) Generate() ([]*Payload, error) {
	var res []*Payload
	for _, inp := range p {
		payload, err := inp.Generate()
		if err != nil {
			return res, err
		}
		res = append(res, payload)
	}
	return res, nil
}

func (p PayloadInput) Generate() (*Payload, error) {
	config.DefaultMu.RLock()
	defer config.DefaultMu.RUnlock()

	config := config.CheckSelectedConfig(p.Config)

	dir, err := burrow.CheckSelectedRoot(p.Head)
	if err != nil {
		return nil, err
	}
	id := rand.Text()

	jevProvider, jevModel, err := config.JevProviders.CheckSelectedOptions(internal.Jev, p.JevProvider, p.JevModel)
	if err != nil {
		return nil, err
	}
	llmProvider, llmModel, err := config.LlmProviders.CheckSelectedOptions(internal.Llm, p.LlmProvider, p.LlmModel)
	if err != nil {
		return nil, err
	}

	// pre-built assets (API staging flow) win over raw paths
	var assets burrow.Assets
	if p.ParsedAssets != nil {
		assets = p.ParsedAssets
	} else {
		var fallback string
		assets, fallback = burrow.GenAssetByGroup(p.Assets)
		if p.Name == "" {
			p.Name = fallback
		}
	}

	submit, commit, err := CheckSelectedPolicys(assets, p.Submit, p.Commit, p.ActionPolicy, p.CommitFunc)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	status := Status{
		Mu:        &sync.RWMutex{},
		Id:        id,
		Name:      p.Name,
		State:     PayloadStateQueued,
		Directory: dir,
		StartedAt: now,
		UpdatedAt: now,
	}

	Payload := Payload{
		Head:   p.Head,
		Assets: assets,
		Info: &ObjectInfo{
			Description: p.Description,
		},
		Dir: dir,
		Providers: providers.ProviderPack{
			JevProvider: jevProvider,
			LlmProvider: llmProvider,
			JevModel:    jevModel,
			LlmModel:    llmModel,
		},
		Status: &status,
		Submit: submit,
		Commit: commit,
	}
	PDB.Insert(&Payload)
	// Stats.AddNew(id, name, dir)

	return &Payload, nil
}

// ---- classifiers ----
func (c *ClsConfig) LoadExistingClassifiers(dir string) error {
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			name := d.Name()
			if strings.Contains(name, ".cls.yaml") {
				b, err := os.ReadFile(path)
				if err != nil {
					return err
				}
				var newLoad ClsConfig
				err = yaml.Unmarshal(b, &newLoad)
				if err != nil {
					return err
				}

				for clsTitle, cls := range newLoad.Classifiers {
					for crtName, crt := range cls.Criteria {
						action, exists := DefaultActions.GetAction(crt.ActionTitle)
						if !exists {
							return loggy.Sayf("Action %v was Not Defined!, classifier: %v / criteria: %v", crt.ActionTitle, clsTitle, crtName)
						}
						crt.Action = action
					}
				}

				for clsTitle, cls := range newLoad.Classifiers {
					cls.Name = clsTitle
					if _, ok := c.Classifiers[cls.Name]; ok {
						loggy.AddNewf(loggy.PdLWarn, "a classifier called '%v' already exists!, rename the second one here in [%v] to prevent overwrite!", name, path)
					}
					c.Classifiers[cls.Name] = cls
				}
			}
		}
		return nil
	})
	return err
}

func (p *Payload) SelectRelevantClassifiers(c *ClsConfig) (*releventCls, error) {
	state := p.GetState()
	req := providers.JevRequest{
		Provider:  p.Providers.JevProvider,
		Model:     p.Providers.JevModel,
		State:     state,
		Questions: map[string]providers.JevQuestion{},
	}

	for clsTitle, cls := range c.Classifiers {
		if clsTitle == ClsDefault.Name {
			continue
		}
		req.Questions[clsTitle] = providers.JevQuestion{
			Type: providers.JevQANoul,
			Instructions: fmt.Sprintf(
				"Is classifier %q relevant to classifying the current payload?\nBrief: %s",
				clsTitle,
				cls.Brief,
			), Criteria: map[string]string{
				"true":  "yes this classifier is relevent and can be used for this payload",
				"false": "No this classifier is NOT relevent and can NOT be used for this payload",
			},
		}
	}

	var relvs releventCls

	if len(req.Questions) > 0 {

		sctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()

		resp, err := req.ComparedSend(sctx)
		if err != nil {
			return nil, err
		}

		for clsTitle, res := range resp.Answers {
			cls, ok := c.Classifiers[clsTitle]
			if !ok || cls == nil {
				return nil, loggy.Sayf("classifier '%v' was not defined", clsTitle)
			}
			if cls.Name == ClsDefault.Name {
				continue
			}
			if res.Noul == nil {
				return nil, loggy.Sayf("nil answer for classifier: '%v'", clsTitle)
			}
			// loggy.AddNewf(*res.Noul, "cls", clsTitle)
			if *res.Noul < 0.5 {
				continue
			}
			relvs = append(relvs, struct {
				Cls   *Classifier
				Power float64
			}{Cls: cls, Power: *res.Noul})
		}
	}

	if len(relvs) == 0 {
		var fallback = struct {
			Cls   *Classifier
			Power float64
		}{Power: 1.0}

		customDefault, ok := c.Classifiers[ClsDefault.Name]
		if ok {
			fallback.Cls = customDefault
		} else {
			fallback.Cls = &ClsDefault
		}
		relvs = append(relvs, fallback)
	}

	return &relvs, nil
}

func (p *Payload) GetState() string {
	p.Dir.Mu.RLock()
	defer func() {
		p.Dir.Mu.RUnlock()
	}()

	infoOptions := helpers.InfoOptions{
		&helpers.InfoOption{Info: `Current directory %v Target file: %v`, Options: []any{p.Dir.Path, p.Status.Name}},

		&helpers.InfoOption{Info: `File Info: %v`, Options: []any{p.Info.Render()}},

		&helpers.InfoOption{Info: `Current directory info: %v`, Options: []any{p.Dir.Info.Render()}},

		&helpers.InfoOption{Info: `Representative files in current directory: %v`, Options: []any{p.Dir.Files}},

		&helpers.InfoOption{Info: `Available child directories (sub-directories): %v`, Options: []any{slices.Sorted(maps.Keys(p.Dir.Children))}},
	}
	return infoOptions.ConcatIfExists()
}

func (p *Payload) SetNext(next *burrow.Directory) {
	p.ShiftDir(next) // this saves last record so it should be called first!
	p.Dir = next
}

func (p *Payload) LogRelevents(r *releventCls) {
	var res = "relevent classifiers:"
	for _, relv := range *r {
		res += fmt.Sprintf(" <name: %v, power: %v>", relv.Cls.Name, relv.Power)
	}
	if len(*r) == 0 {
		p.ShiftNewWarn("no relevnt classifiers was selected for this payload")
		return
	}
	p.ShiftNewInfo(res)
}

func (p *Payload) SubmitDestination() error {
	for _, node := range p.Status.Road {
		err := node.Submit()
		if err != nil {
			return err
		}
	}
	err := p.Dir.Submit()
	if err != nil {
		return err
	}
	return nil
}

func ApplyDefaultPolicy(assets burrow.Assets, actionPolicy string) (submit bool, commit CommitFunc, err error) {
	switch actionPolicy {
	case internal.PlcNone:
		// dry run: decide a destination but never submit or commit
	case internal.PlcCopy:
		submit = true
		commit = assets.CopyAll
	case internal.PlcMove:
		submit = true
		commit = assets.MoveAll
	case internal.PlcNotify:
		submit = true
	default:
		return false, nil, loggy.Sayf("unknown action policy %q, expected none, copy, move or notify", actionPolicy)
	}
	return submit, commit, nil
}

func CheckSelectedPolicys(assets burrow.Assets, submit *bool, commit, actionPolicy string, commitFunc CommitFunc) (bool, CommitFunc, error) {
	switch {
	case submit != nil && commit != "":
		// here we set the selected commit title as actionPolicy to be selected as the right case in ApplyDefaultPolicy
		_, commit, err := ApplyDefaultPolicy(assets, commit)
		return *submit, commit, err

	case submit != nil && commitFunc != nil:
		return *submit, commitFunc, nil

	default:
		return ApplyDefaultPolicy(assets, actionPolicy)
	}
}
