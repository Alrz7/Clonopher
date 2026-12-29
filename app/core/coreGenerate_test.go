package core

import (
	"clonopher/app/burrow"
	"encoding/json"
	"sync"
	"testing"
)

func TestClassifierPromptResolution(t *testing.T) {
	t.Run("defaultClassifier", func(t *testing.T) {
		c := &ClsConfig{Classifiers: map[string]*Classifier{}}
		if got := defaultClassifier(c); got != &ClsDefault {
			t.Errorf("empty config: got %v, want built-in default", got.Name)
		}
		custom := &Classifier{Name: ClsDefault.Name}
		c.Classifiers[ClsDefault.Name] = custom
		if got := defaultClassifier(c); got != custom {
			t.Errorf("configured default: got %v, want the custom classifier", got.Name)
		}
	})

	t.Run("topClassifier", func(t *testing.T) {
		rs := &releventCls{
			{Cls: &Classifier{Name: "low"}, Power: 0.4},
			{Cls: &Classifier{Name: "high"}, Power: 0.9},
			{Cls: &Classifier{Name: "mid"}, Power: 0.7},
		}
		if got := topClassifier(rs); got == nil || got.Name != "high" {
			t.Errorf("got %v, want the highest-power classifier", got)
		}
		if got := topClassifier(nil); got != nil {
			t.Errorf("nil slice: got %v, want nil", got)
		}
	})

	t.Run("composeSystemPrompt", func(t *testing.T) {
		// no classifiers selected yet -> built-in default
		p := &Payload{}
		if got := p.composeSystemPrompt(); got != defaultComposePrompt {
			t.Error("compose without classifiers should fall back to the default prompt")
		}

		// the top relevant classifier's override wins
		p.Classifiers = &releventCls{
			{Cls: &Classifier{Name: "a", Generate: &ClsGenerate{ComposePrompt: "custom A"}}, Power: 0.5},
			{Cls: &Classifier{Name: "b", Generate: &ClsGenerate{ComposePrompt: "custom B"}}, Power: 0.8},
		}
		if got := p.composeSystemPrompt(); got != "custom B" {
			t.Errorf("got %q, want the top classifier's override", got)
		}

		// a classifier without a generate override -> default
		p.Classifiers = &releventCls{
			{Cls: &Classifier{Name: "a"}, Power: 1.0},
		}
		if got := p.composeSystemPrompt(); got != defaultComposePrompt {
			t.Error("compose without an override should fall back to the default prompt")
		}
	})

	t.Run("inferSystemPrompt", func(t *testing.T) {
		// save and restore the global default entry
		old, had := ExistingCls.Classifiers[ClsDefault.Name]
		defer func() {
			delete(ExistingCls.Classifiers, ClsDefault.Name)
			if had {
				ExistingCls.Classifiers[ClsDefault.Name] = old
			}
		}()

		// no custom default classifier -> burrow's built-in default
		delete(ExistingCls.Classifiers, ClsDefault.Name)
		if got := (&Payload{}).inferSystemPrompt(); got != burrow.DefaultInferPrompt {
			t.Error("infer without an override should fall back to the built-in default")
		}

		// the default classifier's override wins
		ExistingCls.Classifiers[ClsDefault.Name] = &Classifier{
			Generate: &ClsGenerate{InferPrompt: "custom infer"},
		}
		if got := (&Payload{}).inferSystemPrompt(); got != "custom infer" {
			t.Errorf("got %q, want the default classifier's override", got)
		}
	})
}

func TestGetState(t *testing.T) {
	dir := &burrow.Directory{
		Mu:       &sync.RWMutex{},
		Path:     "/tmp/clonopher-state-test",
		Children: map[string]*burrow.Directory{},
		Files:    []string{"recipe.md", "soup notes.md"},
	}
	dir.Children["Notes"] = &burrow.Directory{Mu: &sync.RWMutex{}, Path: dir.Path + "/Notes"}

	p := &Payload{
		Dir:    dir,
		Info:   &Info{Description: "A soup recipe"},
		Status: &Status{Name: "soup.md"},
	}

	var got payloadState
	if err := json.Unmarshal([]byte(p.GetState()), &got); err != nil {
		t.Fatalf("GetState is not valid JSON: %v", err)
	}
	if got.CurrentDirectory != dir.Path {
		t.Errorf("current directory: got %q, want %q", got.CurrentDirectory, dir.Path)
	}
	if got.TargetFileName != "soup.md" {
		t.Errorf("target file name: got %q, want soup.md", got.TargetFileName)
	}
	if got.TargetFileInfo == nil || got.TargetFileInfo.Description != "A soup recipe" {
		t.Error("target file info missing or wrong")
	}
	if len(got.ChildDirectories) != 1 || got.ChildDirectories[0] != "Notes" {
		t.Errorf("child directories: got %v, want [Notes]", got.ChildDirectories)
	}
	if len(got.RepresentativeFiles) != 2 {
		t.Errorf("representative files: got %v, want 2 files", got.RepresentativeFiles)
	}
}
