# Architecture

```text
             CLI                          HTTP API / MCP
              \                            /
               +-------- Payloads --------+
                            |
                     Worker / Serve
                            |
              +-------------+-------------+
              |                           |
        Jev decision core           Directory context
              |                     Root → Directories
      Relevant classifiers          Per-Root Global Map
       Weighted decisions                  |
              +-------------+-------------+
                            |
                     Filesystem action
                            |
                  Continue or complete
```

## Pieces

- **Payload** — one unit of work: assets (files), a head (destination root
  or directory), a description, an action policy, and optional provider
  overrides. Created by `PayloadInput.Generate()`, executed by
  `Payload.Serve()`.
- **Root** — a named directory from `app.roots`. Each root owns a shared
  **global map** of directories Clonopher has already explored, so concurrent
  payloads reuse discovered context instead of re-exploring.
- **Directory** — a node in the tree under a root. Carries an optional
  `DirInfo` (name, brief) inferred by the LLM and persisted as a
  `.clonopher.yaml` helper file.
- **Jev** — the decision core. It answers structured questions: which
  classifiers are relevant for this payload, and which destination directory
  fits best. Oversized question/criteria sets are split losslessly and
  reduced in rounds (`ComparedSend`).
- **Classifiers** — user-defined judgment units (`.cls.yaml`), each with
  instructions, a brief, and criteria that map to actions.
- **Workers** — payloads run concurrently in the background (CLI or
  API/MCP mode); each moves through the [lifecycle states](payload-lifecycle.md).

## Two providers, two jobs

- **Jev provider**: fast, decision-shaped calls (questions → answers).
- **LLM provider**: text generation — describing directories, and inferring
  payload descriptions from extracted file content when none was provided.

Both are configurable pools with per-pool retry policies
(see [configuration.md](../configuration.md)).

## Code layout

```text
.
├── api/                  # HTTP routes + handlers (mounts the MCP server)
├── app/
│   ├── burrow/           # Directory tree, roots, global map
│   ├── config/           # Config types and loading
│   ├── core/             # Payload generation, serve loop, status, TUI
│   ├── providers/        # Jev + LLM provider types, HTTP transport, retry
│   ├── readfile/         # File content extraction + LLM analysis
│   └── appConfig.go      # Cobra commands (cli, api) and flags
├── internal/
│   ├── fileSystem/       # Filesystem helpers, staging
│   ├── loggy/            # Logging, typed errors, retryer
│   └── ...
├── mcp/                  # MCP server: tools + handlers
└── ext/client/           # Embedded web UI (Vite/React)
```
