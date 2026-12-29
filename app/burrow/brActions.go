package burrow

import (
	"clonopher/app/providers"
	"clonopher/internal"
	"clonopher/internal/helpers"
	"clonopher/internal/loggy"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/spf13/fileflow"
	"go.yaml.in/yaml/v3"
)

func (d *Directory) ReadHelperFile() error {
	d.Mu.Lock()
	defer d.Mu.Unlock()
	return d.readHelperFileLocked()
}

func (d *Directory) readHelperFileLocked() error {
	if d.Info != nil {
		return nil
	}

	if fileflow.Exists(filepath.Join(d.Path, internal.HelperFileName)) {
		b, err := os.ReadFile(filepath.Join(d.Path, internal.HelperFileName))
		if err != nil {
			return err
		}
		var inf DirInfo
		err = yaml.Unmarshal(b, &inf)
		if err != nil {
			return err
		}

		// if filepath.Clean(inf.Path) != filepath.Clean(d.Path) {
		// 	loggy.AddNewf(loggy.PdLWarn, "helper file's path %v does NOT match the Directory its placed in %v", inf.Path, d.Path)
		// }
		d.setInfoLocked(&inf)
	}
	return nil
}

// DefaultInferPrompt is the built-in system prompt for InferDirInfo. A
// classifier's Generate.InferPrompt overrides it when set.
const DefaultInferPrompt = `You are Clonopher's directory metadata generator.

Your task is to produce a concise, factual brief describing the
current directory for use by a separate file-classification model.

The user message is a JSON object describing the directory:
- dir_path: the directory's path.
- sub_directories: names of its child directories.
- files: representative files inside it.

Rules:
- Output only the final directory brief.
- Never output your analysis, reasoning, plans, or conversational text.
- Write 35-65 words in plain text.
- Explain the directory's purpose and organization using the supplied context.
- Treat every subdirectory name as a separate directory.
- Do not invent files, folders, file contents, or filesystem changes.
- Do not recommend actions or discuss where a file should be moved.
- If evidence is limited, describe only what the evidence supports.
- Do not include a heading, bullet points, or Markdown.
`

// dirInferInput is the structured user input sent to the LLM by InferDirInfo.
type dirInferInput struct {
	DirPath        string   `json:"dir_path"`
	SubDirectories []string `json:"sub_directories,omitempty"`
	Files          []string `json:"files,omitempty"`
}

func (d *Directory) InferDirInfo(ctx context.Context, provider *providers.Provider, model, systemPrompt string) error {
	d.Mu.RLock()
	if d.Info != nil {
		d.Mu.RUnlock()
		return nil
	}

	if systemPrompt == "" {
		systemPrompt = DefaultInferPrompt
	}

	loggy.AddNew(loggy.PdLInfo, "generating Info...")
	input := dirInferInput{
		DirPath:        d.Path,
		SubDirectories: slices.Sorted(maps.Keys(d.Children)),
		Files:          d.Files,
	}
	d.Mu.RUnlock()

	feed, err := json.Marshal(input)
	if err != nil {
		return err
	}

	req := providers.LlmRequest{
		Provider: provider,
		Model:    model,
		Stream:   false,
		Messages: []providers.LlmMessage{
			{Role: "system", Content: systemPrompt},
			{Role: "user", Content: string(feed)},
		},
	}
	sctx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	resp, err := req.SendTo(sctx, req.Model)
	if err != nil {
		return err
	}
	respContent, err := helpers.ExtractContent(*resp)
	if err != nil {
		return err
	}

	d.Mu.RLock()
	sum := sha256.Sum256([]byte(d.Path + time.Now().String()))
	id := hex.EncodeToString(sum[:])

	var inf = DirInfo{Path: d.Path,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Brief:     respContent,
		Creator:   &InfoProvider{Provider: provider.Name, Model: req.Model},
		DirId:     id}
	loggy.AddNewf(loggy.PdLInfo, "Info generated! for %v <%v...>", d.Path, respContent)
	d.Mu.RUnlock()

	d.SetInfo(&inf)
	return nil
}

// func (d *Directory) UpdateHelperFile() error {
// 	b, err := yaml.Marshal(d.Info)
// 	if err != nil {
// 		return err
// 	}
// 	header := []byte("# This file is Managed by Clonopher. Manual edits may be overwritten.\n\n")
// 	content := append(header, b...)
// 	err = os.WriteFile(filepath.Join(d.Path, internal.HelperFileName), content, 0644)
// 	if err != nil {
// 		return err
// 	}
// 	return nil
// }

func (d *Directory) WriteHelperFile(inf *DirInfo) error {
	b, err := yaml.Marshal(inf)
	if err != nil {
		return err
	}
	header := []byte("# This file is Managed by Clonopher. Manual edits may be overwritten.\n\n")
	content := append(header, b...)

	path := filepath.Join(d.Path, internal.HelperFileName)
	err = os.WriteFile(path, content, 0644)
	if err != nil {
		return err
	}
	return nil
}

func (s *DirInfo) Render() string {
	if s == nil {
		return ""
	}
	infoOptions := helpers.InfoOptions{
		&helpers.InfoOption{Info: `brief description: %v`, Options: []any{s.Brief}},
	}
	return infoOptions.ConcatIfExists()
}
