package loggy

import (
	"fmt"
	"sync"
	"time"
)

type PydLog struct {
	Content   string    `json:"content"`
	Type      PdType    `json:"type"`
	Timestamp time.Time `json:"timestamp"`
}

type PdType string

const (
	PdLError PdType = "error"
	PdLWarn  PdType = "warn"
	PdLInfo  PdType = "info"
)

var GLog = []PydLog{}
var Glmu = sync.RWMutex{}

func AddNew(Type PdType, content string) {
	Glmu.Lock()
	defer Glmu.Unlock()
	GLog = append(GLog, PydLog{Content: content, Type: Type, Timestamp: time.Now()})
}

func AddNewf(Type PdType, format string, params ...any) {
	AddNew(Type, fmt.Sprintf(format, params...))
}
func AddNewr(Type PdType, content string, err error) {
	AddNew(Type, fmt.Sprintf(content+": %v", err.Error()))
}

func GetAll() []PydLog {
	Glmu.RLock()
	defer Glmu.RUnlock()

	snapshot := make([]PydLog, len(GLog))
	copy(snapshot, GLog)
	return snapshot
}
