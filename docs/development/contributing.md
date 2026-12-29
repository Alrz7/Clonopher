# Contributing

## Build and test

```bash
go build ./...        # compile everything
go vet ./...          # static checks
go test ./...         # full suite
gofmt -l .            # formatting check (fix with gofmt -w)
```

Some tests are environment-dependent and skip/fail without setup:

- `TestLln` (providers) needs a real API key.
- `TestConcurrentPayloadUpload` needs a live server on `:6520`.

## Conventions

- Standard library first; avoid new dependencies without a concrete reason.
- Small, consumer-oriented interfaces; no speculative abstraction.
- Typed errors via `loggy.AppErr` with an `ErTp` type and the origin
  wrapped (`%w`-style), so retryers can match on them.
- Contexts propagate: every long-running call takes a `context.Context`
  parented to the caller's (payloads parent everything to `Payload.Ctx`).
- Code and comments stay in English.
- Run the smallest meaningful validation for your change, not always the
  whole suite.

## Repo map

See [concepts/architecture.md](../concepts/architecture.md#code-layout) for
the package layout. Payload behavior lives in `app/core/`, filesystem and
directory context in `app/burrow/`, providers in `app/providers/`, content
extraction in `app/readfile/`, and the MCP surface in `mcp/`.

## Before opening a PR

- `go build ./...` and `go vet ./...` clean.
- New non-trivial logic has at least one small test.
- Config-shape changes are reflected in `docs/configuration.md`.
- New MCP tools are documented in `docs/mcp/tools-reference.md` and
  registered with a description that states side effects and error
  behavior.
