package core

import (
	"context"
	"net"
	"strconv"
	"testing"

	"clashgo/internal/model"
)

var directConfig = []byte("mode: rule\nproxies: []\nproxy-groups:\n  - name: select\n    type: select\n    proxies: [DIRECT, REJECT]\nrules:\n  - MATCH,DIRECT\n")

func freePort(t *testing.T) int {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	_ = listener.Close()
	return port
}

func TestSingleRuntimeStopAndRestart(t *testing.T) {
	e := New(t.TempDir())
	defer e.Stop()
	ctx := context.Background()
	cfg := model.Settings{Port: freePort(t)}
	for round := 0; round < 2; round++ {
		if err := e.Start(ctx, cfg, directConfig); err != nil {
			t.Fatal(err)
		}
		if round == 1 {
			state, err := e.Snapshot(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, group := range state.Groups {
				if group.Name == "select" && group.Now != "REJECT" {
					t.Fatalf("selection not restored after cache reopen: %+v", group)
				}
			}
		}
		other := New(t.TempDir())
		if err := other.Start(ctx, model.Settings{Port: freePort(t)}, directConfig); err == nil {
			t.Fatal("allowed two global runtimes")
		}
		if err := other.Stop(); err != nil {
			t.Fatal(err)
		}
		if !e.Running() {
			t.Fatal("another instance stopped the owner")
		}
		if err := e.SetMode(ctx, "direct"); err != nil {
			t.Fatal(err)
		}
		if err := e.SelectNode(ctx, "select", "DIRECT"); err != nil {
			t.Fatal(err)
		}
		if err := e.SelectNode(ctx, "select", "missing"); err == nil {
			t.Fatal("selected nonexistent node")
		}
		if err := e.SetMode(ctx, "invalid"); err == nil {
			t.Fatal("accepted invalid mode")
		}
		if err := e.SelectNode(ctx, "select", "REJECT"); err != nil {
			t.Fatal(err)
		}
		if err := e.Stop(); err != nil {
			t.Fatal(err)
		}
		address := "127.0.0.1:" + strconv.Itoa(cfg.Port)
		listener, err := net.Listen("tcp", address)
		if err != nil {
			t.Fatalf("TCP listener leaked: %v", err)
		}
		_ = listener.Close()
		udp, err := net.ListenPacket("udp", address)
		if err != nil {
			t.Fatalf("UDP listener leaked: %v", err)
		}
		_ = udp.Close()
		if e.Running() {
			t.Fatal("engine still running")
		}
	}
}

func TestStartRejectsOccupiedUDPPort(t *testing.T) {
	udp, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer udp.Close()
	e := New(t.TempDir())
	defer e.Stop()
	if err = e.Start(context.Background(), model.Settings{Port: udp.LocalAddr().(*net.UDPAddr).Port}, directConfig); err == nil {
		t.Fatal("started with occupied UDP port")
	}
	if e.Running() {
		t.Fatal("failed start retained runtime ownership")
	}
}

func TestCanceledStartDoesNotRun(t *testing.T) {
	e := New(t.TempDir())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := e.Start(ctx, model.Settings{Port: freePort(t)}, directConfig); err == nil {
		t.Fatal("ignored canceled context")
	}
	if e.Running() {
		t.Fatal("canceled start retained runtime")
	}
}
