package desktop

import (
	"context"
	"testing"
	"time"

	"clashgo/internal/model"
	"github.com/egoist/mygo/ui"
)

type overrideBackend struct {
	Backend
	saved chan string
}

func (b *overrideBackend) SaveOverride(_ context.Context, text string) error {
	b.saved <- text
	return nil
}
func (b *overrideBackend) Poll(context.Context) (model.Snapshot, error) { return model.Snapshot{}, nil }

func TestSaveOverrideFromEditor(t *testing.T) {
	b := &overrideBackend{saved: make(chan string, 1)}
	updates := make(chan func(), 1)
	a := &app{backend: b, page: "配置", port: "7890", update: func(fn func()) { updates <- fn }}
	tt := ui.NewTester(a.view, 980, 1000)
	if err := tt.Click("规则覆写"); err != nil {
		t.Fatal(err)
	}
	text := "+rules:\n  - IP-CIDR,172.16.0.0/12,DIRECT"
	tt.Type(text)
	if a.override != text {
		t.Fatalf("editor = %q", a.override)
	}
	if err := tt.Click("保存并校验覆写"); err != nil {
		t.Fatal(err)
	}
	select {
	case saved := <-b.saved:
		if saved != text {
			t.Fatal(saved)
		}
	case <-time.After(time.Second):
		t.Fatal("save not dispatched")
	}
	select {
	case fn := <-updates:
		fn()
	case <-time.After(time.Second):
		t.Fatal("save result not dispatched")
	}
	for _, page := range []string{"日志", "配置"} {
		if err := tt.Click(page); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	if a.override != text || a.busy {
		t.Fatal("editor state lost")
	}
}
