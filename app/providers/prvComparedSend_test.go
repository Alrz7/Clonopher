package providers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
)

// topOption prefers "z" so the test can assert the global best option survives
// reduction even when it is alone in the last batch.
func topOption(criteria map[string]string) string {
	if _, ok := criteria["z"]; ok {
		return "z"
	}
	names := realNames(criteria)
	if len(names) == 0 {
		return AnchorKey
	}
	return names[0]
}

func realNames(criteria map[string]string) []string {
	names := make([]string, 0, len(criteria))
	for name := range criteria {
		if name != AnchorKey {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// probabilitiesFor gives the winner 0.7 and a fixed anchor 0.05, so the
// anchor-relative score of the winner is stable at 14 in every batch.
func probabilitiesFor(criteria map[string]string) map[string]float64 {
	winner := topOption(criteria)
	if winner == AnchorKey {
		return map[string]float64{AnchorKey: 1}
	}

	out := map[string]float64{AnchorKey: 0.05, winner: 0.7}

	var others []string
	for _, name := range realNames(criteria) {
		if name != winner {
			others = append(others, name)
		}
	}
	if len(others) > 0 {
		share := 0.25 / float64(len(others))
		for _, name := range others {
			out[name] = share
		}
	}
	return out
}

// fakeJev answers every question and enforces the criteria limit on the wire.
// Batch questions (keyed "title(n/total)") must always carry the anchor; the
// final question carries it only when the caller offered it.
func fakeJev(t *testing.T, maxCriteria int, calls *int) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*calls++

		var req JevRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Errorf("decode request: %v", err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		resp := JevResponse{Model: req.Model, Answers: map[string]JevAnswer{}}
		for name, q := range req.Questions {
			if len(q.Criteria) > maxCriteria {
				t.Errorf("question %q sent %d criteria, limit is %d", name, len(q.Criteria), maxCriteria)
			}
			if strings.Contains(name, "(") {
				if _, ok := q.Criteria[AnchorKey]; !ok {
					t.Errorf("batch %q is missing the anchor", name)
				}
			}
			resp.Answers[name] = JevAnswer{
				Type:          JevQAChoice,
				Choice:        topOption(q.Criteria),
				Probabilities: probabilitiesFor(q.Criteria),
			}
		}

		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			t.Errorf("encode response: %v", err)
		}
	}))
}

// The global best must never be eliminated by the partition. "z" sorts last, so
// a naive "first batch wins" reduction would lose it.
func TestComparedSendKeepsGlobalBest(t *testing.T) {
	criteria := map[string]string{}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "z"} {
		criteria[name] = name
	}

	calls := 0
	srv := fakeJev(t, 5, &calls)
	defer srv.Close()

	req := JevRequest{
		Provider: &Provider{
			Url:         srv.URL,
			Models:      []string{"test"},
			ActiveModel: "test",
			CrtLimit:    5,
			QaLimit:     10,
		},
		Model: "test",
		State: "a payload",
		Questions: map[string]JevQuestion{
			"Destination": {Type: JevQAChoice, Criteria: criteria},
		},
	}

	resp, err := req.ComparedSend(context.Background())
	if err != nil {
		t.Fatalf("ComparedSend: %v", err)
	}

	answer, ok := resp.Answers["Destination"]
	if !ok {
		t.Fatal("no answer for Destination")
	}
	if answer.Choice != "z" {
		t.Fatalf("final choice = %q, want z (the global best)", answer.Choice)
	}
	if calls > 12 {
		t.Fatalf("used %d requests, reduction is not terminating efficiently", calls)
	}
	t.Logf("reduced %d options to one answer in %d requests", len(criteria), calls)
}

// A caller that never offered an anchor must not get one injected into its
// final question after reduction.
func TestComparedSendDoesNotInjectAnchor(t *testing.T) {
	criteria := map[string]string{}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h", "i", "j", "k", "l", "z"} {
		criteria[name] = name
	}

	var last *JevRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req JevRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		last = &req

		resp := JevResponse{Model: req.Model, Answers: map[string]JevAnswer{}}
		for name, q := range req.Questions {
			resp.Answers[name] = JevAnswer{
				Type:          JevQAChoice,
				Choice:        topOption(q.Criteria),
				Probabilities: probabilitiesFor(q.Criteria),
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	req := JevRequest{
		Provider: &Provider{
			Url:         srv.URL,
			Models:      []string{"test"},
			ActiveModel: "test",
			CrtLimit:    5,
			QaLimit:     10,
		},
		Model: "test",
		State: "a payload",
		Questions: map[string]JevQuestion{
			"Destination": {Type: JevQAChoice, Criteria: criteria},
		},
	}

	if _, err := req.ComparedSend(context.Background()); err != nil {
		t.Fatalf("ComparedSend: %v", err)
	}
	if last == nil {
		t.Fatal("no request was sent")
	}
	q, ok := last.Questions["Destination"]
	if !ok {
		t.Fatalf("final request missing Destination; questions=%v", last.Questions)
	}
	if _, has := q.Criteria[AnchorKey]; has {
		t.Fatalf("final question got an anchor the caller never offered; criteria=%v", q.Criteria)
	}
}

// A field that already fits must go out untouched: one request, no reduction.
func TestComparedSendSmallFieldIsSingleRequest(t *testing.T) {
	calls := 0
	srv := fakeJev(t, 20, &calls)
	defer srv.Close()

	req := JevRequest{
		Provider: &Provider{
			Url:         srv.URL,
			Models:      []string{"test"},
			ActiveModel: "test",
			CrtLimit:    20,
			QaLimit:     10,
		},
		Model: "test",
		State: "a payload",
		Questions: map[string]JevQuestion{
			"Destination": {Type: JevQAChoice, Criteria: map[string]string{"a": "a", "b": "b", AnchorKey: AnchorInfo}},
		},
	}

	resp, err := req.ComparedSend(context.Background())
	if err != nil {
		t.Fatalf("ComparedSend: %v", err)
	}
	if _, ok := resp.Answers["Destination"]; !ok {
		t.Fatal("no answer for Destination")
	}
	if calls != 1 {
		t.Fatalf("used %d requests for a field that fits, want 1", calls)
	}
}

// A zero crt_limit must not slice by zero or send an oversized request.
func TestComparedSendDefaultsLimits(t *testing.T) {
	criteria := map[string]string{}
	for i := 0; i < 60; i++ {
		name := string(rune('a' + i%26))
		criteria[name+string(rune('a'+i/26))] = name
	}

	calls := 0
	srv := fakeJev(t, 20, &calls) // default crt_limit is 20
	defer srv.Close()

	req := JevRequest{
		Provider: &Provider{Url: srv.URL, Models: []string{"test"}, ActiveModel: "test"},
		Model:    "test",
		State:    "a payload",
		Questions: map[string]JevQuestion{
			"Destination": {Type: JevQAChoice, Criteria: criteria},
		},
	}

	if _, err := req.ComparedSend(context.Background()); err != nil {
		t.Fatalf("ComparedSend: %v", err)
	}
	if calls == 0 {
		t.Fatal("no requests were sent")
	}
}
