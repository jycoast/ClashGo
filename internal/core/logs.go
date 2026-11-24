package core

import (
	"strings"
	"sync"
)

type logBuffer struct {
	mu    sync.Mutex
	lines []string
}

func (l *logBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, line := range strings.Split(strings.TrimSpace(string(p)), "\n") {
		if line != "" {
			if len(line) > 4096 {
				line = line[:4096] + "…"
			}
			l.lines = append(l.lines, line)
		}
	}
	if len(l.lines) > 200 {
		l.lines = append([]string(nil), l.lines[len(l.lines)-200:]...)
	}
	return len(p), nil
}

func (l *logBuffer) text() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}
