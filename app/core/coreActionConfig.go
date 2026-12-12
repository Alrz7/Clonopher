package core

import (
	"clonopher/internal"
	"clonopher/internal/loggy"
	"io/fs"
	"path/filepath"
	"strings"

	"github.com/go-viper/mapstructure/v2"
	"github.com/knadh/koanf/parsers/yaml"
	"github.com/knadh/koanf/providers/file"
	"github.com/knadh/koanf/v2"
)

func (c *ActionConfig) SetAction(title string, Action Action) error {
	if _, exists := (*c)[title]; exists {
		return loggy.Sayf("an Action called '%v' already exists!, rename the second one to prevent overwrite!", title)
	}
	(*c)[title] = Action
	return nil
}

func (c *ActionConfig) GetAction(title string) (Action, bool) {
	action, exists := (*c)[title]
	return action, exists
}

var DefaultActions = ActionConfig{
	string(internal.ActMove):      ActMove{ActionBody: DefActMove},
	string(internal.ActCreateNew): ActCreateNew{ActionBody: DefActCreateNew},
	string(internal.ActStay):      ActStay{ActionBody: DefActStay},
	string(internal.ActUncertain): ActUncertain{ActionBody: DefActUncertain},
	string(internal.ActUndefined): ActUndefined{ActionBody: DefActUndefined},
}

func (c *ActionConfig) LoadExistingActions(dir string) error {
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			var K = koanf.New(".")
			name := d.Name()
			if strings.Contains(name, ".act.yaml") {
				err = K.Load(
					file.Provider(path), yaml.Parser())
				if err != nil {
					return err
				}

				var newLoad = make(map[string]ActionDefinition)
				err = K.Unmarshal("", &newLoad)
				if err != nil {
					return err
				}
				err = c.ParseActions(newLoad)
				if err != nil {
					return err
				}
			}
		}
		return nil
	})
	return err
}

func (c *ActionConfig) ParseActions(cnf map[string]ActionDefinition) error {
	for key, val := range cnf {
		switch val.Type {
		case internal.ActMove:
			action := ActMove{}
			if err := mapstructure.Decode(val.Action, &action); err != nil {
				return err
			}
			setActionTitle(&action.ActionBody.Name, key)
			err := fixType(key, &action.ActionBody.Type, val.Type)
			if err != nil {
				return err
			}
			err = c.SetAction(action.ActionBody.Name, action)
			if err != nil {
				return err
			}

		case internal.ActStay:
			action := ActStay{}
			if err := mapstructure.Decode(val.Action, &action); err != nil {
				return err
			}
			setActionTitle(&action.ActionBody.Name, key)
			err := fixType(key, &action.ActionBody.Type, val.Type)
			if err != nil {
				return err
			}
			err = c.SetAction(action.ActionBody.Name, action)
			if err != nil {
				return err
			}

		case internal.ActCreateNew:
			action := ActCreateNew{}
			if err := mapstructure.Decode(val.Action, &action); err != nil {
				return err
			}
			setActionTitle(&action.ActionBody.Name, key)
			err := fixType(key, &action.ActionBody.Type, val.Type)
			if err != nil {
				return err
			}
			err = c.SetAction(action.ActionBody.Name, action)
			if err != nil {
				return err
			}

		case internal.ActUncertain:
			action := ActUncertain{}
			if err := mapstructure.Decode(val.Action, &action); err != nil {
				return err
			}
			setActionTitle(&action.ActionBody.Name, key)
			err := fixType(key, &action.ActionBody.Type, val.Type)
			if err != nil {
				return err
			}
			err = c.SetAction(action.ActionBody.Name, action)
			if err != nil {
				return err
			}

		case internal.ActUndefined:
			action := ActUndefined{}
			if err := mapstructure.Decode(val.Action, &action); err != nil {
				return err
			}
			setActionTitle(&action.ActionBody.Name, key)
			err := fixType(key, &action.ActionBody.Type, val.Type)
			if err != nil {
				return err
			}
			err = c.SetAction(action.ActionBody.Name, action)
			if err != nil {
				return err
			}

		default:
			return loggy.Sayf("type %v is not decleared!", val.Type)
		}
	}
	return nil
}

func fixType(title string, Type *internal.ActionType, target internal.ActionType) error {
	if *Type != "" {
		if *Type != target {
			return loggy.Sayf("there was a Type mismatch for %s, for defenition has type %s, but action's type is set as %s", title, target, *Type)
		}
	} else {
		*Type = target
	}
	return nil
}

func setActionTitle(title *string, key string) {
	if *title == "" {
		*title = key
	}
}
