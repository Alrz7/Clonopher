# MCP troubleshooting

## "payload <id> was not found"

The id came from a previous server run — the payload database is in-memory
and does not survive restarts. Use `list_payloads` to see what exists now.

## A payload sits in `queued` forever

Usually a generation-time failure that happened after insertion (e.g. the
LLM call for Info inference failed). Check `get_payload` logs. Clonopher
removes such payloads automatically on inference failure; if you see a
stuck `queued` payload, the server likely died mid-generation — restart it.

## Repeated 502 / "reset after 30s" errors

Your gateway chain (e.g. 9Router → Cloudflare Workers AI) is killing slow
requests. Fixes, in order:

1. Make sure the provider's `retry.retryables` includes transient types
   (`unavailable`, `connReset`, `timeout`, `rateLimited`, ...). Without
   `unavailable`, a 502 fails on the first attempt with no retry.
2. If all three attempts hit the same wall, the model is too slow for the
   gateway timeout — pick a faster model or a provider with a longer
   timeout. Changing models is the last lever, not the first.
3. Remember the server holds config in memory: after editing the config,
   call `reload_config`.

## Log order looks reversed in the CLI

The CLI dumps payload logs first, then global `[App]` logs — not
chronological. Read timestamps, not position.

## wait_payloads returns timedOut: true

Not an error: the payloads are still running. Call again with a larger
`timeoutSeconds` (capped at 600) or check `get_payload` for progress.

## cancel_payload says cancelled but files moved anyway

Cancellation is cooperative: work already in flight (a filesystem copy in
progress) finishes. The state becomes `cancelled` at the next context
check, not mid-syscall.

## get_config shows masked keys

Expected: `api_key` values are replaced with `"set"` so agents can inspect
config safely. The real keys are still used for provider calls.
