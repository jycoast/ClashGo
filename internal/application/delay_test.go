package application

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"clashgo/internal/model"
)

type delayCore struct {
	Core
	nodes   []string
	started chan string
	release chan struct{}
	active  atomic.Int32
	maximum atomic.Int32
}

func (c *delayCore) Running() bool { return true }
func (c *delayCore) Snapshot(context.Context) (model.Snapshot, error) {
	return model.Snapshot{Running: true, Groups: []model.ProxyGroup{{Name: "test", All: c.nodes}}}, nil
}
func (c *delayCore) TestNode(ctx context.Context, name, url string) (uint16, error) {
	n := c.active.Add(1)
	defer c.active.Add(-1)
	for {
		old := c.maximum.Load()
		if old >= n || c.maximum.CompareAndSwap(old, n) {
			break
		}
	}
	c.started <- name
	select {
	case <-c.release:
	case <-ctx.Done():
		return 0, ctx.Err()
	}
	if name == "timeout" {
		return 0, context.DeadlineExceeded
	}
	return 123, nil
}

func TestGroupLimitsConcurrencyAndDeduplicates(t *testing.T) {
	c := &delayCore{started: make(chan string, 20), release: make(chan struct{})}
	for i := 0; i < 8; i++ {
		c.nodes = append(c.nodes, fmt.Sprint(i))
	}
	c.nodes = append(c.nodes, "0", "REJECT", "timeout")
	s := &Service{core: c}
	results := make(map[string]model.DelayResult)
	done := make(chan error, 1)
	go func() {
		done <- s.TestGroup(context.Background(), "test", func(r model.DelayResult) { results[r.Node] = r })
	}()
	for i := 0; i < 4; i++ {
		select {
		case <-c.started:
		case <-time.After(time.Second):
			t.Fatal("workers not started")
		}
	}
	if c.maximum.Load() != 4 {
		t.Fatal("concurrency limit not reached")
	}
	read := make(chan struct{})
	go func() { s.Settings(); close(read) }()
	select {
	case <-read:
	case <-time.After(time.Second):
		t.Fatal("network requests hold service lock")
	}
	close(c.release)
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("tests did not finish")
	}
	if c.maximum.Load() > 4 || len(results) != 10 {
		t.Fatalf("max=%d results=%d", c.maximum.Load(), len(results))
	}
	if results["REJECT"].Status != "skipped" || results["timeout"].Status != "timeout" || results["0"].Milliseconds != 123 {
		t.Fatal(results)
	}
}

func TestCancelGroupDoesNotPublishLateResults(t *testing.T) {
	c := &delayCore{nodes: []string{"a", "b", "c", "d", "e"}, started: make(chan string, 10), release: make(chan struct{})}
	s := &Service{core: c}
	done := make(chan error, 1)
	var count atomic.Int32
	go func() { done <- s.TestGroup(context.Background(), "test", func(model.DelayResult) { count.Add(1) }) }()
	select {
	case <-c.started:
	case <-time.After(time.Second):
		t.Fatal("not started")
	}
	s.mu.Lock()
	s.cancelTests()
	s.mu.Unlock()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("expected cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("cancellation blocked")
	}
	if count.Load() != 0 {
		t.Fatal("published canceled results")
	}
}
