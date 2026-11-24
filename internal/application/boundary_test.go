package application

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"clashgo/internal/model"
)

// Embedding the ports keeps these tests focused: unexpected calls to another
// dependency method fail instead of silently succeeding.
type spyCore struct {
	Core
	running  bool
	snapshot model.Snapshot
	err      error
	events   *[]string
}

func (c *spyCore) Running() bool                                    { return c.running }
func (c *spyCore) Snapshot(context.Context) (model.Snapshot, error) { return c.snapshot, c.err }
func (c *spyCore) Stop() error                                      { *c.events = append(*c.events, "stop core"); return nil }

type spyProxy struct {
	Proxy
	pending bool
	err     error
	events  *[]string
}

func (p *spyProxy) Pending() bool  { return p.pending }
func (p *spyProxy) Restore() error { *p.events = append(*p.events, "restore proxy"); return p.err }
func (p *spyProxy) Enable(port string) error {
	*p.events = append(*p.events, "enable "+port)
	return nil
}
func (p *spyProxy) IsEnabled(string) (bool, error) { return true, nil }

func TestStopRestoresProxyBeforeStoppingCore(t *testing.T) {
	for _, fail := range []bool{false, true} {
		t.Run(map[bool]string{false: "success", true: "restore failure"}[fail], func(t *testing.T) {
			events := []string{}
			engine := &spyCore{events: &events}
			proxy := &spyProxy{events: &events}
			if fail {
				proxy.err = errors.New("cannot restore")
			}
			s, err := New(t.TempDir(), engine, proxy)
			if err != nil {
				t.Fatal(err)
			}
			err = s.Stop()
			want := []string{"restore proxy"}
			if !fail {
				want = append(want, "stop core")
			}
			if !reflect.DeepEqual(events, want) || !errors.Is(err, proxy.err) {
				t.Fatalf("events %v, error %v", events, err)
			}
		})
	}
}

func TestPollPreservesCoreErrorWhenProxyReadSucceeds(t *testing.T) {
	events := []string{}
	apiErr := errors.New("controller unavailable")
	engine := &spyCore{snapshot: model.Snapshot{Running: true}, err: apiErr}
	proxy := &spyProxy{pending: true, events: &events}
	s, err := New(t.TempDir(), engine, proxy)
	if err != nil {
		t.Fatal(err)
	}
	state, err := s.Poll(context.Background())
	if !errors.Is(err, apiErr) || !state.Proxy {
		t.Fatalf("state %+v, error %v", state, err)
	}
}

func TestSystemProxyRequiresRunningCore(t *testing.T) {
	events := []string{}
	engine := &spyCore{}
	proxy := &spyProxy{events: &events}
	s, err := New(t.TempDir(), engine, proxy)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.SetProxy(true); err == nil || len(events) != 0 {
		t.Fatalf("enabled without core: %v %v", events, err)
	}
	engine.running = true
	if err = s.SetProxy(true); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(events, []string{"enable 7890"}) {
		t.Fatal(events)
	}
}

func TestStartRefusesPendingRecovery(t *testing.T) {
	s, err := New(t.TempDir(), &spyCore{}, &spyProxy{pending: true})
	if err != nil {
		t.Fatal(err)
	}
	if err = s.Start(context.Background(), model.Settings{Port: 7890}); err == nil {
		t.Fatal("started with pending recovery")
	}
}
