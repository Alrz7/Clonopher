# Payload lifecycle

A payload moves through these states (`core.PayloadState`):

```text
queued → exploring → inferring → selecting_classifiers → classifying
       → generating → modifying → waiting/retrying → submiting → commiting
       → completed | failed | cancelled
```

Terminal states: `completed`, `failed`, `cancelled`.

| State | Meaning |
| --- | --- |
| `queued` | Generated, not yet served. |
| `exploring` | Walking the destination tree to build directory context. |
| `inferring` | Asking the LLM to describe directories (or the payload itself) that lack descriptions. |
| `selecting_classifiers` | Jev picking which classifiers apply to this payload. |
| `classifying` | Running the selected classifiers' questions. |
| `generating` | Producing the plan/decision output. |
| `modifying` | Adjusting the destination per classifier decisions. |
| `waiting` / `retrying` | Backing off and retrying a transient failure. |
| `submiting` | Writing the destination folder and its `.clonopher.yaml` helper. |
| `commiting` | Applying the action policy (copy/move files). |
| `completed` / `failed` / `cancelled` | Terminal. |

## Cancellation

Every payload owns a `context.Context` that parents all of its downstream
work (LLM calls, Jev calls, exploration). Cancelling it:

- aborts whatever the payload is doing at that moment,
- makes `Serve` finish with state `cancelled` instead of `failed`,
- works even while the payload is still being generated (e.g. while its
  description is being inferred from file content).

Via MCP this is the `cancel_payload` tool; in CLI mode the process simply
exits.

## Status and logs

Each payload carries a `Status`: id, name, state, chosen path, iteration
count, timestamps, and a log list. `list_payloads` / `get_payload` (MCP) and
the CLI's live view render from it. Note: `Payload.GetState()` returns a
JSON blob describing the *working context* for Jev questions, not the
lifecycle state — lifecycle state lives on `Status.State`.
