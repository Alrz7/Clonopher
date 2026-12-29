# Action policies

The action policy decides what happens to files after the destination is
chosen. Four policies exist (`internal.Plc*`):

| Policy | What happens |
| --- | --- |
| `none` | Dry run: the payload is classified and a destination is decided, but nothing is submitted and no file is moved or copied. |
| `notify` | Submits the destination (creates the chosen folder and its `.clonopher.yaml` helper) but copies and moves nothing; source files stay in place. |
| `copy` | Submits the destination and copies all assets into it. |
| `move` | Submits the destination and moves all assets into it. |

## Choosing one

- Per payload: the `actionPolicy` field of `PayloadInput` (MCP tools, API
  requests) or `--policy` (CLI).
- Default: `app.action_policy` in the config; an unknown value is rejected
  at generation time rather than silently skipped.

## Examples

Given `Downloads/report.pdf` and destination root `Documents`:

- `move` → `report.pdf` ends up inside the chosen folder under `Documents`;
  it no longer exists in `Downloads`.
- `copy` → same folder, but the original stays in `Downloads`.
- `notify` → the folder and helper file appear under `Documents`; the file
  itself is untouched in `Downloads`.
- `none` → nothing on disk changes; you only learn where it *would* go.

`notify` is the safe default for experimentation: you get the decision
structure without touching your files.
