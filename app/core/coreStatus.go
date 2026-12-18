package core

import (
	"clonopher/app/burrow"
	"clonopher/internal"
	"clonopher/internal/loggy"
	"fmt"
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

func (db *Payloads) Snapshot() []*Status {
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
