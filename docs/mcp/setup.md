# MCP setup

## 1. Start Clonopher in server mode

```bash
clonopher -c ./config.yaml api --port 6520
```

The MCP server lives at `http://localhost:6520/mcp`.

## 2. Connect a client

Any MCP client that speaks Streamable HTTP works. Example client config:

```json
{
  "mcpServers": {
    "clonopher": {
      "url": "http://localhost:6520/mcp"
    }
  }
}
```

For clients that need a command instead of a URL, run Clonopher's api mode
and point the client at the URL above; Clonopher itself does not ship an
stdio MCP mode.

## 3. Verify

Call `get_options` — it should return your configured roots and the four
action policies. If it errors, the server is not reachable or the config
failed to load.

## Notes

- `api.port` in the config defaults to `6520`; the `--port` flag overrides
  it for one run.
- Config changes made by hand need `reload_config` (or a restart) to take
  effect — the running server holds its config in memory.
- `get_config` masks `api_key` values, so it is safe to call from an agent.
