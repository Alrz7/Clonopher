package providers

import (
	"clonopher/internal/loggy"
	"context"
	"fmt"
	"maps"
)

// defaultLimit keeps a zero or absent config value from slicing by zero.
func defaultLimit(v, fallback int) int {
	if v <= 0 {
		return fallback
	}
	return v
}

// ComparedSend answers a request whose questions may carry more criteria than
// the provider accepts. Oversized questions are reduced in rounds by
// p/anchor scores; everything else is sent as-is. The caller owns the deadline
// on ctx.
func (r *JevRequest) ComparedSend(ctx context.Context) (*JevResponse, error) {
	if r.Provider == nil {
		return nil, loggy.New(loggy.ErrInvalidInput, loggy.Sayf("jev request has no provider"))
	}

	limit := defaultLimit(r.Provider.CrtLimit, 20)
	if limit < 3 {
		return nil, loggy.New(loggy.ErrInvalidInput,
			loggy.Sayf("crt_limit must be at least 3 (one option, plus the anchor), got %v", limit))
	}

	// Build a new map instead of draining and refilling the caller's, so a
	// failure midway leaves the original request intact.
	final := make(map[string]JevQuestion, len(r.Questions))
	for _, title := range sortedKeys(r.Questions) {
		q := r.Questions[title]
		if len(q.Criteria) >= limit {
			if err := q.Siev(ctx, *r, title, limit); err != nil {
				return nil, err
			}
		}
		final[title] = q
	}

	req := *r
	req.Questions = final
	resps, err := req.SafeSend(ctx)
	if err != nil {
		return nil, err
	}

	merged := JevResponse{Answers: make(map[string]JevAnswer)}
	for _, resp := range resps {
		if merged.Model == "" {
			merged.Model = resp.Model
		}
		merged.Usage.InputTokens += resp.Usage.InputTokens
		merged.Usage.OutputTokens += resp.Usage.OutputTokens
		maps.Copy(merged.Answers, resp.Answers)
	}
	if !merged.IsValid() {
		return nil, loggy.New(loggy.ErrExternalApi, loggy.Sayf("jev returned no answers"))
	}

	return &merged, nil
}

// Siev reduces q.Criteria to at most limit entries, half per round, using the
// best p/anchor score each option ever earned. The anchor is added last so the
// final answer can legally be "none of these fit".
func (q *JevQuestion) Siev(ctx context.Context, base JevRequest, title string, limit int) error {
	target := limit - 1 // one slot per batch is reserved for the anchor
	// Clone so the caller's criteria map is not mutated through aliasing.
	q.Criteria = maps.Clone(q.Criteria)
	if q.Criteria == nil {
		q.Criteria = map[string]string{}
	}

	_, offerAnchor := q.Criteria[AnchorKey]
	delete(q.Criteria, AnchorKey)

	for len(q.Criteria) > target {
		before := len(q.Criteria)

		req := base
		req.Questions = q.Extract(title, limit)

		responses, err := req.SafeSend(ctx)
		if err != nil {
			return err
		}

		scores := map[string]float64{}
		for _, resp := range responses {
			for _, answer := range resp.Answers {
				mergeScores(scores, anchorScores(answer))
			}
		}

		q.Criteria = keepTop(q.Criteria, scores, keepCount(before, limit))
		if len(q.Criteria) >= before {
			return loggy.New(loggy.ErrExternalApi,
				loggy.Sayf("could not reduce %v criteria for question [%v]", before, title))
		}
	}

	if offerAnchor {
		q.Criteria[AnchorKey] = AnchorInfo
	}
	return nil
}

// SafeSend splits the request across the provider's question limit and sends
// the pieces one at a time, so a large field never fans out into a burst of
// parallel calls. Results are merged by the caller.
func (r *JevRequest) SafeSend(ctx context.Context) ([]JevResponse, error) {
	limit := defaultLimit(r.Provider.QaLimit, 10)
	reqs := []JevRequest{*r}
	if len(r.Questions) > limit {
		reqs = r.Extract(limit)
	}

	resps := make([]JevResponse, 0, len(reqs))
	for _, req := range reqs {
		if err := ctx.Err(); err != nil {
			return resps, err
		}
		resp, err := req.Send(ctx)
		if err != nil {
			return resps, err
		}
		resps = append(resps, *resp)
	}
	return resps, nil
}

// Extract splits one question's criteria into batches of at most crtLimit
// options, each carrying the anchor. Batch keys are stable across runs because
// the criteria are walked in sorted order.
func (q JevQuestion) Extract(title string, crtLimit int) map[string]JevQuestion {
	if crtLimit < 3 {
		crtLimit = 3
	}
	perBatch := crtLimit - 1

	names := sortedKeys(q.Criteria)
	total := (len(names) + perBatch - 1) / perBatch
	out := make(map[string]JevQuestion, total)

	for start := 0; start < len(names); start += perBatch {
		end := min(start+perBatch, len(names))

		batch := JevQuestion{
			Type:         q.Type,
			Instructions: q.Instructions,
			Criteria:     make(map[string]string, end-start+1),
		}
		for _, name := range names[start:end] {
			batch.Criteria[name] = q.Criteria[name]
		}
		batch.Criteria[AnchorKey] = AnchorInfo

		out[fmt.Sprintf("%v(%v/%v)", title, len(out)+1, total)] = batch
	}
	return out
}

// Extract splits a request across QaLimit questions per request.
func (r *JevRequest) Extract(QaLimit int) []JevRequest {
	if QaLimit < 1 {
		QaLimit = 1
	}

	names := sortedKeys(r.Questions)
	out := make([]JevRequest, 0, (len(names)+QaLimit-1)/QaLimit)

	for start := 0; start < len(names); start += QaLimit {
		end := min(start+QaLimit, len(names))

		req := JevRequest{
			Provider:  r.Provider,
			Model:     r.Model,
			State:     r.State,
			Questions: make(map[string]JevQuestion, end-start),
		}
		for _, name := range names[start:end] {
			req.Questions[name] = r.Questions[name]
		}
		out = append(out, req)
	}
	return out
}
