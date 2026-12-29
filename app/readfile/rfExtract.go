package readfile

import (
	"clonopher/internal/loggy"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/tsawler/tabula"
)

// docExts are the formats tabula extracts natively (pure Go, no OCR tag
// needed for text-bearing documents).
var docExts = map[string]bool{
	".pdf":  true,
	".docx": true,
	".odt":  true,
	".xlsx": true,
	".pptx": true,
	".html": true,
	".htm":  true,
	".epub": true,
}

// textExts are plain-text formats read directly instead of run through
// tabula.
var textExts = map[string]bool{
	".txt":      true,
	".md":       true,
	".markdown": true,
	".csv":      true,
	".tsv":      true,
	".json":     true,
	".yaml":     true,
	".yml":      true,
	".xml":      true,
	".log":      true,
	".go":       true,
	".py":       true,
	".js":       true,
	".ts":       true,
	".sql":      true,
	".sh":       true,
}

// extractFile pulls usable content out of one asset, capped at limit
// characters. Extraction failures never abort the payload: they downgrade
// the file to extractUnavailable and the LLM falls back to its name.
func extractFile(path string, limit int) fileEvidence {
	fe := fileEvidence{
		FileName: filepath.Base(path),
		FilePath: path,
		FileType: strings.TrimPrefix(strings.ToLower(filepath.Ext(path)), "."),
	}
	if fe.FileType == "" {
		fe.FileType = "unknown"
	}

	ext := strings.ToLower(filepath.Ext(path))
	var content string
	var truncated bool

	switch {
	case docExts[ext]:
		content, truncated = fromTabula(path, limit)
	case textExts[ext]:
		content, truncated = fromRawText(path, limit)
	default:
		// Unknown extension: sniff for text so extensionless files
		// (Makefile, Dockerfile, notes) still contribute content.
		var ok bool
		content, truncated, ok = sniffText(path, limit)
		if !ok {
			fe.Extraction = extractUnavailable
			return fe
		}
	}

	switch {
	case content == "":
		fe.Extraction = extractUnavailable
	case truncated:
		fe.Extraction = extractTruncated
		fe.Truncated = true
	default:
		fe.Extraction = extractFull
	}
	fe.Content = content
	return fe
}

// fromTabula extracts semantic chunks and renders the ones that fit the
// budget as Markdown. Chunks are taken in document order: tabula's chunker
// is semantic, and early chunks carry titles and introductions, so this
// favors structurally important content over an arbitrary first-N-characters
// slice.
func fromTabula(path string, limit int) (string, bool) {
	chunks, warnings, err := tabula.Open(path).
		ExcludeHeadersAndFooters().
		Chunks()
	if err != nil {
		loggy.AddNewf(loggy.PdLWarn, "readfile: extraction failed for %v: %v", path, err)
		return "", false
	}
	for _, w := range warnings {
		loggy.AddNewf(loggy.PdLWarn, "readfile: %v: %v", path, w.Message)
	}

	var b strings.Builder
	used := 0
	truncated := false
	for _, ch := range chunks.Chunks {
		n := utf8.RuneCountInString(ch.Text)
		if used+n > limit {
			truncated = true
			if used == 0 {
				// One chunk larger than the whole budget: keep its
				// head rather than dropping the file entirely.
				b.WriteString(headRunes(ch.Text, limit))
			}
			break
		}
		if ch.Metadata.SectionTitle != "" {
			b.WriteString("## ")
			b.WriteString(ch.Metadata.SectionTitle)
			b.WriteString("\n\n")
		}
		b.WriteString(ch.Text)
		b.WriteString("\n\n")
		used += n
	}
	if b.Len() == 0 {
		return "", false
	}
	return strings.TrimSpace(b.String()), truncated
}

// fromRawText reads a plain-text file; only the content handed to the LLM
// is capped at limit runes, and headRunes cuts on a rune boundary.
func fromRawText(path string, limit int) (string, bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		loggy.AddNewf(loggy.PdLWarn, "readfile: read failed for %v: %v", path, err)
		return "", false
	}
	s := string(b)
	if utf8.RuneCountInString(s) <= limit {
		return strings.TrimSpace(s), false
	}
	return strings.TrimSpace(headRunes(s, limit)), true
}

// sniffText reports whether an unknown-extension file is text, returning
// its (possibly truncated) content. It checks for NUL bytes and a high
// share of non-printable characters, the classic binary-file tells.
func sniffText(path string, limit int) (content string, truncated, isText bool) {
	b, err := os.ReadFile(path)
	if err != nil {
		loggy.AddNewf(loggy.PdLWarn, "readfile: read failed for %v: %v", path, err)
		return "", false, false
	}
	head := b
	if len(head) > 512 {
		head = head[:512]
	}
	printable, total := 0, 0
	for _, c := range head {
		if c == 0 {
			return "", false, false
		}
		total++
		if unicode.IsPrint(rune(c)) || c == '\n' || c == '\t' || c == '\r' {
			printable++
		}
	}
	if total == 0 || float64(printable)/float64(total) < 0.7 {
		return "", false, false
	}
	s := string(b)
	if utf8.RuneCountInString(s) > limit {
		return strings.TrimSpace(headRunes(s, limit)), true, true
	}
	return strings.TrimSpace(s), false, true
}

// headRunes returns the first n runes of s.
func headRunes(s string, n int) string {
	count := 0
	for i := range s {
		if count == n {
			return s[:i]
		}
		count++
	}
	return s
}
