# MCP overview

Clonopher exposes an MCP server so AI agents can organize files directly.

## What it is

- Transport: **Streamable HTTP** (MCP spec), mounted by the API server.
- Endpoint: `http://<host>:<api.port>/mcp` (default port `6520`).
  Accepts `POST`, `GET`, and `DELETE`.
- Server identity: name `clonopher`, version `0.1.0`.
- Capabilities: **tools only** (no MCP resources or prompts are
  implemented — do not expect them).

## Tool groups

| Group | Tools |
| --- | --- |
| Serving | `serve_new_payload`, `serve_multiple_payloads`, `serve_all_files_as_payload` |
| Discovery | `get_options`, `get_config`, `reload_config`, `inspect_root` |
| Monitoring | `list_payloads`, `get_payload`, `wait_payloads` |
| Control | `cancel_payload` |

Full contract for each tool: [tools-reference.md](tools-reference.md).
Goal-oriented combinations: [workflows.md](workflows.md).

## Key mental model

Serving a payload is **asynchronous**: the serve tools validate and launch
work, then return immediately with the payload's id and name. Everything
long-running (exploration, LLM inference, Jev decisions, file actions)
happens in background workers. Follow progress with `wait_payloads` or
`get_payload`; stop it with `cancel_payload`.

Generation errors (bad paths, unknown policy) come back as tool errors
immediately; runtime errors are recorded on the payload's status instead.
