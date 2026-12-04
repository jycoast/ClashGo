package core

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"clashgo/internal/model"
)

func TestDelayAndStopCancellation(t *testing.T) {
	e := New(t.TempDir())
	defer e.Stop()
	if err := e.Start(context.Background(), model.Settings{Port: freePort(t)}, directConfig); err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/slow" {
			entered <- struct{}{}
			<-r.Context().Done()
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	if _, err := e.TestNode(context.Background(), "DIRECT", server.URL); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := e.TestNode(context.Background(), "DIRECT", server.URL+"/slow"); done <- err }()
	select {
	case <-entered:
	case <-time.After(3 * time.Second):
		t.Fatal("request did not start")
	}
	// Status reads must not wait for the slow network request.
	if _, err := e.Snapshot(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := e.Stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("stopped test succeeded")
		}
	case <-time.After(time.Second):
		t.Fatal("test did not cancel")
	}
	if _, err := e.TestNode(context.Background(), "DIRECT", server.URL); err == nil {
		t.Fatal("tested a stopped engine")
	}
}
