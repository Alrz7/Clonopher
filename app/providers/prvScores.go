package providers

import "sort"

// anchorKey is the option added to every batch. It is the same axis in every
// batch, which is what makes scores from different batches comparable.
const (
	// AnchorKey must not look like a folder name: a real option named "none"
	// would be overwritten by the anchor and silently vanish from the field.
	AnchorKey  = "__none__"
	AnchorInfo = "none of these fit"
	minAnchor  = 1e-3 // p/anchor explodes when one option dominates the batch
	maxScore   = 1e3  // ceiling so a dead anchor cannot outrank everything
)

// sortedKeys gives map iteration a stable order; batching must not change
// between two runs with identical input, or decisions stop being reproducible.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// anchorScores scores each option as p/anchor: "this option vs. nothing fits".
// Raw probabilities are within-batch relative and must never be compared
// across batches; dividing by the shared anchor is what makes that legal.
func anchorScores(a JevAnswer) map[string]float64 {
	den := a.Probabilities[AnchorKey]
	if den < minAnchor {
		den = minAnchor
	}
	out := make(map[string]float64, len(a.Probabilities))
	for name, p := range a.Probabilities {
		if name == AnchorKey {
			continue
		}
		out[name] = min(p/den, maxScore)
	}
	return out
}

// mergeScores keeps the best score seen for each option across batches.
func mergeScores(dst, src map[string]float64) {
	for name, s := range src {
		if s > dst[name] {
			dst[name] = s
		}
	}
}

// keepTop returns the keep highest-scoring criteria. It is a global cut, not a
// per-batch one: per-batch winners let a strong option die just because a
// stronger one shared its batch.
func keepTop(criteria map[string]string, scores map[string]float64, keep int) map[string]string {
	if keep >= len(criteria) {
		return criteria
	}
	names := make([]string, 0, len(criteria))
	for name := range criteria {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool {
		if scores[names[i]] != scores[names[j]] {
			return scores[names[i]] > scores[names[j]]
		}
		return names[i] < names[j] // deterministic tie-break
	})
	out := make(map[string]string, keep)
	for _, name := range names[:keep] {
		out[name] = criteria[name]
	}
	return out
}

// keepCount halves the field but never returns a size that stalls the loop:
// always below n (progress), and never below one batch (so the next round ends).
func keepCount(n, crtLimit int) int {
	keep := n / 2
	if keep < crtLimit-1 {
		keep = crtLimit - 1
	}
	if keep >= n {
		keep = n - 1
	}
	return keep
}
