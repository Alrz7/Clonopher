# MCP examples

Concrete request/response shapes. Ids and paths are illustrative.

## Single file, let Clonopher describe it

Request:

```json
{
  "name": "quarterly report",
  "head": "Documents",
  "assets": ["/home/user/Downloads/report.pdf"],
  "actionPolicy": "copy"
}
```

Response:

```json
{ "payload": { "id": "p-8f3a...", "name": "quarterly report" } }
```

`description` was omitted, so the payload's Info is inferred from the PDF's
extracted content before serving begins.

## Whole folders, notify policy

Request:

```json
{
  "name": "spring cleanup",
  "head": "/home/user/Documents/archive-2026",
  "directories": ["/home/user/Downloads", "/home/user/Pictures/screens"],
  "actionPolicy": "notify"
}
```

Notes: `head` is an absolute path that does not exist yet — it will be
created. Hidden files (e.g. `.DS_Store`) are excluded; only files directly
inside each directory are included.

## Batch: one payload per source

```json
{
  "payloads": [
    { "name": "receipts", "head": "Documents", "assets": ["/home/user/Downloads/r1.pdf", "/home/user/Downloads/r2.pdf"], "actionPolicy": "move" },
    { "name": "notes", "head": "Documents", "assets": ["/home/user/Downloads/n1.md"], "actionPolicy": "copy" }
  ]
}
```

Returns one `{ id, name }` per payload.

## Waiting for results

```json
// request
{ "ids": ["p-8f3a...", "p-2c1d..."], "timeoutSeconds": 120 }

// response
{
  "timedOut": false,
  "payloads": [
    { "id": "p-8f3a...", "name": "quarterly report", "state": "completed",
      "path": "/home/user/Documents/reports", "updatedAt": "..." },
    { "id": "p-2c1d...", "name": "notes", "state": "failed",
      "error": "type: unavailable | message: ... | origin: ...",
      "updatedAt": "..." }
  ]
}
```

The failed payload's `error` field holds the most recent error log entry;
call `get_payload` for its full log history.

## Cancelling by name

```json
{ "name": "spring cleanup" }
```

Cancels the newest payload with that name. If you already have the id,
prefer `{ "id": "..." }`.
