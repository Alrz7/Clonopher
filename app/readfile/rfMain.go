package readfile

import (
	"clonopher/app/burrow"
	"clonopher/app/providers"
	"clonopher/internal/helpers"
	"clonopher/internal/loggy"
	"context"
	"encoding/json"
	"strings"
	"time"
)

// GetInfo infers a payload description from the assets' content.
//
// It is called by core.Generate only when no description was provided:
// each asset is extracted (tabula for documents, raw read for text), the
// results are packed into a structured analyzeInput under the system
// prompt, and the LLM's plain-text answer becomes the new Info.
// Extraction failures downgrade a single file to "unavailable" instead of
// failing the whole payload.
func GetInfo(ctx context.Context, provider *providers.Provider, model string, assets burrow.Assets) (string, error) {
	limit := provider.InputLimit
	switch {
	case limit == 0:
		limit = providers.DefaultInputLimit
	case limit < providers.MinInputLimit:
		return "", loggy.Sayf("input_limit %d is below the minimum %d characters: provide the payload description yourself or raise input_limit", limit, providers.MinInputLimit)
	}

	if len(assets) == 0 {
		// Nothing to analyze; the payload keeps an empty description.
		return "", nil
	}

	input := analyzeInput{}
	for _, as := range assets {
		input.Files = append(input.Files, extractFile(as.Src, limit))
	}

	feed, err := json.Marshal(input)
	if err != nil {
		return "", err
	}

	loggy.AddNewf(loggy.PdLInfo, "inferring Info from %d asset(s)...", len(assets))
	req := providers.LlmRequest{
		Provider: provider,
		Model:    model,
		Stream:   false,
		Messages: []providers.LlmMessage{
			{Role: "system", Content: defaultAnalyzePrompt},
			{Role: "user", Content: string(feed)},
		},
	}
	sctx, cancel := context.WithTimeout(ctx, 6*time.Minute)
	defer cancel()
	resp, err := req.SendTo(sctx, model)
	if err != nil {
		return "", err
	}
	info, err := helpers.ExtractContent(*resp)
	if err != nil {
		return "", err
	}
	info = strings.TrimSpace(info)
	loggy.AddNewf(loggy.PdLInfo, "Info inferred from content! <%v...>", clip(info, 80))
	return info, nil
}

func clip(s string, n int) string {
	if len(s) > n {
		return s[:n] + "..."
	}
	return s
}
