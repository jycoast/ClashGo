package profile

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"

	"clashgo/internal/storage"
)

func TestRuntimeConfigPreservesAndOverrides(t *testing.T) {
	raw := []byte("mixed-port: 1234\nsecret: attacker\nexternal-controller: 0.0.0.0:9090\nexternal-controller-pipe: danger\nallow-lan: true\ntun:\n  enable: true\nlisteners:\n  - name: extra\ncustom-field:\n  future: supported\nproxies: []\nrules: [MATCH,DIRECT]\n")
	data, err := RuntimeConfig(raw, 7890, "127.0.0.1:4567", "private")
	if err != nil {
		t.Fatal(err)
	}
	var result map[string]any
	if err = yaml.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if result["mixed-port"] != 7890 || result["secret"] != "private" || result["external-controller"] != "127.0.0.1:4567" || result["allow-lan"] != false || result["external-controller-pipe"] != "" {
		t.Fatal(result)
	}
	if result["tun"].(map[string]any)["enable"] != false || result["listeners"] != nil {
		t.Fatal(result)
	}
	if result["custom-field"].(map[string]any)["future"] != "supported" {
		t.Fatal(result)
	}
	if !strings.Contains(string(raw), "secret: attacker") {
		t.Fatal("source mutated")
	}
}

func TestRejectInvalidConfigs(t *testing.T) {
	for _, raw := range []string{"", "<html>error</html>", "- node", "port: 1\nport: 2", "proxies: []\n---\nport: 2", "base: &x {secret: bad}\n<<: *x"} {
		if _, err := RuntimeConfig([]byte(raw), 7890, "local", "secret"); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}

func TestReadSource(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/ok":
			w.Write([]byte("proxies: []"))
		case "/large":
			w.Write([]byte(strings.Repeat("x", maxConfigSize+1)))
		default:
			w.WriteHeader(403)
		}
	}))
	defer server.Close()
	ctx := context.Background()
	if data, err := ReadSource(ctx, server.URL+"/ok"); err != nil || string(data) != "proxies: []" {
		t.Fatalf("%s %v", data, err)
	}
	for _, path := range []string{"/large", "/denied?token=private"} {
		if _, err := ReadSource(ctx, server.URL+path); err == nil || strings.Contains(err.Error(), "private") {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := storage.WriteFile(path, []byte("one")); err != nil {
		t.Fatal(err)
	}
	if err := storage.WriteFile(path, []byte("two")); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "two" {
		t.Fatalf("%s %v", data, err)
	}
}
