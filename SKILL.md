---
name: clonopher
description: Organize files on the user's machine with Clonopher, a context-aware file organizer exposed as an MCP server. Use when the user asks to sort, organize, or file away documents, downloads, or images, or to connect an agent to Clonopher.
---

# Clonopher

Clonopher organizes files using their content, directory context, and
configurable classifiers — not just filenames. It runs as a CLI, an HTTP
API, and an MCP server. As an agent, you interact with it through MCP.

## Core facts

- Endpoint: `http://localhost:6520/mcp` (Streamable HTTP; port configurable
  via `api.port`).
- Tools only — no MCP resources or prompts.
- Serving is **asynchronous**: serve tools validate and launch, then return
  `{ id, name }` immediately. Follow with `wait_payloads` / `get_payload`;
  stop with `cancel_payload`.
- Generation errors (bad paths, unknown policy) return as tool errors
  immediately; runtime errors land on the payload status.
- Always use **absolute file paths**. `head` is a root title from
  `get_options` or an absolute directory path (a missing path is created).
- Action policies: `none` (dry run), `notify` (submit destination only),
  `copy`, `move`.
- If `description` is omitted, Clonopher infers it from file content via
  the LLM — no need to describe every file yourself.

## Standard workflow

1. `get_options` → valid roots and policies.
2. `inspect_root` (optional) → see what exists under the target.
3. `serve_new_payload` / `serve_all_files_as_payload` /
   `serve_multiple_payloads` → launch.
4. `wait_payloads` → block until terminal states or timeout.
5. `get_payload` → inspect results, errors, chosen path.

## Progressive disclosure

Read only what the task needs:

- Tool contracts (inputs, outputs, side effects, errors):
  [docs/mcp/tools-reference.md](docs/mcp/tools-reference.md)
- Goal-oriented tool combinations:
  [docs/mcp/workflows.md](docs/mcp/workflows.md)
- Request/response examples: [docs/mcp/examples.md](docs/mcp/examples.md)
- Failure diagnosis: [docs/mcp/troubleshooting.md](docs/mcp/troubleshooting.md)
- Config shape (providers, retry, classifiers):
  [docs/configuration.md](docs/configuration.md)
- How decisions and extraction work:
  [docs/concepts/](docs/index.md)

Machine-readable alternative index: [llms.txt](llms.txt).
