# Clonopher Configuration

This guide explains the configuration file used by Clonopher. Keep it next to your configuration file so users can adapt the sample to their own machine without changing the documentation.

## Example configuration

The example below is a starting point. Replace directory paths, provider URLs, model names, and credentials with values that work on your system.

```yaml
app:
  # Application version. Keep this in sync with the version you are running.
  version: v0.1.3

  # Runtime environment label.
  env: Development

  # Named destination roots. The key is the name users can pass to --dst;
  # the value must be an existing directory on the local machine.
  roots:
    work: /home/username/Documents/Clonopher
    downloads: /home/username/Downloads

  # Existing directory used when no destination is supplied to the CLI.
  # This is a directory path, not a key from the roots map.
  default_root: /home/username/Documents/Clonopher

  # Application run mode. The example configuration uses API mode.
  run_mode: api

  # Supported action policies: copy, move, notify, ask-copy, ask-move.
  action_policy: notify

  # Local directory where uploaded files are staged before processing.
  # Make sure the application can write to this directory.
  default_upload_dir: /home/username/Downloads/ClonopherUploads

jev_providers:
  # Providers used by Jev for structured decision-making.
  all:
    local-jev:
      # Jev-compatible endpoint exposed by the provider.
      url: http://127.0.0.1:11434/v1/systemone

      # Optional, depending on the provider. Do not commit real credentials.
      # api_key: Bearer YOUR_API_KEY

      # Models available through this provider.
      models:
        - tev1:0.8b

      # Must match one of the entries in models above.
      active_model: tev1:0.8b

    remote-jev:
      url: http://localhost:20128/v1/systemone
      api_key: Bearer YOUR_API_KEY
      models:
        - oc/jev-1.13-free
        - cf/@cf/cloudflare/clef-flash
      active_model: cf/@cf/cloudflare/clef-flash

  # Must match a key under jev_providers.all.
  active_provider: local-jev

llm_providers:
  # Providers used for language-generation tasks, such as directory descriptions.
  all:
    local-llm:
      url: http://127.0.0.1:11434/v1/chat/completions
      # api_key: Bearer YOUR_API_KEY
      models:
        - llama3.2:3b
      active_model: llama3.2:3b

    remote-llm:
      url: http://localhost:20128/v1/chat/completions
      api_key: Bearer YOUR_API_KEY
      models:
        - cf/@cf/mistralai/mistral-small-3.1-24b-instruct
        - cf/@cf/meta/llama-3.2-3b-instruct
      active_model: cf/@cf/mistralai/mistral-small-3.1-24b-instruct

  # Must match a key under llm_providers.all.
  active_provider: local-llm

api:
  # TCP port used by the HTTP API server.
  port: 6520
```

> **Note:** The model names and local endpoints above are examples. Use only models and endpoint paths supported by the provider you configure. Jev providers and LLM providers serve different request paths, so do not assume that one endpoint can be used for both.

## Configuration sections

### `app`

| Key | Description |
| --- | --- |
| `version` | Version label for the application. |
| `env` | Environment label, such as `Development` or `Production`. |
| `roots` | Map of named destination directories. The map key is the root name; the value is its filesystem path. |
| `default_root` | Existing directory path used by the CLI when no `--dst` value is provided. |
| `run_mode` | Application run mode. The sample uses `api`. |
| `action_policy` | Default behavior for file actions: `copy`, `move`, `notify`, `ask-copy`, or `ask-move`. |
| `default_upload_dir` | Directory used to store uploaded files before they are processed. It must be writable by Clonopher. |

**`roots` versus `default_root`:** `roots` defines named destinations, while `default_root` is a direct path. For example, `--dst work` selects the path assigned to the `work` key in `roots`; without `--dst`, the CLI uses `default_root`.

### `jev_providers`

Jev providers are used for Clonopher's structured decision-making flow.

Each entry under `jev_providers.all` defines a provider:

| Key | Description |
| --- | --- |
| `url` | Provider endpoint used for Jev requests. |
| `api_key` | Credential for providers that require authentication. |
| `models` | Models available through this provider. |
| `active_model` | Model selected for this provider. It should appear in `models`. |

`active_provider` selects one of the provider names under `all`.

### `llm_providers`

LLM providers are used for text-generation tasks. Their configuration follows the same structure as Jev providers, but they use the language-model request endpoint configured by the provider.

`active_provider` selects the provider used by the application. Its `active_model` should be one of that provider's listed models.

### `api`

| Key | Description |
| --- | --- |
| `port` | TCP port used by the API server. The sample uses `6520`. |

## Operating-system paths

Filesystem paths are machine-specific. Change every path in `roots`, `default_root`, and `default_upload_dir` to a directory that exists on the machine running Clonopher.

| Platform | Example path |
| --- | --- |
| Linux | `/home/alice/Documents/Clonopher` |
| macOS | `/Users/alice/Documents/Clonopher` |
| Windows | `C:/Users/Alice/Documents/Clonopher` |

Forward slashes are convenient in YAML, including on Windows. Do not assume that shell variables such as `$HOME` or `%USERPROFILE%` are expanded by Clonopher; use an explicit path unless your configuration loader documents variable expansion.

## CLI overrides

The root command accepts these configuration-related flags:

| Flag | Description |
| --- | --- |
| `-c`, `--config` | Load a configuration file from the supplied path. |
| `-r`, `--roots` | Override named roots using comma-separated `name:path` entries. |
| `-e`, `--env` | Override the environment label. |

The `cli` command also accepts:

| Flag | Description |
| --- | --- |
| `-s`, `--src` | Comma-separated source paths. Parentheses can group multiple files as one payload. |
| `-i`, `--info` | Comma-separated descriptions corresponding to source paths. Use `-` to skip a description. |
| `-d`, `--dst` | Destination root name from `roots`, or a directory path. |
| `-p`, `--policy` | Action policy: `copy`, `move`, `notify`, `ask-copy`, or `ask-move`. |
| `-l`, `--loglevel` | CLI log level. |

The `api` command accepts `-P` / `--port` to override the API port.

Run `clonopher --help`, `clonopher cli --help`, or `clonopher api --help` to see the flags supported by the version installed on your machine.

## Before running Clonopher

- [ ] Replace the sample filesystem paths with paths that exist on your machine.
- [ ] Make sure `default_root` points to an existing directory.
- [ ] Make sure the directories in `roots` exist and are accessible.
- [ ] Make sure `default_upload_dir` is writable by Clonopher.
- [ ] Set each `active_provider` to a provider name defined under its `all` section.
- [ ] Set each `active_model` to a model listed under that provider.
- [ ] Configure credentials locally and keep real API keys out of public repositories.
- [ ] Check that the API port is available when running API mode.

## Keep credentials private

Do not publish real API keys, tokens, or passwords in this file. Keep personal configuration out of version control, and provide users with this guide and a sanitized sample instead.
