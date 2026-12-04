package desktop

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"clashgo/internal/model"
	"github.com/egoist/mygo/ui"
)

type proxySwitchBackend struct {
	Backend
	on    bool
	err   error
	calls chan bool
}

func (b *proxySwitchBackend) SetProxy(on bool) error {
	if b.err == nil {
		b.on = on
	}
	b.calls <- on
	return b.err
}
func (b *proxySwitchBackend) Poll(context.Context) (model.Snapshot, error) {
	return model.Snapshot{Running: true, Proxy: b.on}, nil
}

func TestSystemProxySwitch(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "failure"}[fail], func(t *testing.T) {
			b := &proxySwitchBackend{calls: make(chan bool, 2)}
			if fail {
				b.err = errors.New("proxy failed")
			}
			updates := make(chan func(), 2)
			a := &app{backend: b, state: model.Snapshot{Running: true}, update: func(fn func()) { updates <- fn }}
			tt := ui.NewTester(a.view, 980, 720)
			for _, want := range []bool{true, false} {
				if fail && !want {
					break
				}
				if err := tt.Click("系统代理"); err != nil {
					t.Fatal(err)
				}
				select {
				case got := <-b.calls:
					if got != want {
						t.Fatalf("SetProxy(%v), want %v", got, want)
					}
				case <-time.After(time.Second):
					t.Fatal("switch did not call backend")
				}
				select {
				case fn := <-updates:
					fn()
				case <-time.After(time.Second):
					t.Fatal("missing UI update")
				}
				tt.Frame()
				if a.busy || a.state.Proxy != (want && !fail) {
					t.Fatal("switch did not follow actual state")
				}
			}
			if fail && !strings.Contains(a.status, "proxy failed") {
				t.Fatal(a.status)
			}
		})
	}
}
