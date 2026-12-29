# Getting started

## Install

Clonopher is a single Go binary. Build it from source:

```bash
git clone https://github.com/Alrz7/Clonopher
cd Clonopher
go build -o clonopher .
```

Cross-platform builds (Linux, Windows, macOS) are provided by the Makefile:

```bash
make build        # all three platforms into bin/
make build-linux  # just Linux
```

## Configure

Clonopher looks for its config in the application config directory
(`~/.config/clonopher/clonopher.config.yaml` on Linux). A minimal config:

```yaml
app:
  roots:
    Downloads: /home/user/Downloads
    Documents: /home/user/Documents
  default_root: /home/user/Downloads
  action_policy: notify

api:
  port: 6520

jev_providers:
  active_provider: my-jev
  active_model: my-jev-model
  all:
    my-jev:
      url: http://localhost:20128/v1/systemone
      api_key: "Bearer sk-..."

llm_providers:
  active_provider: my-llm
  active_model: my-llm-model
  all:
    my-llm:
      url: https://api.example.com/v1
      api_key: "Bearer sk-..."
```

See [configuration.md](configuration.md) for the full layout including retry
behavior, classifiers, and actions.

## First run: CLI

```bash
clonopher -c ./config.yaml cli \
  --src "/home/user/Downloads/report.pdf" \
  --info "quarterly report" \
  --dst Downloads \
  --policy copy
```

Clonopher classifies the file, Jev picks a destination inside the root, and
the file is copied there. The CLI needs a real terminal (it renders a live
payload view).

## First run: API + MCP

```bash
clonopher -c ./config.yaml api --port 6520
```

This serves:

- the HTTP API under `/api/v1/...` (see the README),
- an embedded web UI,
- the MCP server at `/mcp` (see [mcp/overview.md](mcp/overview.md)).

Point any MCP client at `http://localhost:6520/mcp` and you can organize
files by calling the tools directly — see [mcp/setup.md](mcp/setup.md).

## What just happened

1. The payload was generated: assets, destination head, description, policy.
2. A background worker explored the destination tree and inferred directory
   descriptions where missing.
3. Jev selected relevant classifiers and decided a destination directory.
4. The payload was submitted (destination folder + `.clonopher.yaml` helper)
   and the action policy applied (copy/move/notify).
5. Final state: `completed` (or `failed` / `cancelled`).

Details: [concepts/payload-lifecycle.md](concepts/payload-lifecycle.md).
