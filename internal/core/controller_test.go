package core

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestControllerGroupsSelectionAndErrors(t *testing.T) {
	var selected string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer private" {
			t.Error("missing auth")
		}
		switch {
		case r.URL.Path == "/proxies":
			w.Write([]byte(`{"proxies":{"DIRECT":{"type":"Direct"},"Z":{"type":"Selector","all":["a","b"]},"A":{"type":"URLTest","all":["a"]}}}`))
		case r.Method == "PUT" && r.URL.Path == "/proxies/组 /?#":
			var body map[string]string
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			selected = body["name"]
			w.WriteHeader(204)
		default:
			w.WriteHeader(500)
		}
	}))
	defer server.Close()
	c := NewClient(strings.TrimPrefix(server.URL, "http://"), "private")
	ctx := context.Background()
	Groups, err := c.Groups(ctx)
	if err != nil || len(Groups) != 2 || Groups[0].Name != "A" {
		t.Fatalf("%v %v", Groups, err)
	}
	if err = c.SelectNode(ctx, "组 /?#", "node"); err != nil {
		t.Fatal(err)
	}
	if selected != "node" {
		t.Fatal(selected)
	}
	if err = c.Request(ctx, "GET", "/bad", nil, nil); err == nil {
		t.Fatal("accepted failed API")
	}
}
