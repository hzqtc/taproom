package loading

import (
	"fmt"
	"strings"
	"sync"
)

type LoadingProgress struct {
	mu            sync.RWMutex
	tasks         []any
	taskCompleted map[any]bool
	taskMsg       map[any]string
}

func NewLoadingProgress() *LoadingProgress {
	return &LoadingProgress{
		tasks:         []any{},
		taskCompleted: make(map[any]bool),
		taskMsg:       make(map[any]string),
	}
}

func (lp *LoadingProgress) Reset() {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	lp.tasks = lp.tasks[:0]
	for k := range lp.taskCompleted {
		delete(lp.taskCompleted, k)
	}
	for k := range lp.taskMsg {
		delete(lp.taskMsg, k)
	}
}

func (lp *LoadingProgress) AddTask(t any, msg string) {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	lp.tasks = append(lp.tasks, t)
	lp.taskMsg[t] = msg
}

func (lp *LoadingProgress) MarkCompleted(t any) {
	lp.mu.Lock()
	defer lp.mu.Unlock()
	lp.taskCompleted[t] = true
}

func (lp *LoadingProgress) String(completedTaskSuffix string) string {
	lp.mu.RLock()
	defer lp.mu.RUnlock()
	var b strings.Builder
	total := len(lp.tasks)
	for i, c := range lp.tasks {
		fmt.Fprintf(&b, "[%d/%d] %s...", i+1, total, lp.taskMsg[c])
		if lp.taskCompleted[c] {
			fmt.Fprintf(&b, "%s", completedTaskSuffix)
		}
		fmt.Fprintf(&b, "\n")
	}
	return b.String()
}
