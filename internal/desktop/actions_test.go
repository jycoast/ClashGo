package desktop

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"clashgo/internal/model"
)

type stubBackend struct {
	Backend
	started chan model.Settings
	err     error
}

func (b *stubBackend) Start(_ context.Context, cfg model.Settings) error {
	b.started <- cfg
	return b.err
}
func (b *stubBackend) Poll(context.Context) (model.Snapshot, error) {
	return model.Snapshot{Running: b.err == nil}, nil
}

func TestStartActionUsesBackendInterface(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "failure"}[fail], func(t *testing.T) {
			backend := &stubBackend{started: make(chan model.Settings, 1)}
			if fail {
				backend.err = errors.New("start failed")
			}
			updates := make(chan func(), 1)
			a := &app{backend: backend, port: "7890", source: "  https://example.com/profile  ", update: func(fn func()) { updates <- fn }}
			tt := ui.NewTester(a.view, 980, 720)
			if err := tt.Click("启动内核"); err != nil {
				t.Fatal(err)
			}
			select {
			case cfg := <-backend.started:
				if cfg.Source != "https://example.com/profile" || cfg.Port != 7890 {
					t.Fatal(cfg)
				}
			case <-time.After(3 * time.Second):
				t.Fatal("backend not called")
			}
			select {
			case update := <-updates:
				update()
			case <-time.After(3 * time.Second):
				t.Fatal("result not dispatched")
			}
			tt.Frame()
			if a.busy || a.state.Running == fail {
				t.Fatalf("busy %v, state %+v", a.busy, a.state)
			}
			if fail && !strings.Contains(a.status, "start failed") {
				t.Fatal(a.status)
			}
		})
	}
}

func TestInvalidPortDoesNotCallBackend(t *testing.T) {
	a := &app{port: "not a port"}
	a.Start()
	if a.busy || !strings.Contains(a.status, "端口") {
		t.Fatalf("busy %v, status %q", a.busy, a.status)
	}
}
