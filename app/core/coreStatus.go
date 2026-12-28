package core

import (
	"clonopher/app/burrow"
	"clonopher/internal"
	"clonopher/internal/loggy"
	"context"
	"fmt"
	"maps"
	"slices"
	"sort"
	"sync"
	"time"
)

type PayloadState string

const (
	PayloadStateQueued      PayloadState = "queued"
	PayloadStateExploring   PayloadState = "exploring"
	PayloadStateClassifying PayloadState = "classifying"
	PayloadStateGenerating  PayloadState = "generating"
	PayloadStateModifying   PayloadState = "modifying"
	PayloadStateWaiting     PayloadState = "waiting"
	PayloadStateRetrying    PayloadState = "retrying"
	PayloadStateInferring   PayloadState = "inferring"
	PayloadStateSubmiting   PayloadState = "submiting"
	PayloadStateCommiting   PayloadState = "commiting"

	PayloadStateSelectingClassifiers PayloadState = "selecting_classifiers"

	PayloadStateUncertain PayloadState = "uncertain"
	PayloadStateCompleted PayloadState = "completed"
	PayloadStateFailed    PayloadState = "failed"
	PayloadStateCancelled PayloadState = "cancelled"
)

type Log = loggy.PydLog
type Status struct {
	Mu         *sync.RWMutex         `json:"-"`
	Id         string                `json:"id"`
	Name       string                `json:"name"`
	Directory  *burrow.Directory     `json:"-"`
	Road       []*burrow.Directory   `json:"-"`
	State      PayloadState          `json:"state"`
	Iteration  int                   `json:"iteration"`
	LastAction internal.ActionType   `json:"lastAction"`
	Actions    []internal.ActionType `json:"actions"`
	Logs       []Log                 `json:"logs"`
	StartedAt  time.Time             `json:"startedAt"`
	UpdatedAt  time.Time             `json:"updatedAt"`

	//api-spec-paramters
	Path    string   `json:"path"`
	RoadStr []string `json:"road"`
}

func (p *Payload) ShiftDir(dir *burrow.Directory) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()

	pStat.Road = append(pStat.Road, p.Dir)
	pStat.Directory = dir
	pStat.UpdatedAt = time.Now()
}

func (p *Payload) ShiftAction(action internal.ActionType) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()

	pStat.Actions = append(pStat.Actions, action)
	pStat.LastAction = action
	pStat.UpdatedAt = time.Now()
}

func (p *Payload) SetState(state PayloadState) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()

	pStat.State = state
	pStat.UpdatedAt = time.Now()
}

func (p *Payload) AddIteration() {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()

	pStat.Iteration++
}

// -----‌< Log >------

func (p *Payload) ShiftNewError(content string) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()
	pStat.Logs = append(pStat.Logs, Log{Type: loggy.PdLError, Content: content, Timestamp: time.Now()})
}
func (p *Payload) ShiftNewErrorf(format string, params ...string) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()
	pStat.Logs = append(pStat.Logs, Log{Type: loggy.PdLError, Content: fmt.Sprintf(format, params), Timestamp: time.Now()})
}
func (p *Payload) ShiftError(err error) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()
	pStat.Logs = append(pStat.Logs, Log{Type: loggy.PdLError, Content: err.Error(), Timestamp: time.Now()})
}

func (p *Payload) ShiftNewInfo(content string) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()
	pStat.Logs = append(pStat.Logs, Log{Type: loggy.PdLInfo, Content: content, Timestamp: time.Now()})
}

func (p *Payload) ShiftNewInfof(format string, params ...string) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()
	pStat.Logs = append(pStat.Logs, Log{Type: loggy.PdLInfo, Content: fmt.Sprintf(format, params), Timestamp: time.Now()})
}

func (p *Payload) ShiftNewWarn(content string) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()
	pStat.Logs = append(pStat.Logs, Log{Type: loggy.PdLWarn, Content: content, Timestamp: time.Now()})
}
func (p *Payload) ShiftNewWarnf(format string, params ...string) {
	pStat := p.Status
	pStat.Mu.Lock()
	defer pStat.Mu.Unlock()
	pStat.Logs = append(pStat.Logs, Log{Type: loggy.PdLWarn, Content: fmt.Sprintf(format, params), Timestamp: time.Now()})
}

func (db *Payloads) ListStatus() []*Status {
	db.Mu.RLock()
	statuses := make([]*Status, 0, len(db.All))
	for _, payload := range db.All {
		payload.Status.Mu.RLock()
		statuses = append(statuses, payload.Status)
		payload.Status.Mu.RUnlock()

	}
	db.Mu.RUnlock()

	sort.Slice(statuses, func(i, j int) bool {
		return statuses[i].Id < statuses[j].Id
	})
	return statuses
}

type Snapshot map[string]Status

func (p *Payload) Snapshot() Status {
	p.Status.Mu.RLock()
	status := *p.Status
	p.Status.Mu.RUnlock()
	for _, st := range status.Road {
		status.RoadStr = append(status.RoadStr, st.Path)
	}
	status.Path = status.Directory.Path
	status.Directory = nil
	status.Road = nil
	return status
}

func (db *Payloads) Snapshot(filter ...FilterFunc) Snapshot {
	snapshot := Snapshot{}
	db.Mu.RLock()
	for id, payload := range db.All {
		payload.Status.Mu.RLock()
		status := *payload.Status
		payload.Status.Mu.RUnlock()

		if len(filter) != 0 && !status.PassFilters(filter...) {
			continue
		}

		for _, st := range status.Road {
			status.RoadStr = append(status.RoadStr, st.Path)
		}
		status.Path = status.Directory.Path
		status.Directory = nil
		status.Road = nil
		snapshot[id] = status
	}
	db.Mu.RUnlock()
	return snapshot
}

type Sort int

const (
	ASC  Sort = 0
	DESC Sort = 1
)

// List orders the snapshot by recency (ASC = oldest first, DESC = newest
// first) and truncates to limit; limit <= 0 returns everything.
func (s Snapshot) List(limit int, sort Sort) []Status {
	list := slices.Collect(maps.Values(s))
	slices.SortFunc(list, func(a, b Status) int {
		if sort == ASC {
			return a.UpdatedAt.Compare(b.UpdatedAt)
		}
		return b.UpdatedAt.Compare(a.UpdatedAt)
	})
	if limit > 0 && limit < len(list) {
		list = list[:limit]
	}
	return list
}

type FilterFunc func(s *Status) bool

func (s *Status) PassFilters(param ...FilterFunc) bool {
	for _, p := range param {
		if !p(s) {
			return false
		}
	}
	return true
}

// IsTerminal reports whether the state can no longer change: the payload
// finished, failed, or was cancelled.
func (s PayloadState) IsTerminal() bool {
	switch s {
	case PayloadStateCompleted, PayloadStateFailed, PayloadStateCancelled:
		return true
	}
	return false
}

// WaitTerminal blocks until every given payload reaches a terminal state,
// the timeout elapses, or ctx is cancelled. It returns a snapshot of just
// the waited ids and whether the wait ended before all of them were done.
func (db *Payloads) WaitTerminal(ctx context.Context, ids []string, timeout time.Duration) (Snapshot, bool, error) {
	db.Mu.RLock()
	for _, id := range ids {
		if _, ok := db.All[id]; !ok {
			db.Mu.RUnlock()
			return nil, false, loggy.Sayf("payload %v was not found", id)
		}
	}
	db.Mu.RUnlock()

	deadline := time.Now().Add(timeout)
	for {
		res := db.Snapshot()
		waited := Snapshot{}
		done := true
		for _, id := range ids {
			status, ok := res[id]
			if !ok {
				// gone from the db; nothing more to wait on
				continue
			}
			waited[id] = status
			if !status.State.IsTerminal() {
				done = false
			}
		}
		if done {
			return waited, false, nil
		}
		if time.Now().After(deadline) {
			return waited, true, nil
		}
		select {
		case <-ctx.Done():
			return waited, true, ctx.Err()
		case <-time.After(300 * time.Millisecond):
		}
	}
}
