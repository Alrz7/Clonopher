# Content extraction

When a payload has no description, Clonopher infers one from the assets'
actual content (`app/readfile/`). This is what makes "organize my files"
work without the caller writing descriptions by hand.

## Pipeline

1. **Validate**: the LLM provider's `input_limit` (characters per file) must
   be set or default (`1500`); below the minimum (`300`) generation fails
   with a clear message.
2. **Extract** per file:
   - Documents (pdf, docx, odt, xlsx, pptx, html, epub) go through tabula's
     pure-Go path: headings plus meaningful chunks as markdown.
   - Plain text extensions are read raw.
   - Unknown extensions get a binary sniff (NUL bytes + non-printable
     share) — text-like files are kept, clearly binary ones are marked.
3. **Analyze**: the extracted results are packed into a structured prompt
   (one evidence block per file, file boundaries preserved) and sent to the
   LLM, which answers with a plain machine-consumed description (roughly
   40–100 words).
4. **Feed downstream**: the inferred description becomes the payload's
   `Info` and flows into Jev questions like any user-provided description.

## Failure behavior

Extraction failure for a single file downgrades that file to an
`unavailable` evidence status — the payload continues with the rest. A
failure of the whole inference step cancels the payload and removes it from
the payload database so it does not linger as `queued`.

## Limits

- Chunk selection is deterministic (document order); one oversized chunk
  keeps its head.
- OCR for scanned PDFs is not enabled by default (requires building with
  `-tags ocr` and Tesseract installed).
