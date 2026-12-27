package core

// import (
// 	"clonopher/app/burrow"
// 	"clonopher/app/providers"
// 	"encoding/json"
// 	"net/http"
// 	"net/http/httptest"
// 	"sync"
// 	"testing"
// )

// // fakeJevChoice answers every question with a fixed choice.
// func fakeJevChoice(t *testing.T, choice string) *httptest.Server {
// 	t.Helper()
// 	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		var req providers.JevRequest
// 		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {

// 			t.Errorf("decode request: %v", err)
// 			w.WriteHeader(http.StatusBadRequest)
// 			return
// 		}

// 		resp := providers.JevResponse{Model: req.Model, Answers: map[string]providers.JevAnswer{}}
// 		for name := range req.Questions {
// 			resp.Answers[name] = providers.JevAnswer{Type: providers.JevQAChoice, Choice: choice}
// 		}

// 		w.Header().Set("Content-Type", "application/json")
// 		if err := json.NewEncoder(w).Encode(resp); err != nil {
// 			t.Errorf("encode response: %v", err)
// 		}
// 	}))
// }

// // newTestPayload builds a payload with two child directories, without touching
// // the filesystem.
// func newTestPayload(t *testing.T, srvURL string) *Payload {
// 	t.Helper()

// 	dir := burrow.New("/tmp/testmove")
// 	dir.Children["Samsung"] = burrow.New("/tmp/testmove/Samsung")
// 	dir.Children["Golang"] = burrow.New("/tmp/testmove/Golang")

// 	p := &Payload{
// 		Dir:    dir,
// 		Info:   &ObjectInfo{Description: "a test payload"},
// 		Assets: nil,
// 		JevProvider: &providers.Provider{
// 			Url:         srvURL,
// 			Models:      []string{"test"},
// 			ActiveModel: "test",
// 			CrtLimit:    20,
// 			QaLimit:     10,
// 		},
// 		LlmProvider: &providers.Provider{},
// 		Status:      &Status{Mu: &sync.RWMutex{}, Id: "test-payload-" + t.Name(), Name: "test.txt"},
// 	}
// 	return p
// }
// // A valid child name must move the payload into that directory.
// func TestActMoveRunMovesToChosenChild(t *testing.T) {
// 	srv := fakeJevChoice(t, "Samsung")
// 	defer srv.Close()

// 	p := newTestPayload(t, srv.URL)
// 	a := ActMove{ActionBody: DefActMove, Instructions: "pick one"}

// 	reserve, err := a.Run(p)
// 	if err != nil {
// 		t.Fatalf("Run: %v", err)
// 	}
// 	if !reserve {
// 		t.Fatal("reserve = false, want true (DefActMove is Reserve: true)")
// 	}
// 	if p.Dir.Path != "/tmp/testmove/Samsung" {
// 		t.Fatalf("moved to %q, want /tmp/testmove/Samsung", p.Dir.Path)
// 	}
// }

// // A choice that is not a real child must not move the payload and must not
// // panic. Today it delegates to ActUncertain and returns without error.
// func TestActMoveRunRejectsUnknownChoice(t *testing.T) {
// 	srv := fakeJevChoice(t, "DoesNotExist")
// 	defer srv.Close()

// 	p := newTestPayload(t, srv.URL)
// 	before := p.Dir.Path
// 	a := ActMove{ActionBody: DefActMove, Instructions: "pick one"}

// 	reserve, err := a.Run(p)
// 	if err != nil {
// 		t.Fatalf("Run: %v", err)
// 	}
// 	if reserve {
// 		t.Fatal("reserve = true after an invalid destination")
// 	}
// 	if p.Dir.Path != before {
// 		t.Fatalf("directory changed to %q despite an invalid choice", p.Dir.Path)
// 	}
// }

// // The anchor must be a legal outcome: choosing it is the model saying "none of
// // these fit", and that must be treated exactly like an unknown child.
// func TestActMoveRunAnchorIsNotADirectory(t *testing.T) {
// 	srv := fakeJevChoice(t, providers.AnchorKey)
// 	defer srv.Close()

// 	p := newTestPayload(t, srv.URL)
// 	before := p.Dir.Path
// 	a := ActMove{ActionBody: DefActMove, Instructions: "pick one"}

// 	reserve, err := a.Run(p)
// 	if err != nil {
// 		t.Fatalf("Run: %v", err)
// 	}
// 	if reserve || p.Dir.Path != before {
// 		t.Fatalf("anchor choice moved the payload to %q (reserve=%v)", p.Dir.Path, reserve)
// 	}
// }

// // The criteria sent to Jev must carry the anchor, otherwise the model cannot
// // express "none of these fit".
// func TestActMoveCriteriaCarryAnchor(t *testing.T) {
// 	p := newTestPayload(t, "http://127.0.0.1:0")
// 	a := ActMove{ActionBody: DefActMove}

// 	criteria := a.GetCriteria(p)
// 	if _, ok := criteria[providers.AnchorKey]; !ok {
// 		t.Fatalf("criteria is missing the anchor %q; got %v", providers.AnchorKey, keysOf(criteria))
// 	}
// 	if _, ok := criteria["Samsung"]; !ok {
// 		t.Fatalf("criteria is missing a real child; got %v", keysOf(criteria))
// 	}
// }

// func keysOf(m map[string]string) []string {
// 	keys := make([]string, 0, len(m))
// 	for k := range m {
// 		keys = append(keys, k)
// 	}
// 	return keys
// }
