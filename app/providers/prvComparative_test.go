package providers

import (
	"reflect"
	"testing"
)

func TestExtractCriteriaKeepsEveryOption(t *testing.T) {
	q := JevQuestion{
		Type:     JevQAChoice,
		Criteria: map[string]string{},
	}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g"} {
		q.Criteria[name] = name
	}

	for _, limit := range []int{3, 4, 5} {
		batches := q.Extract("dest", limit)

		seen := map[string]int{}
		for _, batch := range batches {
			if len(batch.Criteria) > limit {
				t.Fatalf("limit %d: batch has %d criteria", limit, len(batch.Criteria))
			}
			if _, ok := batch.Criteria[AnchorKey]; !ok {
				t.Fatalf("limit %d: batch is missing the anchor", limit)
			}
			for name := range batch.Criteria {
				if name != AnchorKey {
					seen[name]++
				}
			}
		}

		for name := range q.Criteria {
			if seen[name] != 1 {
				t.Fatalf("limit %d: option %q appeared %d times, want 1", limit, name, seen[name])
			}
		}
	}
}

func TestExtractQuestionsKeepsEveryQuestion(t *testing.T) {
	r := JevRequest{Questions: map[string]JevQuestion{}}
	for _, name := range []string{"q1", "q2", "q3", "q4"} {
		r.Questions[name] = JevQuestion{Type: JevQAChoice}
	}

	for _, limit := range []int{1, 2, 3} {
		parts := r.Extract(limit)

		seen := map[string]int{}
		for _, part := range parts {
			if len(part.Questions) > limit {
				t.Fatalf("limit %d: part has %d questions", limit, len(part.Questions))
			}
			for name := range part.Questions {
				seen[name]++
			}
		}

		for name := range r.Questions {
			if seen[name] != 1 {
				t.Fatalf("limit %d: question %q appeared %d times, want 1", limit, name, seen[name])
			}
		}
	}
}

func TestAnchorScoresAreComparableAcrossBatches(t *testing.T) {
	// Batch A is much stronger than batch B, but the model is decisive in both.
	strong := JevAnswer{Probabilities: map[string]float64{"a": 0.5, "b": 0.3, AnchorKey: 0.2}}
	weak := JevAnswer{Probabilities: map[string]float64{"x": 0.5, "y": 0.3, AnchorKey: 0.2}}

	if got := anchorScores(strong)["a"]; got != 2.5 {
		t.Fatalf("strong a = %v, want 2.5", got)
	}
	if got := anchorScores(weak)["x"]; got != 2.5 {
		t.Fatalf("weak x = %v, want 2.5", got)
	}

	// A dead anchor must not produce +Inf.
	dead := JevAnswer{Probabilities: map[string]float64{"a": 1}}
	got := anchorScores(dead)["a"]
	if got != maxScore {
		t.Fatalf("dead anchor score = %v, want %v", got, maxScore)
	}
}

func TestKeepTopIsGlobalNotPerBatch(t *testing.T) {
	criteria := map[string]string{"a": "a", "b": "b", "c": "c", "d": "d"}
	scores := map[string]float64{"a": 10, "b": 9, "c": 1, "d": 0.5}

	got := keepTop(criteria, scores, 2)
	if !reflect.DeepEqual(got, map[string]string{"a": "a", "b": "b"}) {
		t.Fatalf("keepTop = %v, want a and b", got)
	}
}

func TestKeepCountAlwaysTerminates(t *testing.T) {
	for _, n := range []int{3, 5, 20, 100, 255} {
		for _, limit := range []int{3, 4, 20, 255} {
			keep := keepCount(n, limit)
			if keep >= n && n > 1 {
				t.Fatalf("n=%d limit=%d: keep=%d does not make progress", n, limit, keep)
			}
			if keep < 1 {
				t.Fatalf("n=%d limit=%d: keep=%d drops everything", n, limit, keep)
			}
		}
	}
}
