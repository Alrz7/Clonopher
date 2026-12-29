# Extending Clonopher

## Classifiers (`.cls.yaml`)

Place files in `<config dir>/classifiers/`. A classifier defines what Jev
asks about your files and which actions its criteria trigger:

```yaml
type: qa
instructions: "Is this file a personal document or work-related?"
brief: "Sorts files by personal vs work context."
criteria:
  personal:
    description: "Files tied to personal life (bills, hobbies, travel)."
    action: CopyToPersonal
  work:
    description: "Files tied to jobs, projects, clients."
    action: CopyToWork
generate:
  infer_prompt: "Describe an existing directory in one sentence."
  compose_prompt: "Propose a name and brief for a new directory."
```

- `instructions` + `brief` become the Jev question and selection label.
- Each `criteria` entry binds a decision to an action by title.
- `generate` overrides the two LLM-driven prompts; empty fields fall back
  to built-in defaults.
- A classifier named `Default` replaces the built-in default classifier.

## Actions (`.act.yaml`)

Place files in `<config dir>/actions/`. Actions are reusable filesystem
operations (move, copy, notify variants) that classifier criteria reference
by title. Keep action titles stable — classifiers reference them by name.

## Providers

Add entries under `jev_providers.all` or `llm_providers.all` in the config:

```yaml
my-provider:
  url: https://api.example.com/v1/systemone
  api_key: "Bearer sk-..."
  models: [model-a, model-b]
  active_model: model-a
  question_limit: 25     # Jev pools
  criteria_limit: 40
  input_limit: 1500      # LLM pools: chars of extracted content per file
  retry:
    max_atempt: 3
    delay: 5s
    retryables: [httpDoError, networkConn, dnsResolution, connRefused,
                 connReset, connTimeout, tlsShake, timeout, rateLimited,
                 unavailable, internalServer]
```

Then point `active_provider` / `active_model` at it. Providers speak
OpenAI-compatible chat over HTTP; the transport classifies failures into
typed errors so the retryer can match on them.

## Adding an MCP tool

1. Write the handler in `mcp/mcphandlers.go`: an input struct with
   `jsonschema` tags, an output struct, and a closure returning
   `(*mcp.CallToolResult, Output, error)`.
2. Register it in `mcp/mcpServer.go` with a description that states side
   effects and error behavior.
3. Document it in `docs/mcp/tools-reference.md` and add a test in
   `mcp/mcphandlers_test.go`.

## Adding a payload state

States live in `app/core/coreStatus.go` (`PayloadState` constants +
`IsTerminal`). If the state is terminal, add it there and teach the TUI
marker switch in `app/core/coreTUI.go` about it.
