package application

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gopkg.in/yaml.v3"

	"clashgo/internal/core"
	"clashgo/internal/model"
)

func TestMain(m *testing.M) {
	if os.Getenv("CLASHGO_TEST_CORE") == "1" {
		var path string
		validate := false
		for i, arg := range os.Args {
			if arg == "-t" {
				validate = true
			}
			if arg == "-f" && i+1 < len(os.Args) {
				path = os.Args[i+1]
			}
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			os.Exit(2)
		}
		var cfg map[string]any
		if yaml.Unmarshal(raw, &cfg) != nil || cfg["invalid"] == true {
			fmt.Println("invalid test config")
			os.Exit(3)
		}
		if validate {
			os.Exit(0)
		}
		listener, err := net.Listen("tcp", cfg["external-controller"].(string))
		if err != nil {
			os.Exit(4)
		}
		mode := "rule"
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Authorization") != "Bearer "+cfg["secret"].(string) {
				w.WriteHeader(401)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			switch r.URL.Path {
			case "/version":
				fmt.Fprint(w, `{"version":"test-core"}`)
			case "/proxies":
				fmt.Fprint(w, `{"proxies":{"select":{"type":"Selector","now":"DIRECT","all":["DIRECT"]}}}`)
			case "/configs":
				if r.Method == "PATCH" {
					var c map[string]string
					_ = json.NewDecoder(r.Body).Decode(&c)
					mode = c["mode"]
				}
				_ = json.NewEncoder(w).Encode(map[string]string{"mode": mode})
			case "/connections":
				fmt.Fprint(w, `{"connections":[]}`)
			case "/traffic":
				fmt.Fprint(w, `{"up":1024,"down":2048}`)
			default:
				w.WriteHeader(204)
			}
		})
		_ = http.Serve(listener, handler)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func TestServiceLifecycleAndFailedImport(t *testing.T) {
	t.Setenv("CLASHGO_TEST_CORE", "1")
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	s, err := newTestService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	source := filepath.Join(t.TempDir(), "source.yaml")
	original := []byte("mode: rule\nproxies: []\nrules:\n  - MATCH,DIRECT\n")
	if err = os.WriteFile(source, original, 0600); err != nil {
		t.Fatal(err)
	}
	portListener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := portListener.Addr().(*net.TCPAddr).Port
	_ = portListener.Close()
	cfg := model.Settings{Core: exe, Source: source, Port: port}
	if err = s.ImportConfig(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(source, []byte("invalid: true"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = s.ImportConfig(ctx, cfg); err == nil {
		t.Fatal("accepted invalid config")
	}
	kept, err := os.ReadFile(filepath.Join(s.dir, "profile.yaml"))
	if err != nil || string(kept) != string(original) {
		t.Fatalf("lost usable profile: %s %v", kept, err)
	}
	if err = s.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	state, err := s.Poll(ctx)
	if err != nil || !state.Running || state.Version != "test-core" || len(state.Groups) != 1 || state.Down != 2048 {
		t.Fatalf("%+v %v", state, err)
	}
	if err = s.SetMode(ctx, "direct"); err != nil {
		t.Fatal(err)
	}
	if err = s.ImportConfig(ctx, cfg); err == nil {
		t.Fatal("updated running profile")
	}
	if err = s.Stop(); err != nil {
		t.Fatal(err)
	}
	state, err = s.Poll(ctx)
	if err != nil || state.Running {
		t.Fatalf("core did not stop: %+v %v", state, err)
	}
	// A crashed core must not leave the system pointing at a dead proxy.
	driver := s.proxy.(*fakeProxy)
	if err = s.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err = s.SetProxy(true); err != nil {
		t.Fatal(err)
	}
	if err = s.core.Stop(); err != nil {
		t.Fatal(err)
	}
	state, err = s.Poll(ctx)
	if err != nil || state.Recovery || state.Running {
		t.Fatalf("%+v %v", state, err)
	}
	if driver.pending || driver.restores == 0 {
		t.Fatal("proxy not restored after core exit")
	}
}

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
