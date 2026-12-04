package application

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"clashgo/internal/model"
	"gopkg.in/yaml.v3"
)

func TestOverridePersistenceValidationAndRuntime(t *testing.T) {
	dir := t.TempDir()
	s, err := newTestService(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	ctx := context.Background()
	override := "+rules:\n  - IP-CIDR,172.16.0.0/12,DIRECT\n  - IP-CIDR,127.0.0.0/8,DIRECT"
	if err := s.SaveOverride(ctx, override); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveOverride(ctx, "+rules:\n  - IP-CIDR,invalid,DIRECT"); err == nil {
		t.Fatal("invalid rule accepted")
	}
	if s.Settings().Override != override {
		t.Fatal("invalid save replaced valid override")
	}
	s, err = newTestService(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	if s.Settings().Override != override {
		t.Fatal("override not persisted")
	}
	path := filepath.Join(t.TempDir(), "source.yaml")
	raw := "mode: rule\nrules:\n  - MATCH,REJECT\n"
	if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := probe.Addr().(*net.TCPAddr).Port
	_ = probe.Close()
	cfg := model.Settings{Source: path, Port: port}
	for i := 0; i < 2; i++ {
		if err := s.ImportConfig(ctx, cfg); err != nil {
			t.Fatal(err)
		}
		if s.Settings().Override != override {
			t.Fatal("subscription update discarded override")
		}
	}
	if err := s.Start(ctx, cfg); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveOverride(ctx, ""); err == nil {
		t.Fatal("changed override while running")
	}
	data, err := os.ReadFile(filepath.Join(dir, "runtime.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		Rules []string `yaml:"rules"`
	}
	if err := yaml.Unmarshal(data, &parsed); err != nil {
		t.Fatal(err)
	}
	if len(parsed.Rules) != 3 || !strings.Contains(parsed.Rules[0], "172.16.0.0/12") || parsed.Rules[2] != "MATCH,REJECT" {
		t.Fatal(parsed.Rules)
	}
	// The original MATCH rejects everything. A request through the mixed proxy
	// must reach this local server because the prepended whitelist wins.
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer server.Close()
	proxyURL, _ := url.Parse("http://127.0.0.1:" + strconv.Itoa(port))
	transport := &http.Transport{Proxy: http.ProxyURL(proxyURL), DisableKeepAlives: true}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 3 * time.Second}
	response, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	_ = response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("whitelist did not bypass reject: %d", response.StatusCode)
	}
	stored, _ := os.ReadFile(filepath.Join(dir, "profile.yaml"))
	if string(stored) != raw {
		t.Fatal("subscription source mutated")
	}
	if err := s.Stop(); err != nil {
		t.Fatal(err)
	}
	if err := s.SaveOverride(ctx, ""); err != nil {
		t.Fatal(err)
	}
	if s.Settings().Override != "" {
		t.Fatal("override not cleared")
	}
}
