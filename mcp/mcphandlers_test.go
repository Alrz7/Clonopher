package mcp

import (
	"clonopher/app/burrow"
	"clonopher/app/core"
	"clonopher/internal/loggy"
	"testing"
	"time"
)

func TestAppendEntries(t *testing.T) {
	// root -> {a, b}; a -> {a1}
	root := burrow.DirBrief{
		Name: "root", Path: "/root", Explored: true,
		Children: []burrow.DirBrief{
			{
				Name: "a", Path: "/root/a", Explored: true,
				Children: []burrow.DirBrief{
					{Name: "a1", Path: "/root/a/a1", Brief: "leaf", Explored: false},
				},
			},
			{Name: "b", Path: "/root/b", Explored: false},
		},
	}

	var entries []InspectRootEntry
	appendEntries(root, 0, &entries)

	if len(entries) != 3 {
		t.Fatalf("got %d entries, want 3", len(entries))
	}

	want := []InspectRootEntry{
		{Name: "a", Path: "/root/a", ParentPath: "/root", Explored: true, Depth: 1},
		{Name: "a1", Path: "/root/a/a1", ParentPath: "/root/a", Brief: "leaf", Depth: 2},
		{Name: "b", Path: "/root/b", ParentPath: "/root", Depth: 1},
	}
	for i, w := range want {
		if entries[i] != w {
			t.Errorf("entry %d = %+v, want %+v", i, entries[i], w)
		}
	}
}

func TestMaskSecrets(t *testing.T) {
	cfg := map[string]any{
		"jev_providers": map[string]any{
			"all": map[string]any{
				"typesafe": map[string]any{
					"api_key": "sk-secret-value",
					"name":    "typesafe",
				},
			},
			"active_provider": "typesafe",
		},
		"llm_providers": []any{
			map[string]any{"api_key": "another-secret"},
			map[string]any{"api_key": ""},
		},
	}

	maskSecrets(cfg)

	jev := cfg["jev_providers"].(map[string]any)["all"].(map[string]any)["typesafe"].(map[string]any)
	if jev["api_key"] != "set" {
		t.Errorf("api_key = %v, want 'set' when a key exists", jev["api_key"])
	}
	if jev["name"] != "typesafe" {
		t.Errorf("name was masked too: %v", jev["name"])
	}

	llm := cfg["llm_providers"].([]any)
	if llm[0].(map[string]any)["api_key"] != "set" {
		t.Errorf("api_key in list = %v, want 'set'", llm[0].(map[string]any)["api_key"])
	}
	if llm[1].(map[string]any)["api_key"] != "" {
		t.Errorf("api_key = %v, want '' for an empty key", llm[1].(map[string]any)["api_key"])
	}
}

func TestSummarize(t *testing.T) {
	st := core.Status{
		Id:        "abc",
		Name:      "note.txt",
		State:     core.PayloadStateFailed,
		Path:      "/home/me/Notes",
		UpdatedAt: time.Now(),
		Logs: []core.Log{
			{Type: loggy.PdLInfo, Content: "some info", Timestamp: time.Now()},
			{Type: loggy.PdLError, Content: "first error", Timestamp: time.Now()},
			{Type: loggy.PdLError, Content: "second error", Timestamp: time.Now()},
		},
	}

	sum := summarize(st)
	if sum.Error != "second error" {
		t.Errorf("Error = %v, want the latest error", sum.Error)
	}
	if sum.State != "failed" || sum.Id != "abc" || sum.Path != "/home/me/Notes" {
		t.Errorf("summarize = %+v", sum)
	}

	// no error logs: Error stays empty
	sum = summarize(core.Status{Id: "x", State: core.PayloadStateCompleted})
	if sum.Error != "" {
		t.Errorf("Error = %v, want empty without error logs", sum.Error)
	}
}