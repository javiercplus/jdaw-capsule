package backend

import (
	"fmt"
	"strings"
	"sync"
	"time"
)

// LogBuffer stores timestamped log lines in a thread-safe ring buffer.
type LogBuffer struct {
	mu      sync.Mutex
	lines   []string
	maxSize int
	version uint64
}

func NewLogBuffer(maxLines int) *LogBuffer {
	if maxLines <= 0 {
		maxLines = 2000
	}
	return &LogBuffer{maxSize: maxLines}
}

func (l *LogBuffer) Logf(format string, args ...any) {
	msg := fmt.Sprintf(format, args...)
	ts := time.Now().Format("15:04:05")
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, line := range strings.Split(strings.TrimRight(msg, "\r\n"), "\n") {
		l.lines = append(l.lines, fmt.Sprintf("[%s] %s", ts, line))
	}
	if len(l.lines) > l.maxSize {
		l.lines = l.lines[len(l.lines)-l.maxSize:]
	}
	l.version++
}

func (l *LogBuffer) Snapshot() (string, uint64) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n"), l.version
}

func (l *LogBuffer) Version() uint64 {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.version
}

func (l *LogBuffer) Clear() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = nil
	l.version++
}
