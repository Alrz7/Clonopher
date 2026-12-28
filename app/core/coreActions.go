package core

import (
	"clonopher/app/burrow"
	"clonopher/app/providers"
	"clonopher/internal"
	"clonopher/internal/helpers"
	"clonopher/internal/loggy"
	"context"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// ----- Move -----
var DefActMove = ActionBody{
	Name:        "DefaultActMove",
	Description: "Moves the state into a new one; it can be either one of the children or the Parent",
	Type:        internal.ActMove,
	Reserve:     true,
}

type ActMove struct {
	ActionBody   ActionBody `koanf:",squash" mapstructure:",squash"`
	Instructions string     `koanf:"instructions" mapstructure:"instructions"`
}

func (a ActMove) Body() *ActionBody {
	return &a.ActionBody
}

func (a ActMove) Run(p *Payload) (reserve bool, err error) {
	req := providers.JevRequest{
		State:     p.GetState(),
		Provider:  p.Providers.JevProvider,
		Questions: map[string]providers.JevQuestion{},
		Model:     p.Providers.JevModel,
	}

	var q = providers.JevQuestion{
		Type:         providers.JevQAChoice,
		Instructions: a.Instructions,
		Criteria:     a.GetCriteria(p),
	}
	req.Questions[internal.Destination] = q

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	resp, err := req.ComparedSend(ctx)
	if err != nil {
		return false, err
	}

	answer := resp.Answers[internal.Destination]
	choice := answer.Choice

	destination, exists := p.Dir.Children[choice]
	if exists {
		return a.Move(p, destination)
	}
	// right now, we run ActUncertain when we rach no valid destination, for future updates this part is going to
	// choose other options like retrying or using llms to make a choise.
	p.ShiftNewWarnf("None of the Options were chosen, choice:%v", choice)
	actUncertaim := DefaultActions[string(internal.ActUncertain)]
	if actUncertaim != nil {
		return actUncertaim.Run(p)
	}
	return false, nil
}

func (a ActMove) Move(p *Payload, dst *burrow.Directory) (reserve bool, err error) {
	p.Dir.Mu.RLock()
	defer p.Dir.Mu.RUnlock()

	options := slices.Collect(maps.Keys(p.Dir.Children))
	slices.Sort(options)
	p.ShiftNewInfof("options: %v", strings.Join(options, ","))

	dstName := filepath.Base(dst.Path)
	p.ShiftNewInfof("decided destination: [%v]", dstName)

	p.SetNext(dst)
	return a.ActionBody.Reserve, nil
}

func (a ActMove) GetCriteria(p *Payload) map[string]string {
	criteria := make(map[string]string)
	p.Dir.Mu.RLock()

	for rootName, root := range p.Dir.Children {
		infoOptions := helpers.InfoOptions{
			&helpers.InfoOption{Info: `name: %v`, Options: []any{rootName}},
			&helpers.InfoOption{Info: `path: %v`, Options: []any{root.Path}},
			&helpers.InfoOption{Info: `info: %v`, Options: []any{root.Info.Render()}},
			&helpers.InfoOption{Info: `files existing here: %v`, Options: []any{root.Files}},
		}
		info := infoOptions.ConcatIfExists()
		criteria[rootName] = info
	}
	p.Dir.Mu.RUnlock()
	criteria[providers.AnchorKey] = providers.AnchorInfo
	return criteria
}

// ----- Undefined ------

var DefActUndefined = ActionBody{
	Name:        "DefaultActUndefined",
	Description: "Does nothing; used when no classifier or criteria could map the payload to a real action",
	Type:        internal.ActUndefined,
	Reserve:     false,
}

type ActUndefined struct {
	ActionBody ActionBody `koanf:",squash" mapstructure:",squash"`
}

func (a ActUndefined) Body() *ActionBody {
	return &a.ActionBody
}

func (a ActUndefined) Run(p *Payload) (reserve bool, err error) {
	loggy.AddNew(loggy.PdLInfo, "action Undefined")
	return a.ActionBody.Reserve, nil
}

// -------------- Uncertain -----------
var DefActUncertain = ActionBody{
	Name:        "DefaultActUncertain",
	Description: "Stops the session in place; used when the available evidence is not enough to pick a destination",
	Type:        internal.ActUncertain,
	Reserve:     false,
}

type ActUncertain struct {
	ActionBody ActionBody `koanf:",squash" mapstructure:",squash"`
}

func (a ActUncertain) Body() *ActionBody {
	return &a.ActionBody
}

func (a ActUncertain) Run(p *Payload) (reserve bool, err error) {
	loggy.AddNew(loggy.PdLInfo, "im realy uncertain about this!, ngl")
	return a.ActionBody.Reserve, nil
}

// -------------- Create New Folder -----------

var DefActCreateNew = ActionBody{
	Name:        "DefaultActCreateNewDir",
	Description: "Creates a new child directory for the current state and moves into it",
	Type:        internal.ActCreateNew,
	Reserve:     true,
}

type ActCreateNew struct {
	ActionBody ActionBody `koanf:",squash" mapstructure:",squash"`
}

func (a ActCreateNew) Body() *ActionBody {
	return &a.ActionBody
}

func (a ActCreateNew) Run(p *Payload) (reserve bool, err error) {
	loggy.AddNewf(loggy.PdLInfo, "creating new Folder")
	return a.ActionBody.Reserve, p.NewDirectoryWithInfo()
}

// ---------------- Stay Here --------------

var DefActStay = ActionBody{
	Name:        "DefaultActStayHere",
	Description: "Keeps the current directory as the final destination and ends the session",
	Type:        internal.ActStay,
	Reserve:     false,
}

type ActStay struct {
	ActionBody ActionBody `koanf:",squash" mapstructure:",squash"`
}

func (a ActStay) Body() *ActionBody {
	return &a.ActionBody
}

func (a ActStay) Run(p *Payload) (bool, error) {
	if p.Submit {
		p.SetState(PayloadStateSubmiting)
		err := p.SubmitDestination()
		if err != nil {
			p.SetState(PayloadStateFailed)
			return false, err
		}

		if p.Commit != nil {
			p.SetState(PayloadStateCommiting)
			err = p.Commit(p.Dir)
			if err != nil {
				p.SetState(PayloadStateFailed)
				return false, err
			}
		}
	}

	p.ShiftNewInfof("Session Complete! Final destination: %v", p.Dir.Path)
	return a.ActionBody.Reserve, nil
}

// ------------ Actions -------
type Actions struct {
	Current Action
	PerType map[internal.ActionType]float64
	All     map[*Action]float64
	//...
}

func (a *Actions) Set(action *Action, power float64) {
	a.PerType[(*action).Body().Type] += power
	a.All[action] = power
}

func (a *Actions) GetWinningAction() {
	var res struct {
		action *Action
		power  float64
	}
	var c struct {
		tp internal.ActionType
		pw float64
	}
	for tp, pw := range a.PerType {
		if pw > c.pw {
			c.tp = tp
			c.pw = pw
		}
	}
	for action, power := range a.All {
		if (*action).Body().Type == c.tp {
			if power >= res.power {
				res.action = action
				res.power = power
			}
		}
	}
	if res.action == nil {
		loggy.AddNew(loggy.PdLWarn, "no action was dedicated!")
		a.Current = &ActUncertain{ActionBody: DefActUncertain}
	} else {
		a.Current = *res.action
	}
}

// func (p *Payload) Drop() error {
// 	for _, asset := range p.Assets {
// 		switch p.Options.ActionPolicy {
// 		case internal.PlcCopy:
// 			finalPath, err := p.Dir.SubmitCopyFileHere(asset.Src)
// 			if err != nil {
// 				return err
// 			}
// 			p.ShiftNewInfof("Lets Copy it here: %v", finalPath)
// 		case internal.PlcMove:
// 			finalPath, err := p.Dir.SubmitDropFileHere(asset.Src)
// 			if err != nil {
// 				return err
// 			}
// 			p.ShiftNewInfof("Lets Move it here: %v", finalPath)
// 		case internal.PlcNone:
// 			return nil
// 		default:
// 			finalPath := filepath.Join(p.Dir.Path, filepath.Base(asset.Src))
// 			p.ShiftNewInfof("final state: %v", finalPath)
// 		}
// 	}
// 	return nil
// }
