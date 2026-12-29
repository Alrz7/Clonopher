# Clonopher Documentation

Clonopher is a context-aware file organizer powered by Go and Jev. It decides
where your files should live using directory structure, file content, and
configurable classifiers — not just filenames or extensions.

## For humans

| Doc | What it covers |
| --- | --- |
| [Getting started](getting-started.md) | Install, configure, first payload via CLI or API |
| [Configuration](configuration.md) | Config file layout, providers, retry, classifiers, actions |
| [Architecture](concepts/architecture.md) | How payloads, Jev, roots, and the global map fit together |
| [Payload lifecycle](concepts/payload-lifecycle.md) | States a payload moves through |
| [Action policies](concepts/action-policies.md) | `none`, `notify`, `copy`, `move` |
| [Classification](concepts/classification.md) | Classifiers, criteria, weighted decisions |
| [Content extraction](concepts/content-extraction.md) | How file content becomes an inferred description |

## For AI agents

| Doc | What it covers |
| --- | --- |
| [../SKILL.md](../SKILL.md) | Agent entry point: what Clonopher is and how to use it |
| [MCP overview](mcp/overview.md) | The MCP server, endpoint, and transport |
| [MCP setup](mcp/setup.md) | Connecting a client to a running Clonopher |
| [MCP tools reference](mcp/tools-reference.md) | Every tool: inputs, outputs, side effects, errors |
| [MCP workflows](mcp/workflows.md) | Tool combinations for common goals |
| [MCP examples](mcp/examples.md) | Concrete request/response examples |
| [MCP troubleshooting](mcp/troubleshooting.md) | Common failures and how to read them |

Machine-readable indexes: [llms.txt](../llms.txt) (short, linked) and
[llms-full.txt](../llms-full.txt) (everything merged).

## For contributors

| Doc | What it covers |
| --- | --- |
| [Contributing](development/contributing.md) | Build, test, and repo conventions |
| [Extending Clonopher](development/extending-clonopher.md) | Classifiers, actions, providers |
