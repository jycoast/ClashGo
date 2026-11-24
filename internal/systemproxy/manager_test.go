package systemproxy

import (
	"errors"
	"path/filepath"
	"reflect"
	"testing"
)

type memoryProxy struct {
	state proxyState
	fail  bool
}

func (m *memoryProxy) Read() (proxyState, error) {
	copy := proxyState{}
	for k, v := range m.state {
		copy[k] = v
	}
	return copy, nil
}

func (m *memoryProxy) Write(s proxyState) error {
	if m.fail {
		return errors.New("write failed")
	}
	for k, v := range s {
		m.state[k] = v
	}
	return nil
}

func proxyFixture(t *testing.T) (*Manager, *memoryProxy, proxyState) {
	t.Helper()
	before := proxyState{"ProxyEnable": {Exists: true, Number: 1}, "ProxyServer": {Exists: true, Text: "previous:8080"}, "ProxyOverride": {}, "AutoConfigURL": {Exists: true, Text: "https://example.com/pac"}}
	m := &memoryProxy{state: proxyState{}}
	_ = m.Write(before)
	return &Manager{filepath.Join(t.TempDir(), "backup.json"), m}, m, before
}

func TestProxyRestoreAcrossRestart(t *testing.T) {
	p, m, before := proxyFixture(t)
	if err := p.Enable("7890"); err != nil {
		t.Fatal(err)
	}
	if err := p.Enable("7890"); err == nil {
		t.Fatal("overwrote recovery journal")
	}
	restarted := Manager{p.path, m}
	if err := restarted.Restore(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.state, before) || p.Pending() {
		t.Fatal(m.state)
	}
	if err := p.Restore(); err != nil {
		t.Fatal(err)
	}
}

func TestProxyPreservesExternalChanges(t *testing.T) {
	p, m, _ := proxyFixture(t)
	if err := p.Enable("7890"); err != nil {
		t.Fatal(err)
	}
	m.state["ProxyServer"] = proxyValue{Exists: true, Text: "another-app:9999"}
	external, _ := m.Read()
	if err := p.Restore(); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(m.state, external) {
		t.Fatalf("overwrote external settings: %v", m.state)
	}
}

func TestProxyRestoreRetainsJournalOnFailure(t *testing.T) {
	p, m, _ := proxyFixture(t)
	if err := p.Enable("7890"); err != nil {
		t.Fatal(err)
	}
	m.fail = true
	if err := p.Restore(); err == nil || !p.Pending() {
		t.Fatal("lost recovery journal")
	}
	m.fail = false
	if err := p.Restore(); err != nil {
		t.Fatal(err)
	}
}
