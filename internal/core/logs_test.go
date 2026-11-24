package core

import (
	"strings"
	"testing"
)

func TestLogBufferBounded(t *testing.T) {
	var logs logBuffer
	for i := 0; i < 300; i++ {
		_, _ = logs.Write([]byte(strings.Repeat("x", 10000) + "\n"))
	}
	if len(logs.lines) != 200 || len(logs.text()) > 830000 {
		t.Fatal("unbounded log storage")
	}
}
