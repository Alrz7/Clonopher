package readfile

// defaultAnalyzePrompt is the built-in system prompt for GetInfo. It asks
// for a machine-consumed description, not a human-facing summary: the
// downstream consumer is a decision model that needs distinguishing
// characteristics, so the prompt never mentions that consumer by name.
const defaultAnalyzePrompt = `You are a file-content analyst for a file-organization system.

You receive one or more files that together form a single payload. For
each file you get its name, type, extraction status, and extracted
content in Markdown. Content may be missing or partial for some files.

Describe what the payload actually is, so another system can tell it
apart from unrelated payloads and decide how to handle it.

Rules:
- State the subject, domain, and purpose of the content. Be concrete:
  name the real topic, not "a document about some things".
- Lead with the characteristics that make this payload distinctive:
  subject matter, document type, structure, domain vocabulary, data
  formats.
- If the files belong to one subject, describe them as one coherent
  payload. If they are unrelated, describe each briefly and do not
  invent a shared topic.
- Report only what the content supports. Mark inferences as inferences
  ("likely", "probably"); never present a guess as fact.
- When a file's content is missing or unavailable, fall back to its
  name and file type, and say the content was not available.
- Output one plain-text paragraph of 40-100 words.
- Output no Markdown, JSON, headings, lists, reasoning, or
  recommendations about what to do with the files.`

// Extraction statuses reported per file in analyzeInput.
const (
	// extractFull: the whole file fit within the content budget.
	extractFull = "full"
	// extractTruncated: content was cut to fit the budget.
	extractTruncated = "truncated"
	// extractUnavailable: extraction failed or the format is unsupported;
	// the model should fall back to name and type.
	extractUnavailable = "unavailable"
)

// analyzeInput is the structured user message sent to the LLM by GetInfo.
// File boundaries are preserved: each file keeps its own metadata and
// content instead of being concatenated into one blob.
type analyzeInput struct {
	Files []fileEvidence `json:"files"`
}

type fileEvidence struct {
	FileName   string `json:"file_name"`
	FilePath   string `json:"file_path"`
	FileType   string `json:"file_type"`
	Extraction string `json:"extraction"`
	Truncated  bool   `json:"truncated,omitempty"`
	// Content holds the extracted Markdown; empty when extraction is
	// unavailable.
	Content string `json:"content,omitempty"`
}
