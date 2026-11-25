package application

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"clashgo/internal/core"
	"clashgo/internal/model"
)

type fakeProxy struct {
	pending  bool
	restores int
}

func (p *fakeProxy) Pending() bool       { return p.pending }
func (p *fakeProxy) Enable(string) error { p.pending = true; return nil }
func (p *fakeProxy) Restore() error {
	if p.pending {
		p.restores++
	}
	p.pending = false
	return nil
}
func (p *fakeProxy) IsEnabled(string) (bool, error) { return p.pending, nil }
func newTestService(dir string) (*Service, error)   { return New(dir, core.New(dir), &fakeProxy{}) }

func TestFailedImportKeepsUsableProfile(t *testing.T) {
	s, err := newTestService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	source := filepath.Join(t.TempDir(), "source.yaml")
	valid := []byte("mode: rule\nproxies: []\nrules:\n  - MATCH,DIRECT\n")
	if err = os.WriteFile(source, valid, 0600); err != nil {
		t.Fatal(err)
	}
	cfg := model.Settings{Source: source, Port: 7890}
	if err = s.ImportConfig(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	invalid := []byte("proxies:\n  - name: bad\n    type: unsupported\n")
	if err = os.WriteFile(source, invalid, 0600); err != nil {
		t.Fatal(err)
	}
	if err = s.ImportConfig(ctx, cfg); err == nil {
		t.Fatal("accepted unsupported proxy")
	}
	kept, err := os.ReadFile(filepath.Join(s.dir, "profile.yaml"))
	if err != nil || string(kept) != string(valid) {
		t.Fatalf("lost usable profile: %s %v", kept, err)
	}
}

func TestStoppedEngineRestoresSystemProxy(t *testing.T) {
	s, err := newTestService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	source, err := filepath.Abs("../../examples/direct.yaml")
	if err != nil {
		t.Fatal(err)
	}
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()
	cfg := model.Settings{Source: source, Port: port}
	ctx := context.Background()
	if err = s.ImportConfig(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err = s.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err = s.SetProxy(true); err != nil {
		t.Fatal(err)
	}
	// Simulate an engine becoming unavailable outside the service's Stop flow.
	if err = s.core.Stop(); err != nil {
		t.Fatal(err)
	}
	state, err := s.Poll(ctx)
	if err != nil || state.Recovery || state.Running {
		t.Fatalf("%+v %v", state, err)
	}
	p := s.proxy.(*fakeProxy)
	if p.pending || p.restores != 1 {
		t.Fatal("system proxy not restored")
	}
}
