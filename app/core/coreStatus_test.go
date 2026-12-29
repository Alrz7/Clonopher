package core

import (
	"clonopher/app/burrow"
	"clonopher/internal"
	"context"
	"sync"
	"testing"
	"time"
)

func TestSnapshotList(t *testing.T) {
	base := time.Now()
	s := Snapshot{
		"a": Status{Id: "a", Name: "a.txt", UpdatedAt: base.Add(time.Hour)},
		"b": Status{Id: "b", Name: "b.txt", UpdatedAt: base},
		"c": Status{Id: "c", Name: "c.txt", UpdatedAt: base.Add(2 * time.Hour)},
	}

	// limit truncates to the newest, not to key order
	got := s.List(2, DESC)
	if len(got) != 2 {
		t.Fatalf("List(2) returned %d statuses, want 2", len(got))
	}
	if got[0].Id != "c" || got[1].Id != "a" {
		t.Fatalf("List(2) order = [%v %v], want [c a]", got[0].Id, got[1].Id)
	}

	// no limit: everything, oldest first
	got = s.List(0, ASC)
	if len(got) != 3 || got[0].Id != "b" || got[2].Id != "c" {
		t.Fatalf("List(0, ASC) wrong: %v", got)
	}

	// a limit bigger than the snapshot must not panic
	if got := s.List(10, DESC); len(got) != 3 {
		t.Fatalf("List(10) returned %d, want 3", len(got))
	}
}

func TestApplyDefaultPolicy(t *testing.T) {
	assets := burrow.Assets{}

	tests := []struct {
		policy     string
		wantSubmit bool
		wantCommit bool
		wantErr    bool
	}{
		{internal.PlcNone, false, false, false},
		{internal.PlcNotify, false, false, false},
		{internal.PlcCopy, true, true, false},
		{internal.PlcMove, true, true, false},
		{"bogus", false, false, true},
	}

	for _, tc := range tests {
		submit, commit, err := ApplyDefaultPolicy(assets, tc.policy)

		if (err != nil) != tc.wantErr {
			t.Errorf("ApplyDefaultPolicy(%v) err = %v, wantErr %v", tc.policy, err, tc.wantErr)
			continue
		}
		if submit != tc.wantSubmit {
			t.Errorf("ApplyDefaultPolicy(%v) submit = %v, want %v", tc.policy, submit, tc.wantSubmit)
		}
		if (commit != nil) != tc.wantCommit {
			t.Errorf("ApplyDefaultPolicy(%v) commit set = %v, want %v", tc.policy, commit != nil, tc.wantCommit)
		}
	}
}

func TestPayloadStateIsTerminal(t *testing.T) {
	for _, s := range []PayloadState{PayloadStateCompleted, PayloadStateFailed, PayloadStateCancelled} {
		if !s.IsTerminal() {
			t.Errorf("%v should be terminal", s)
		}
	}
	if PayloadStateQueued.IsTerminal() {
		t.Error("queued should not be terminal")
	}
}

func TestWaitTerminal(t *testing.T) {
	dir := burrow.New("/tmp/waitterminal")
	db := &Payloads{
		Mu:  &sync.RWMutex{},
		All: map[string]*Payload{},
	}

	mk := func(id, name string, state PayloadState) *Payload {
		p := &Payload{Status: &Status{
			Mu:        &sync.RWMutex{},
			Id:        id,
			Name:      name,
			State:     state,
			Directory: dir,
			StartedAt: time.Now(),
			UpdatedAt: time.Now(),
		}}
		db.All[id] = p
		return p
	}

	mk("done", "done.txt", PayloadStateCompleted)
	running := mk("running", "running.txt", PayloadStateExploring)

	// one payload is still running: the wait times out but returns both
	snapshot, timedOut, err := db.WaitTerminal(context.Background(), []string{"done", "running"}, 20*time.Millisecond)
	if err != nil {
		t.Fatalf("WaitTerminal: %v", err)
	}
	if !timedOut {
		t.Fatal("timedOut = false, want true while a payload is still running")
	}
	if len(snapshot) != 2 {
		t.Fatalf("snapshot has %d payloads, want 2", len(snapshot))
	}

	// once it finishes, the wait returns immediately and is not timed out
	running.SetState(PayloadStateCompleted)
	snapshot, timedOut, err = db.WaitTerminal(context.Background(), []string{"done", "running"}, time.Second)
	if err != nil {
		t.Fatalf("WaitTerminal: %v", err)
	}
	if timedOut {
		t.Fatal("timedOut = true, want false when all payloads are terminal")
	}
	if len(snapshot) != 2 {
		t.Fatalf("snapshot has %d payloads, want 2", len(snapshot))
	}

	// an unknown id is an error, not a hang
	if _, _, err := db.WaitTerminal(context.Background(), []string{"missing"}, time.Second); err == nil {
		t.Fatal("unknown id should return an error")
	}
}
