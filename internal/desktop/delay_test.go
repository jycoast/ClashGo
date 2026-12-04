package desktop

import (
	"context"
	"testing"
	"time"

	"clashgo/internal/model"
	"github.com/egoist/mygo/ui"
)

type delayBackend struct {
	Backend
	started chan struct{}
	release chan struct{}
}

func (b *delayBackend) TestGroup(ctx context.Context, group string, publish func(model.DelayResult)) error {
	b.started <- struct{}{}
	select {
	case <-b.release:
	case <-ctx.Done():
		return ctx.Err()
	}
	publish(model.DelayResult{Node: "Node A", Status: "success", Milliseconds: 123})
	return nil
}

func TestDelayButtonAndLateUpdates(t *testing.T) {
	b := &delayBackend{started: make(chan struct{}, 2), release: make(chan struct{})}
	updates := make(chan func(), 10)
	a := &app{backend: b, page: "代理", update: func(fn func()) { updates <- fn }, state: model.Snapshot{Running: true, Groups: []model.ProxyGroup{{Name: "Group A", All: []string{"Node A"}}}}}
	tt := ui.NewTester(a.view, 980, 720)
	if err := tt.Click("Group A测速"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-b.started:
	case <-time.After(time.Second):
		t.Fatal("test not started")
	}
	if !a.delayJobs["Group A"].running || *a.groupExpanded["Group A"] {
		t.Fatal("action changed expansion or did not start")
	}
	if err := tt.Click("Group A"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("Node A · 测速中") {
		t.Fatal(tt.Texts())
	}
	a.testGroup(a.state.Groups[0]) // Duplicate request is ignored.
	close(b.release)
	for i := 0; i < 2; i++ {
		select {
		case fn := <-updates:
			fn()
		case <-time.After(time.Second):
			t.Fatal("missing update")
		}
	}
	if a.delayJobs["Group A"].running || a.delayLabel("Group A", "Node A") != " · 123 ms" {
		t.Fatal("result not displayed")
	}
	tt.Frame()
	if !tt.HasText("Node A · 123 ms") {
		t.Fatal(tt.Texts())
	}
	// Queue results from a new run, then invalidate it before UI delivery.
	a.testGroup(a.state.Groups[0])
	select {
	case <-b.started:
	case <-time.After(time.Second):
		t.Fatal("retest not started")
	}
	var queued []func()
	for i := 0; i < 2; i++ {
		select {
		case fn := <-updates:
			queued = append(queued, fn)
		case <-time.After(time.Second):
			t.Fatal("missing retest update")
		}
	}
	a.cancelDelayTests()
	for _, fn := range queued {
		fn()
	}
	if len(a.delayJobs) != 0 {
		t.Fatal("late result restored canceled job")
	}
}
