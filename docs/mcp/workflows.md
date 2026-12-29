# MCP workflows

Tools alone are not enough — these are the combinations that achieve goals.

## Organize a group of files

1. **Discover** — `get_options`: learn valid roots and policies.
2. **Inspect** (optional) — `inspect_root` on the target root to see what
   exists and pick a sensible `head`.
3. **Serve** — `serve_new_payload` with the files as `assets` (absolute
   paths). Omit `description` to let Clonopher infer it from content.
4. **Wait** — `wait_payloads` with the returned id.
5. **Inspect result** — `get_payload` if `state` is `failed` or you need
   details; the summary's `path` tells you where files landed.

## Organize whole directories

1. `get_options`.
2. `serve_all_files_as_payload` with `directories` (one or more absolute
   paths). Hidden files are skipped automatically; subdirectories are not
   traversed.
3. `wait_payloads` → `get_payload` as above.

## Batch independent jobs

1. `serve_multiple_payloads` with one `PayloadInput` per job.
2. `wait_payloads` with all returned ids at once.
3. Check summaries; `get_payload` only the ones that failed.

## Dry-run before touching files

1. Serve one payload with `actionPolicy: "none"`.
2. `get_payload` → read the chosen `path` and the decision logs.
3. Re-serve with `copy` or `move` once the decision looks right.

## Recover from a bad launch

1. `list_payloads` to find the payload (by id or name).
2. `cancel_payload` — works even while it is still generating.
3. Fix the input and serve again; the cancelled payload keeps its status
   for the audit trail.

## Tune the running server

1. Edit `clonopher.config.yaml` by hand.
2. `reload_config` (optionally with a new `path`).
3. `get_config` to confirm what the server now holds (keys masked).

## Rules of thumb

- Always use **absolute** paths for assets, directories, and explicit head
  paths; root titles come from `get_options`.
- Serving is async: never assume a payload finished when the serve tool
  returned — use `wait_payloads`.
- Runtime errors live on the payload status, not in the tool result.
- One payload per coherent group of files; use
  `serve_multiple_payloads` for unrelated groups.
