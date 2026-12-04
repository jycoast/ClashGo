package desktop

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"clashgo/internal/model"
)

type startupBackend struct {
	Backend
	events            []string
	recovery, running bool
	restoreErr        error
}

func (b *startupBackend) SetProxy(on bool) error {
	if on {
		return errors.New("unexpected enable")
	}
	b.events = append(b.events, "restore")
	if b.restoreErr != nil {
		return b.restoreErr
	}
	b.recovery = false
	return nil
}
func (b *startupBackend) Start(context.Context, model.Settings) error {
	b.events = append(b.events, "start")
	if b.recovery {
		return errors.New("pending recovery")
	}
	b.running = true
	return nil
}
func (b *startupBackend) Poll(context.Context) (model.Snapshot, error) {
	return model.Snapshot{Running: b.running, Recovery: b.recovery}, nil
}

func TestLaunchRestoresProxyBeforeStartingCore(t *testing.T) {
	for _, scenario := range []string{"normal", "rebuild", "restore failure"} {
		t.Run(scenario, func(t *testing.T) {
			b := &startupBackend{recovery: scenario != "normal"}
			if scenario == "restore failure" {
				b.restoreErr = errors.New("restore denied")
			}
			updates := make(chan func(), 1)
			a := &app{backend: b, port: "7890", state: model.Snapshot{Recovery: b.recovery}, update: func(fn func()) { updates <- fn }}
			a.startCore(b.recovery)
			if !a.busy {
				t.Fatal("launch was not dispatched asynchronously")
			}
			select {
			case update := <-updates:
				update()
			case <-time.After(time.Second):
				t.Fatal("launch did not finish")
			}
			want := []string{"restore", "start"}
			if scenario == "normal" {
				want = []string{"start"}
			}
			if scenario == "restore failure" {
				want = []string{"restore"}
			}
			if !reflect.DeepEqual(b.events, want) {
				t.Fatalf("events=%v, want %v", b.events, want)
			}
			if a.busy || a.state.Running != (scenario != "restore failure") {
				t.Fatal(a.state)
			}
			if scenario == "restore failure" && (!a.state.Recovery || !strings.Contains(a.status, "restore denied")) {
				t.Fatal(a.status)
			}
		})
	}
}
