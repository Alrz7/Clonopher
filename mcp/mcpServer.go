package mcp

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func Setup() http.Handler {
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "clonopher",
			Version: "0.1.0",
		},
		nil,
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "serve_new_payload",
			Description: "Generate and serve one payload. " +
				"Assets are absolute file paths on this machine; Head is a root title " +
				"or an absolute directory path from get_options (a missing path is " +
				"created); ActionPolicy is one of " +
				"none, notify, copy, move. " +
				"Serving runs in the background: the tool returns immediately with the " +
				"payload id and name. Use wait_payloads or get_payload to follow it, " +
				"list_payloads for an overview. " +
				"Generation errors (bad paths, unknown policy) are returned immediately; " +
				"runtime errors are recorded on the payload status.",
		},
		ServeNewPayload(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "serve_multiple_payloads",
			Description: "Generate and serve several payloads in one operation, each " +
				"described by a PayloadInput. " +
				"Returns the id and name of every payload that was launched. " +
				"Same asynchronous behavior and error handling as serve_new_payload.",
		},
		ServeMultiplePayloads(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "serve_all_files_as_payload",
			Description: "Generate and serve one payload from files inside multiple directories. " +
				"Directories must be absolute paths on this machine. " +
				"Accepts one or more directory paths. " +
				"Hidden files and entries whose names start with '.' are excluded. " +
				"Only files directly inside each directory are included; subdirectories are not traversed. " +
				"Explicit asset file paths can also be provided alongside directories (assets is optional, directories alone are enough); all files are combined into a single payload. " +
				"Head is a root title or an absolute directory path from get_options (a missing path is created); " +
				"ActionPolicy is one of none, notify, copy, move. " +
				"Serving runs in the background: the tool returns immediately with the " +
				"payload id and name. Use wait_payloads or get_payload to follow it, " +
				"list_payloads for an overview. " +
				"Generation errors (bad paths, unknown policy) are returned immediately; " +
				"runtime errors are recorded on the payload status.",
		},
		ServeAllFilesAsPayload(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "get_options",
			Description: "List the configured roots and the action policies a payload " +
				"can use. Call this before serve_new_payload to learn valid Head and " +
				"ActionPolicy values.",
		},
		GetOptions(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "get_config",
			Description: "Show the full Clonopher configuration (roots, providers, " +
				"models, limits). API keys are masked, so it is safe to inspect.",
		},
		GetConfig(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "reload_config",
			Description: "Reload the Clonopher configuration from disk, optionally " +
				"from a new file path. Useful after editing the config by hand.",
		},
		ReloadConfig(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "list_payloads",
			Description: "Short overview of payloads, newest first: id, name, state, " +
				"current path, and the last error. Optionally filter by state or limit " +
				"the count.",
		},
		ListPayloads(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "get_payload",
			Description: "Full status of one payload: state, chosen destination, road, " +
				"actions, and recent logs. Use logLimit to keep the log output small.",
		},
		GetPayload(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "wait_payloads",
			Description: "Wait until the given payloads reach a terminal state " +
				"(completed, failed, cancelled) or the timeout elapses. Returns short " +
				"summaries; timedOut=true means some are still running.",
		},
		WaitPayloads(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "cancel_payload",
			Description: "Cancel a running payload by id or name: its context is " +
				"cancelled, in-flight work stops, and its state becomes cancelled. " +
				"Works while a payload is still being generated (e.g. while its Info " +
				"is being inferred from file content). Payloads that already " +
				"completed or failed keep their state.",
		},
		CancelPayload(),
	)

	mcp.AddTool(
		server,
		&mcp.Tool{
			Name: "inspect_root",
			Description: "Show a root's directory tree as a flat list of entries " +
				"with parentPath and depth, each with its stored brief. Explores " +
				"the target on demand; depth is capped at 3 levels.",
		},
		InspectRoot(),
	)

	return mcp.NewStreamableHTTPHandler(
		func(r *http.Request) *mcp.Server {
			return server
		},
		&mcp.StreamableHTTPOptions{},
	)
}
