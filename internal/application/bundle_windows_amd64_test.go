package application

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"testing"
	"time"

	"clashgo/internal/bundled"
	"clashgo/internal/core"
	"clashgo/internal/model"
)

func TestRealBundledCoreLifecycle(t *testing.T) {
	s, err := newTestService(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer s.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	source, err := filepath.Abs("../../examples/direct.yaml")
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	cfg := model.Settings{Source: source, Port: port}
	if err = s.ImportConfig(ctx, cfg); err != nil {
		t.Fatalf("import: %v\n%s", err, s.core.(*core.Engine).Logs())
	}
	if err = s.Start(ctx, cfg); err != nil {
		t.Fatalf("start: %v\n%s", err, s.core.(*core.Engine).Logs())
	}
	state, err := s.Poll(ctx)
	if err != nil {
		t.Fatalf("poll: %v\n%s", err, s.core.(*core.Engine).Logs())
	}
	if !state.Running || state.Version != bundled.Version || len(state.Groups) == 0 {
		t.Fatalf("unexpected state: %+v", state)
	}
	if err = s.SelectNode(ctx, "手动选择", "DIRECT"); err != nil {
		t.Fatal(err)
	}
	if err = s.SetMode(ctx, "direct"); err != nil {
		t.Fatal(err)
	}
	// Verify actual HTTP forwarding through the bundled mixed port, without
	// depending on an external subscription or changing the system proxy.
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("forwarded-through-mihomo")) }))
	defer origin.Close()
	proxyURL, _ := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", port))
	transport := &http.Transport{Proxy: http.ProxyURL(proxyURL)}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}
	response, err := client.Get(origin.URL)
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil || string(body) != "forwarded-through-mihomo" {
		t.Fatalf("proxy forwarding: %s %v", body, err)
	}
	if err = s.Stop(); err != nil {
		t.Fatal(err)
	}
	state, err = s.Poll(ctx)
	if err != nil || state.Running {
		t.Fatalf("not stopped: %+v %v", state, err)
	}
}
