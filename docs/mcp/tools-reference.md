# MCP tools reference

One section per tool. All serve tools share the same asynchronous contract:
generation/validation errors return immediately as tool errors; runtime
work happens in the background and is visible through the monitoring tools.

## PayloadInput (shared shape)

The serve tools accept a `PayloadInput`:

| Field | Req | Meaning |
| --- | --- | --- |
| `name` | yes | Payload name. |
| `head` | yes | Destination: a root title from `get_options`, or an absolute directory path. A missing path is created. |
| `description` | no | Description of the payload. If omitted, Clonopher infers one from the assets' content via the LLM. |
| `assets` | yes* | Absolute file paths on this machine. (*optional in `serve_all_files_as_payload`, where `directories` can stand alone) |
| `actionPolicy` | yes | One of `none`, `notify`, `copy`, `move`. |
| `submit` | no | Submit the payload immediately; omit for default behavior. |
| `commit` | no | Custom commit message/value. |
| `jevProvider`, `llmProvider`, `jevModel`, `llmModel` | no | Provider/model overrides; omitted values are resolved from config. |

---

## serve_new_payload

- **Purpose**: generate and serve one payload.
- **When to use**: the default entry point for organizing a set of files.
- **Inputs**: `PayloadInput` (see above).
- **Outputs**: `{ payload: { id, name } }`.
- **Side effects**: creates destination directories if missing; depending on
  `actionPolicy`, copies or moves files; writes `.clonopher.yaml` helper
  files into submitted directories.
- **Errors**: bad paths, unknown policy → immediate tool error. Runtime
  errors → recorded on the payload status (see `get_payload`).
- **Workflow**: `get_options` → `serve_new_payload` → `wait_payloads` /
  `get_payload`.

## serve_multiple_payloads

- **Purpose**: generate and serve several payloads in one operation.
- **When to use**: batching independent organizing jobs (e.g. one payload
  per source directory).
- **Inputs**: `{ payloads: PayloadInput[] }`.
- **Outputs**: `{ payloads: { id, name }[] }` — every launched payload.
- **Side effects / errors / workflow**: identical to `serve_new_payload`,
  per payload.

## serve_all_files_as_payload

- **Purpose**: one payload built from the files inside multiple directories.
- **When to use**: "organize everything in these folders" — the caller does
  not enumerate files.
- **Inputs**: `PayloadInput` plus `directories` (absolute paths). `assets`
  is optional here and merged with the directory contents.
- **Selection rules**: hidden files and names starting with `.` are
  excluded; only files directly inside each directory are included;
  subdirectories are not traversed.
- **Outputs**: `{ payload: { id, name } }` (single combined payload).
- **Side effects / errors / workflow**: same as `serve_new_payload`.

## get_options

- **Purpose**: list configured roots and valid action policies.
- **When to use**: first call before serving — learn valid `head` and
  `actionPolicy` values.
- **Inputs**: none.
- **Outputs**: `{ roots: {name: path}, action_policies: {policy: description} }`.
- **Side effects**: none (read-only).
- **Errors**: config load failure only.

## get_config

- **Purpose**: show the full running configuration.
- **When to use**: inspecting roots, providers, models, limits; `api_key`
  values are masked, so it is safe for agents.
- **Inputs**: none. **Outputs**: `{ config: {...} }`.
- **Side effects**: none (read-only).

## reload_config

- **Purpose**: reload configuration from disk.
- **When to use**: after editing the config file by hand — the running
  server holds its config in memory.
- **Inputs**: `{ path?: string }` — omit to reload the current file.
- **Outputs**: `{ message }`.
- **Side effects**: replaces the in-memory config; in-flight payloads keep
  their already-resolved providers.
- **Errors**: unreadable/invalid config file.

## list_payloads

- **Purpose**: short overview of payloads, newest first.
- **When to use**: discovering running/completed payloads, or finding the
  id of a payload you launched earlier.
- **Inputs**: `{ state?: string, limit?: number }` — filter by state;
  omit limit for all.
- **Outputs**: `{ count, payloads: PayloadSummary[] }` where a summary is
  `{ id, name, state, path?, error?, updatedAt }`.
- **Side effects**: none (read-only).

## get_payload

- **Purpose**: full status of one payload.
- **When to use**: after `wait_payloads` reports a terminal state, or to
  inspect progress/errors of a running payload.
- **Inputs**: `{ id: string, logLimit?: number }` — `logLimit` keeps the
  log output small.
- **Outputs**: the full `Status` object (state, path, logs, timestamps).
- **Errors**: unknown id → tool error `payload <id> was not found`.
- **Side effects**: none (read-only).

## wait_payloads

- **Purpose**: block until payloads reach a terminal state or timeout.
- **When to use**: right after a serve tool — the standard way to follow
  asynchronous work.
- **Inputs**: `{ ids: string[], timeoutSeconds?: number }` — default 60s,
  capped at 600s.
- **Outputs**: `{ timedOut: boolean, payloads: PayloadSummary[] }`.
  `timedOut: true` means some payloads are still running; call again or
  raise the timeout.
- **Errors**: empty `ids` → tool error.
- **Side effects**: none beyond waiting.

## cancel_payload

- **Purpose**: cancel a running payload by id or name.
- **When to use**: stopping work that is taking too long or was launched by
  mistake. Works even while the payload is still being generated (e.g.
  while its Info is inferred from file content).
- **Inputs**: `{ id?: string, name?: string }` — id wins; if both are given
  and the id is unknown, it is an error. Name lookup picks the **newest**
  matching payload.
- **Outputs**: `{ payload: PayloadSummary }` — state `cancelled`, unless the
  payload was already terminal (completed/failed keep their state).
- **Side effects**: cancels the payload's context; in-flight LLM/Jev calls
  abort at the next context check.
- **Errors**: neither id nor name given; unknown id; no payload with that
  name.

## inspect_root

- **Purpose**: show a root's directory tree as a flat list.
- **When to use**: before choosing a `head`, to understand what already
  exists under a root.
- **Inputs**: `{ head: string, path?: string, depth?: number }` — `head` is
  a root title or absolute path; `path` is an optional sub-directory under
  it; `depth` defaults to 1, capped at 3.
- **Outputs**: `{ root: {name, path, brief?, explored}, entries: [{name,
  path, parentPath, brief?, explored, depth}] }`.
- **Side effects**: may explore the target on demand (populates the global
  map and can write `.clonopher.yaml` helpers for submitted directories).
- **Errors**: empty `head`; unknown root/path.
