package core

import (
	"clonopher/internal"
	"clonopher/internal/loggy"
	"path/filepath"
)

// ----- Move -----
var DefActMove = ActionBody{
	Name:        "DefaultActMove",
	Description: "Moves the state into a new one; it can be either one of the children or the Parent",
	Type:        internal.ActMove,
	Reserve:     true,
}

type ActMove struct {
	ActionBody ActionBody `koanf:",squash" mapstructure:",squash"`
}

func (a ActMove) Body() *ActionBody {
	return &a.ActionBody
}

func (a ActMove) Run(p *Payload) (reserve bool, err error) {

	// this Action should be reWritten Synced by the new Acrchitecture!
	// it should choose the Destination by itself!

	// p.Dir.Mu.RLock()
	// defer p.Dir.Mu.RUnlock()

	// options := slices.Collect(maps.Keys(p.Dir.Children))
	// slices.Sort(options)
	// loggy.AddNewf(loggy.PdLInfo, "options: %v", strings.Join(options, ","))

	// dstName := filepath.Base(a.Dst.Path)
	// loggy.AddNewf(loggy.PdLInfo, "moving to --> %v", dstName)

	// p.SetNext(a.Dst)
	// return a.ActionBody.Reserve, nil
	return false, nil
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

func (a ActStay) Run(p *Payload) (reserve bool, err error) {
	if err = p.Drop(); err != nil {
		p.SetState(PayloadStateFailed)
		return false, err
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

func (p *Payload) Drop() error {
	for _, asset := range p.Assets {
		switch p.Options.ActionPolicy {
		case internal.PlcCopy:
			finalPath, err := p.Dir.SubmitCopyFileHere(asset.Src)
			if err != nil {
				return err
			}
			p.ShiftNewInfof("Lets Copy it here: %v", finalPath)
		case internal.PlcMove:
			finalPath, err := p.Dir.SubmitDropFileHere(asset.Src)
			if err != nil {
				return err
			}
			p.ShiftNewInfof("Lets Move it here: %v", finalPath)
		case internal.PlcNone:
			return nil
		default:
			finalPath := filepath.Join(p.Dir.Path, filepath.Base(asset.Src))
			p.ShiftNewInfof("final state: %v", finalPath)
		}
	}
	return nil
}
