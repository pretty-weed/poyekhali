package log

import (
	"fmt"
	"sync"
)

// LogCollector manages runtime logs in memory
type LogCollector struct {
	mu   sync.Mutex
	logs []string
}

// Log adds a raw message to the collection
func (lc *LogCollector) Log(format string, args ...interface{}) {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	msg := fmt.Sprintf(format, args...)
	lc.logs = append(lc.logs, msg)
}

// PrintAll outputs all collected logs to standard output
func (lc *LogCollector) Flush() {
	lc.mu.Lock()
	defer lc.mu.Unlock()
	for _, log := range lc.logs {
		fmt.Println(log)
	}
	lc.logs = lc.logs[:0]
}

var logger LogCollector

func init() {
	ls := make([]string, 0)
	logger = LogCollector{sync.Mutex{}, ls}
}

func Log(format string, args ...interface{}) {
	logger.Log(format, args...)
}

func Flush() {
	logger.Flush()
}
