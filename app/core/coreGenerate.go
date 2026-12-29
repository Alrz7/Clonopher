package core

import (
	"clonopher/app/burrow"
	"clonopher/app/providers"
	"clonopher/internal/helpers"
	"clonopher/internal/loggy"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func (i *Info) Render() string {
	if i == nil {
		return ""
	}
	b, err := json.Marshal(i)
	if err != nil {
		return ""
	}
	return string(b)
}

type NewDirectoryProposal struct {
	Name  string `json:"name"`
	Brief string `json:"brief"`
}

func parseProposal(content string) (*NewDirectoryProposal, error) {
	var p NewDirectoryProposal

	if err := json.Unmarshal([]byte(content), &p); err != nil {
		return nil, fmt.Errorf("decode directory proposal: %v", err)
	}

	p.Name = strings.TrimSpace(p.Name)
	p.Brief = strings.TrimSpace(p.Brief)

	if p.Name == "" || p.Brief == "" {
		return nil, errors.New("incomplete directory proposal")
	}

	// The name must be a single directory name, not a path.
	if p.Name == "." || p.Name == ".." ||
		filepath.Base(p.Name) != p.Name ||
		strings.ContainsAny(p.Name, `/\\`) {
		return nil, errors.New("invalid directory name")
	}

	return &p, nil
}

// defaultComposePrompt is the built-in system prompt for NewDirectoryWithInfo.
// A classifier's Generate.ComposePrompt overrides it when set.
const defaultComposePrompt = `You are Clonopher's directory metadata composer.

A new directory is being created to organize a target file.
Generate a useful, reusable brief describing the directory's intended
purpose and a meaningful name for the new directory. This brief will help
classify files into this directory in the future.

The user message is a JSON object with this evidence:
- target_file_name: the file being organized.
- target_file_info: its description, the primary evidence.
- parent_dir_path: the directory the new one will live under.
- sub_directories: existing child directories of the parent.
- existing_files: representative files inside the parent.

Evidence priority:
1. target_file_info is the primary source for understanding the target
   file's subject and purpose. Preserve its meaning and use it as the
   main basis for defining the directory's purpose.
2. Use target_file_name as a secondary clue, especially when
   target_file_info is absent or incomplete.
3. Use parent_dir_path, sub_directories, and existing_files only as
   additional context. Names alone do not prove what files contain or
   what directories are for.

Writing requirements:
- Write 40-70 words in 2-4 complete sentences.
- Describe the directory's intended purpose, subject, and the kinds of
  related resources that would reasonably belong there.
- Make the description broad enough to accommodate related future files,
  but specific enough to distinguish this directory from unrelated topics.
- Base the description primarily on the target file's information.
  Do not merely restate its filename or describe only one file.
- Use existing directory context to avoid proposing a purpose that
  duplicates an obviously better-established sibling category.
- Treat every directory name as a separate entry. Never combine multiple
  names into a single path or directory.
- Never invent file contents, existing resources, technologies, or
  intended uses that are not reasonably supported by the input.
- The directory is being created now. Do not claim it already contains
  files or resources unless the supplied context explicitly establishes that.
- Do not recommend actions, choose destinations, or explain your reasoning.

Naming requirements:
- Return a concise, meaningful directory name.
- Follow the naming conventions of existing sibling directories.
- Do not include a filesystem path, slashes, or a file extension.
- Avoid names that duplicate existing sibling directories.
- Name the directory after its subject, not after a single filename.
- Use the target file's description as the primary source of evidence.

Output exactly one valid JSON object with these fields:
{
  "name": "directory name",
  "brief": "directory description"
}
Return JSON only. Do not include Markdown, headings, or explanations.`

// composeInput is the structured user input sent to the LLM by
// NewDirectoryWithInfo.
type composeInput struct {
	TargetFileName string   `json:"target_file_name"`
	TargetFileInfo *Info    `json:"target_file_info,omitempty"`
	ParentDirPath  string   `json:"parent_dir_path"`
	SubDirectories []string `json:"sub_directories,omitempty"`
	ExistingFiles  []string `json:"existing_files,omitempty"`
}

// inferSystemPrompt returns the system prompt for InferDirInfo: the default
// classifier's Generate.InferPrompt override, or the built-in default.
// Inference runs before classifiers are selected, so the default classifier
// governs it.
func (p *Payload) inferSystemPrompt() string {
	if cls := defaultClassifier(&ExistingCls); cls.Generate != nil && cls.Generate.InferPrompt != "" {
		return cls.Generate.InferPrompt
	}
	return burrow.DefaultInferPrompt
}

// composeSystemPrompt returns the system prompt for NewDirectoryWithInfo:
// the top relevant classifier's Generate.ComposePrompt override, or the
// built-in default.
func (p *Payload) composeSystemPrompt() string {
	if cls := topClassifier(p.Classifiers); cls != nil && cls.Generate != nil && cls.Generate.ComposePrompt != "" {
		return cls.Generate.ComposePrompt
	}
	return defaultComposePrompt
}

func (p *Payload) NewDirectoryWithInfo() error {
	p.Dir.Mu.RLock()
	oldPath := p.Dir.Path
	input := composeInput{
		TargetFileName: p.Status.Name,
		TargetFileInfo: p.Info,
		ParentDirPath:  p.Dir.Path,
		SubDirectories: slices.Sorted(maps.Keys(p.Dir.Children)),
		ExistingFiles:  p.Dir.Files,
	}
	p.Dir.Mu.RUnlock()

	loggy.AddNewf(loggy.PdLInfo, "generating Info...")
	feed, err := json.Marshal(input)
	if err != nil {
		return err
	}

	req := providers.LlmRequest{
		Provider: p.Providers.LlmProvider,
		Model:    p.Providers.LlmModel,
		Stream:   false,
		Messages: []providers.LlmMessage{
			{Role: "system", Content: p.composeSystemPrompt()},
			{Role: "user", Content: string(feed)},
		},
	}
	sctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()
	resp, err := req.SendTo(sctx, req.Model)
	if err != nil {
		return err
	}
	content, err := helpers.ExtractContent(*resp)
	if err != nil {
		return err
	}

	respContent, err := parseProposal(content)
	if err != nil {
		return err
	}
	/*
		we need to check for dupllications, ai bugs, ... every commot errors that can happen, Not only here...
	*/
	newPath := filepath.Join(oldPath, respContent.Name)
	newDirectory := burrow.New(newPath)

	newDirectory.SetInfo(&burrow.DirInfo{Path: newDirectory.Path, CreatedAt: time.Now(), UpdatedAt: time.Now(), Brief: respContent.Brief, Creator: &burrow.InfoProvider{Provider: p.Providers.LlmProvider.Name, Model: req.Model}})
	loggy.AddNewf(loggy.PdLInfo, "Info generated! for %v <%v...>", p.Status.Name, respContent.Brief)

	p.Dir.AddRoot(respContent.Name, newDirectory)

	p.SetNext(newDirectory)
	return nil
}
