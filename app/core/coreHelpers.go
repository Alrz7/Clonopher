package core

import (
	"clonopher/app/burrow"
	"clonopher/app/config"
	"clonopher/app/providers"
	"clonopher/app/readfile"
	"clonopher/internal"
	"clonopher/internal/loggy"
	"context"
	"crypto/rand"
	"encoding/json"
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

	ctx, Cancel := context.WithCancel(context.Background())
	Payload := Payload{
		Ctx:    ctx,
		Cancel: Cancel,
		Head:   p.Head,
		Assets: assets,
		Info: &Info{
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

	// No description provided: infer one from the assets' content.
	if p.Description == "" {
		desc, err := readfile.GetInfo(Payload.Ctx, llmProvider, llmModel, assets)
		if err != nil {
			// The payload is already in the PDB: drop it on a generation
			// failure so a never-served payload does not linger as queued.
			Payload.Cancel()
			PDB.Remove(Payload.Status.Id)
			return nil, err
		}
		Payload.Info.Description = desc
	}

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

		sctx, cancel := context.WithTimeout(p.Ctx, 6*time.Minute)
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
		relvs = append(relvs, struct {
			Cls   *Classifier
			Power float64
		}{Cls: defaultClassifier(c), Power: 1.0})
	}

	return &relvs, nil
}

// payloadState is the structured state sent to the JEV model.
type payloadState struct {
	CurrentDirectory     string   `json:"current_directory"`
	TargetFileName       string   `json:"target_file_name"`
	TargetFileInfo       *Info    `json:"target_file_info,omitempty"`
	CurrentDirectoryInfo string   `json:"current_directory_info,omitempty"`
	RepresentativeFiles  []string `json:"representative_files,omitempty"`
	ChildDirectories     []string `json:"child_directories,omitempty"`
}

func (p *Payload) GetState() string {
	p.Dir.Mu.RLock()
	defer func() {
		p.Dir.Mu.RUnlock()
	}()

	state := payloadState{
		CurrentDirectory:    p.Dir.Path,
		TargetFileName:      p.Status.Name,
		TargetFileInfo:      p.Info,
		RepresentativeFiles: p.Dir.Files,
		ChildDirectories:    slices.Sorted(maps.Keys(p.Dir.Children)),
	}
	if p.Dir.Info != nil {
		state.CurrentDirectoryInfo = p.Dir.Info.Brief
	}

	b, err := json.Marshal(state)
	if err != nil {
		// fall back to a plain labeled summary; state structs are plain data,
		// so this should never happen in practice
		return fmt.Sprintf("current directory: %v, target file: %v", state.CurrentDirectory, state.TargetFileName)
	}
	return string(b)
}

// defaultClassifier returns the user's "Default" classifier if configured,
// otherwise the built-in ClsDefault.
func defaultClassifier(c *ClsConfig) *Classifier {
	if custom, ok := c.Classifiers[ClsDefault.Name]; ok {
		return custom
	}
	return &ClsDefault
}

// topClassifier returns the highest-power relevant classifier, or nil.
func topClassifier(rs *releventCls) *Classifier {
	if rs == nil {
		return nil
	}
	var top *Classifier
	var best float64
	for _, r := range *rs {
		if r.Cls != nil && r.Power > best {
			best, top = r.Power, r.Cls
		}
	}
	return top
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
	// dry run: decide a destination but never submit or commit
	case internal.PlcCopy:
		submit = true
		commit = assets.CopyAll

	case internal.PlcMove:
		submit = true
		commit = assets.MoveAll

	case internal.PlcNone:
	case internal.PlcNotify:
		submit = false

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

func SelectFilesByPath(path string) ([]string, error) {
	ok, err := internal.IsDir(path)
	if !ok {
		if err != nil {
			return nil, err
		}
		return nil, loggy.Sayf("path [%v] was not valid or dedicated to a Directory!", path)
	}
	dir := burrow.New(path)
	err = dir.Explore()
	if err != nil {
		return nil, err
	}

	return dir.GetFilesAsPaths(), nil
}
