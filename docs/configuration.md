# Configuration

Clonopher loads its config from the application config directory by default
(`~/.config/clonopher/clonopher.config.yaml` on Linux). Override with
`-c / --config` (a file path or a directory containing
`clonopher.config.yaml`).

Top-level sections:

```yaml
app:              # roots, defaults, policy, env, upload dir
api:              # HTTP/MCP server port
jev_providers:    # decision provider pool + active selection
llm_providers:    # language-model provider pool + active selection
cli:              # CLI log level
```

## app

| Key | Meaning |
| --- | --- |
| `roots` | Friendly root name → absolute directory path. |
| `default_root` | Destination used when no `--dst` is given (path or root name). |
| `default_upload_dir` | Where API-uploaded files are staged. |
| `action_policy` | Default policy: `none`, `notify`, `copy`, `move`. |
| `env` | Application environment (e.g. `development`). |
| `root_exploring_depth` | How deep root exploration goes. |
| `run_mode` | Runtime mode (`api` for server mode). |

## Providers (jev_providers / llm_providers)

Two roles, two pools:

- **Jev providers** answer decision questions (which classifiers are
  relevant, which destination fits).
- **LLM providers** generate text (directory descriptions, payload
  descriptions from file content).

```yaml
jev_providers:
  all:
    my-jev:
      url: http://localhost:20128/v1/systemone
      api_key: "Bearer sk-..."
      models: [model-a, model-b]
      active_model: model-a
      question_limit: 25      # max questions per Jev request
      criteria_limit: 40      # max criteria per Jev request
      retry:
        max_atempt: 3
        delay: 5s
        retryables: [httpDoError, networkConn, dnsResolution, connRefused,
                     connReset, connTimeout, tlsShake, timeout, rateLimited,
                     unavailable, internalServer]
  active_provider: my-jev
  active_model: model-a
```

Field notes:

- `question_limit` / `criteria_limit` cap oversized requests; Clonopher
  reduces large sets in rounds instead of panicking.
- `retry.retryables` are typed error classes (`loggy.ErTp`); transient ones
  (502/503, connection resets, timeouts, rate limits) should be listed so a
  hiccup does not kill the payload on the first attempt.
- `input_limit` (LLM providers) caps extracted file content in characters
  per file when a payload description is inferred from content. Default
  `1500`; anything below `300` is rejected at generation time.
- A provider-level `retryer` on the pool (`jev_providers.retryer`) applies
  to the whole pool.

## Classifiers

Classifier files live in `<config dir>/classifiers/*.cls.yaml`. Each
classifier owns:

```yaml
type: qa            # Jev question type
instructions: ...   # what this classifier judges
brief: ...          # short description shown to Jev
criteria:
  by_title:
    description: ...
    action: ByTitle   # action instance title
generate:
  infer_prompt: ...   # overrides the LLM prompt that describes an
  compose_prompt: ... # existing directory / proposes a new one
```

See [concepts/classification.md](concepts/classification.md).

## Actions

Action files live in `<config dir>/actions/*.act.yaml` and define reusable
filesystem actions (copy, move, notify variants) that classifiers reference
by title. See [development/extending-clonopher.md](development/extending-clonopher.md).

## Helper files

Every directory Clonopher submits gets a `.clonopher.yaml` helper file
describing it. Descriptions inferred by the LLM are stored there and reused
by later payloads, so directory knowledge accumulates across runs.
