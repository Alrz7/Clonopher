package mcp

import (
	"clonopher/app/burrow"
	"clonopher/app/config"
	"clonopher/app/core"
	"clonopher/internal"
	"clonopher/internal/loggy"
	"context"
	"encoding/json"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---------- serve payloads ----------

type ServedPayload struct {
	Id   string `json:"id" jsonschema:"ID of the created payload; use it with get_payload or wait_payloads."`
	Name string `json:"name" jsonschema:"Name of the created payload."`
}

type ServeNewPayloadOutput struct {
	Payload ServedPayload `json:"payload" jsonschema:"The generated and launched payload."`
}

func ServeNewPayload() func(
	context.Context,
	*mcp.CallToolRequest,
	core.PayloadInput,
) (*mcp.CallToolResult, ServeNewPayloadOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		pi core.PayloadInput,
	) (*mcp.CallToolResult, ServeNewPayloadOutput, error) {

		payload, err := pi.Generate()
		if err != nil {
			return nil, ServeNewPayloadOutput{}, err
		}

		serve(payload)

		return nil, ServeNewPayloadOutput{
			Payload: ServedPayload{Id: payload.Status.Id, Name: payload.Status.Name},
		}, nil
	}
}

type ServeMultiplePayloadsInput struct {
	Payloads core.PayloadInputs `json:"payloads" jsonschema:"List of payload configurations to generate and serve. Each item represents one payload."`
}
type ServeMultiplePayloadsOutput struct {
	Payloads []ServedPayload `json:"payloads" jsonschema:"The generated and launched payloads."`
}

func ServeMultiplePayloads() func(
	context.Context,
	*mcp.CallToolRequest,
	ServeMultiplePayloadsInput,
) (*mcp.CallToolResult, ServeMultiplePayloadsOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		input ServeMultiplePayloadsInput,
	) (*mcp.CallToolResult, ServeMultiplePayloadsOutput, error) {

		pis := input.Payloads
		payloads, err := pis.Generate()
		if err != nil {
			return nil, ServeMultiplePayloadsOutput{}, err
		}

		res := ServeMultiplePayloadsOutput{
			Payloads: make([]ServedPayload, 0, len(payloads)),
		}

		for _, payload := range payloads {
			serve(payload)
			res.Payloads = append(
				res.Payloads,
				ServedPayload{Id: payload.Status.Id, Name: payload.Status.Name},
			)
		}

		return nil, res, nil
	}
}

// serve launches a payload in the background and records runtime errors on
// its status log instead of losing them.
func serve(payload *core.Payload) {
	go func() {
		if _, err := payload.Serve(); err != nil {
			payload.ShiftError(err)
		}
	}()
}

type ServeAllFilesAsPayloadInput struct {
	core.PayloadInput
	// Assets shadows PayloadInput.Assets so directories alone form a valid
	// input; the handler merges it into the embedded field before Generate.
	Assets      []string `json:"assets,omitempty" jsonschema:"[OPTIONAL] Explicit asset file paths. Combined with the files found in directories into one payload."`
	Directories []string `json:"directories" jsonschema:"[DIRECT] Directory paths whose files should be included in this payload. Only files directly inside each directory are included; subdirectories are not traversed."`
}

func ServeAllFilesAsPayload() func(
	context.Context,
	*mcp.CallToolRequest,
	ServeAllFilesAsPayloadInput,
) (*mcp.CallToolResult, ServeNewPayloadOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		pi ServeAllFilesAsPayloadInput,
	) (*mcp.CallToolResult, ServeNewPayloadOutput, error) {

		for _, dir := range pi.Directories {
			srcs, err := core.SelectFilesByPath(dir)
			if err != nil {
				return nil, ServeNewPayloadOutput{}, err
			}
			pi.Assets = append(pi.Assets, srcs...)
		}
		// the promoted Generate() reads the embedded Assets field, so merge
		// the explicit (outer) assets into it
		pi.PayloadInput.Assets = pi.Assets

		payload, err := pi.Generate()
		if err != nil {
			return nil, ServeNewPayloadOutput{}, err
		}

		serve(payload)

		return nil, ServeNewPayloadOutput{
			Payload: ServedPayload{Id: payload.Status.Id, Name: payload.Status.Name},
		}, nil
	}
}

// ---------- options and config ----------

type GetOptionsOutput struct {
	Roots          map[string]string `json:"roots" jsonschema:"Configured roots, keyed by title; each value is an absolute directory path. Use one as the Head of a payload."`
	ActionPolicies map[string]string `json:"action_policies" jsonschema:"Valid action policies for a payload, with what each one does."`
}

func GetOptions() func(
	context.Context,
	*mcp.CallToolRequest,
	struct{},
) (*mcp.CallToolResult, GetOptionsOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		_ struct{},
	) (*mcp.CallToolResult, GetOptionsOutput, error) {

		roots := burrow.GetAllRoots()
		resRoots := make(map[string]string, len(roots))
		for title, root := range roots {
			root.Mu.RLock()
			resRoots[title] = root.Path
			root.Mu.RUnlock()
		}

		return nil, GetOptionsOutput{
			Roots: resRoots,
			ActionPolicies: map[string]string{
				internal.PlcNone:   "Dry run: the payload is classified and a destination is decided, but nothing is submitted and no file is moved or copied.",
				internal.PlcNotify: "Submits the destination (creates the chosen folder and its helper file) but copies and moves nothing; the staged file stays in place.",
				internal.PlcCopy:   "Submits the destination and copies all assets into it.",
				internal.PlcMove:   "Submits the destination and moves all assets into it.",
			},
		}, nil
	}
}

type GetConfigOutput struct {
	Config map[string]any `json:"config" jsonschema:"Full Clonopher configuration; api_key values are masked."`
}

func GetConfig() func(
	context.Context,
	*mcp.CallToolRequest,
	struct{},
) (*mcp.CallToolResult, GetConfigOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		_ struct{},
	) (*mcp.CallToolResult, GetConfigOutput, error) {

		raw, err := config.Default.ToJSON()
		if err != nil {
			return nil, GetConfigOutput{}, err
		}

		var cfg map[string]any
		if err := json.Unmarshal(raw, &cfg); err != nil {
			return nil, GetConfigOutput{}, err
		}
		maskSecrets(cfg)

		return nil, GetConfigOutput{Config: cfg}, nil
	}
}

// maskSecrets replaces api_key values in the raw config so MCP clients can
// see the configuration without receiving credentials.
func maskSecrets(v any) {
	switch node := v.(type) {
	case map[string]any:
		for key, val := range node {
			if key == "api_key" {
				node[key] = maskValue(val)
				continue
			}
			maskSecrets(val)
		}
	case []any:
		for _, item := range node {
			maskSecrets(item)
		}
	}
}

func maskValue(v any) string {
	if s, ok := v.(string); ok && s != "" {
		return "set"
	}
	return ""
}

type ReloadConfigInput struct {
	Path string `json:"path,omitempty" jsonschema:"Path of the config file to load; omit to reload the current one."`
}

type ReloadConfigOutput struct {
	Message string `json:"message" jsonschema:"Confirmation that the configuration was reloaded."`
}

func ReloadConfig() func(
	context.Context,
	*mcp.CallToolRequest,
	ReloadConfigInput,
) (*mcp.CallToolResult, ReloadConfigOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		in ReloadConfigInput,
	) (*mcp.CallToolResult, ReloadConfigOutput, error) {

		if err := config.Default.Reload(in.Path); err != nil {
			return nil, ReloadConfigOutput{}, err
		}

		return nil, ReloadConfigOutput{Message: "configuration reloaded"}, nil
	}
}

// ---------- payloads ----------

// PayloadSummary is the short form of a payload status, the equivalent of
// git log --short: enough to decide whether to look deeper.
type PayloadSummary struct {
	Id        string    `json:"id" jsonschema:"ID of the payload, usable with get_payload and wait_payloads."`
	Name      string    `json:"name" jsonschema:"Name of the payload."`
	State     string    `json:"state" jsonschema:"Current state, e.g. queued, exploring, classifying, completed, failed."`
	Path      string    `json:"path,omitempty" jsonschema:"Current destination directory the payload decided on."`
	Error     string    `json:"error,omitempty" jsonschema:"The most recent error log entry, when the payload errored."`
	UpdatedAt time.Time `json:"updatedAt" jsonschema:"When the payload last changed."`
}

func summarize(s core.Status) PayloadSummary {
	sum := PayloadSummary{
		Id:        s.Id,
		Name:      s.Name,
		State:     string(s.State),
		Path:      s.Path,
		UpdatedAt: s.UpdatedAt,
	}

	for _, l := range s.Logs {
		if l.Type == loggy.PdLError {
			sum.Error = l.Content
		}
	}

	return sum
}

type ListPayloadsInput struct {
	State string `json:"state,omitempty" jsonschema:"Only payloads in this state, e.g. queued, exploring, classifying, inferring, completed, failed, cancelled. Omit for all states."`
	Limit int    `json:"limit,omitempty" jsonschema:"Maximum number of payloads to return, newest first; omit or 0 for all."`
}

type ListPayloadsOutput struct {
	Count    int              `json:"count" jsonschema:"How many payloads are returned."`
	Payloads []PayloadSummary `json:"payloads" jsonschema:"Short status of each payload."`
}

func ListPayloads() func(
	context.Context,
	*mcp.CallToolRequest,
	ListPayloadsInput,
) (*mcp.CallToolResult, ListPayloadsOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		in ListPayloadsInput,
	) (*mcp.CallToolResult, ListPayloadsOutput, error) {

		var filters []core.FilterFunc
		if in.State != "" {
			filters = append(filters, func(s *core.Status) bool {
				return string(s.State) == in.State
			})
		}

		statuses := core.PDB.Snapshot(filters...).List(in.Limit, core.DESC)

		res := ListPayloadsOutput{
			Count:    len(statuses),
			Payloads: make([]PayloadSummary, 0, len(statuses)),
		}
		for _, st := range statuses {
			res.Payloads = append(res.Payloads, summarize(st))
		}

		return nil, res, nil
	}
}

type GetPayloadInput struct {
	Id       string `json:"id" jsonschema:"ID of the payload, as returned by serve_new_payload or list_payloads."`
	LogLimit int    `json:"logLimit,omitempty" jsonschema:"Maximum number of recent log entries to return; omit for all logs."`
}

func GetPayload() func(
	context.Context,
	*mcp.CallToolRequest,
	GetPayloadInput,
) (*mcp.CallToolResult, core.Status, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		in GetPayloadInput,
	) (*mcp.CallToolResult, core.Status, error) {

		core.PDB.Mu.RLock()
		payload, ok := core.PDB.All[in.Id]
		core.PDB.Mu.RUnlock()

		if !ok {
			return nil, core.Status{}, loggy.Sayf("payload %v was not found", in.Id)
		}

		status := payload.Snapshot()
		if in.LogLimit > 0 && in.LogLimit < len(status.Logs) {
			status.Logs = status.Logs[len(status.Logs)-in.LogLimit:]
		}

		return nil, status, nil
	}
}

type WaitPayloadsInput struct {
	Ids            []string `json:"ids" jsonschema:"IDs of the payloads to wait for, as returned by serve_new_payload or list_payloads."`
	TimeoutSeconds int      `json:"timeoutSeconds,omitempty" jsonschema:"How long to wait, in seconds; defaults to 60, capped at 600."`
}

type WaitPayloadsOutput struct {
	TimedOut bool             `json:"timedOut" jsonschema:"True when the wait ended before every payload reached a terminal state."`
	Payloads []PayloadSummary `json:"payloads" jsonschema:"Short status of each waited payload."`
}

func WaitPayloads() func(
	context.Context,
	*mcp.CallToolRequest,
	WaitPayloadsInput,
) (*mcp.CallToolResult, WaitPayloadsOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		in WaitPayloadsInput,
	) (*mcp.CallToolResult, WaitPayloadsOutput, error) {

		if len(in.Ids) == 0 {
			return nil, WaitPayloadsOutput{}, loggy.Say("at least one payload id is required")
		}

		timeout := time.Duration(in.TimeoutSeconds) * time.Second
		if timeout <= 0 {
			timeout = 60 * time.Second
		}
		if timeout > 600*time.Second {
			timeout = 600 * time.Second
		}

		snapshot, timedOut, err := core.PDB.WaitTerminal(ctx, in.Ids, timeout)
		if err != nil {
			return nil, WaitPayloadsOutput{}, err
		}

		res := WaitPayloadsOutput{TimedOut: timedOut}
		for _, st := range snapshot.List(0, core.DESC) {
			res.Payloads = append(res.Payloads, summarize(st))
		}

		return nil, res, nil
	}
}

type CancelPayloadInput struct {
	Id   string `json:"id,omitempty" jsonschema:"ID of the payload to cancel, as returned by serve_new_payload or list_payloads."`
	Name string `json:"name,omitempty" jsonschema:"Name of the payload to cancel; used only when id is omitted. If several payloads share the name, the newest one is cancelled."`
}

type CancelPayloadOutput struct {
	Payload PayloadSummary `json:"payload" jsonschema:"Status of the cancelled payload."`
}

func CancelPayload() func(
	context.Context,
	*mcp.CallToolRequest,
	CancelPayloadInput,
) (*mcp.CallToolResult, CancelPayloadOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		in CancelPayloadInput,
	) (*mcp.CallToolResult, CancelPayloadOutput, error) {

		payload, err := findPayload(in.Id, in.Name)
		if err != nil {
			return nil, CancelPayloadOutput{}, err
		}

		// Cancel first: in-flight work stops at the next ctx check.
		payload.Cancel()

		payload.Status.Mu.RLock()
		terminal := payload.Status.State.IsTerminal()
		payload.Status.Mu.RUnlock()

		// An already finished payload keeps its state; a live one becomes
		// cancelled (a running Serve reports the same via finishErr).
		if !terminal {
			payload.SetState(core.PayloadStateCancelled)
		}

		return nil, CancelPayloadOutput{Payload: summarize(payload.Snapshot())}, nil
	}
}

// findPayload looks a payload up by id, falling back to name; when several
// payloads share a name, the newest one wins.
func findPayload(id, name string) (*core.Payload, error) {
	if id == "" && name == "" {
		return nil, loggy.Say("either id or name is required")
	}

	core.PDB.Mu.RLock()
	defer core.PDB.Mu.RUnlock()

	if id != "" {
		payload, ok := core.PDB.All[id]
		if !ok {
			return nil, loggy.Sayf("payload %v was not found", id)
		}
		return payload, nil
	}

	var match *core.Payload
	var newest time.Time
	for _, payload := range core.PDB.All {
		payload.Status.Mu.RLock()
		nameMatch := payload.Status.Name == name
		updatedAt := payload.Status.UpdatedAt
		payload.Status.Mu.RUnlock()

		if nameMatch && (match == nil || updatedAt.After(newest)) {
			match = payload
			newest = updatedAt
		}
	}
	if match == nil {
		return nil, loggy.Sayf("no payload named %v was found", name)
	}
	return match, nil
}

// ---------- roots ----------

// The SDK schema generator cannot handle a self-referential output type, so
// the tree DirBrief returns is flattened into a list here. parentPath and
// depth keep the hierarchy recoverable.

type DirectoryInfo struct {
	Name     string `json:"name" jsonschema:"Directory name."`
	Path     string `json:"path" jsonschema:"Absolute directory path."`
	Brief    string `json:"brief,omitempty" jsonschema:"Stored directory description, if available."`
	Explored bool   `json:"explored" jsonschema:"Whether the directory has been explored."`
}

type InspectRootEntry struct {
	Name       string `json:"name" jsonschema:"Directory name."`
	Path       string `json:"path" jsonschema:"Absolute directory path."`
	ParentPath string `json:"parentPath" jsonschema:"Absolute path of the parent directory."`
	Brief      string `json:"brief,omitempty" jsonschema:"Stored directory description, if available."`
	Explored   bool   `json:"explored" jsonschema:"Whether the directory has been explored."`
	Depth      int    `json:"depth" jsonschema:"Depth relative to the inspected root."`
}

type InspectRootOutput struct {
	Root    DirectoryInfo      `json:"root" jsonschema:"The inspected root directory."`
	Entries []InspectRootEntry `json:"entries" jsonschema:"Flat list of discovered descendant directories."`
}

func InspectRoot() func(
	context.Context,
	*mcp.CallToolRequest,
	InspectRootInput,
) (*mcp.CallToolResult, InspectRootOutput, error) {

	return func(
		ctx context.Context,
		ctr *mcp.CallToolRequest,
		in InspectRootInput,
	) (*mcp.CallToolResult, InspectRootOutput, error) {

		if in.Head == "" {
			return nil, InspectRootOutput{}, loggy.Say("head is required")
		}

		depth := in.Depth
		if depth <= 0 {
			depth = 1
		}
		if depth > 3 {
			depth = 3
		}

		node, err := burrow.InspectRoot(in.Head, in.Path, depth)
		if err != nil {
			return nil, InspectRootOutput{}, err
		}

		output := InspectRootOutput{
			Root: DirectoryInfo{
				Name:     node.Name,
				Path:     node.Path,
				Brief:    node.Brief,
				Explored: node.Explored,
			},
			Entries: make([]InspectRootEntry, 0),
		}

		appendEntries(*node, 0, &output.Entries)

		return nil, output, nil
	}
}

// appendEntries flattens the DirBrief tree into entries, recording each
// child's parent path and depth.
func appendEntries(
	node burrow.DirBrief,
	depth int,
	entries *[]InspectRootEntry,
) {
	for _, child := range node.Children {
		*entries = append(*entries, InspectRootEntry{
			Name:       child.Name,
			Path:       child.Path,
			ParentPath: node.Path,
			Brief:      child.Brief,
			Explored:   child.Explored,
			Depth:      depth + 1,
		})

		appendEntries(child, depth+1, entries)
	}
}

type InspectRootInput struct {
	Head  string `json:"head" jsonschema:"Root to inspect: a root title from get_options, or an absolute directory path."`
	Path  string `json:"path,omitempty" jsonschema:"Optional relative sub-directory under Head to inspect instead of the Head itself, e.g. projects/apps."`
	Depth int    `json:"depth,omitempty" jsonschema:"How many levels of children to include; defaults to 1, capped at 3."`
}
