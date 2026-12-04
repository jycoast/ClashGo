package application

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"sync"

	"clashgo/internal/model"
	"clashgo/internal/storage"
)

// Core is the application's port for a proxy engine, independent of MyGo.
type Core interface {
	Running() bool
	Validate(context.Context, []byte) error
	Start(context.Context, model.Settings, []byte) error
	Stop() error
	Snapshot(context.Context) (model.Snapshot, error)
	SelectNode(context.Context, string, string) error
	SetMode(context.Context, string) error
	CloseConnection(context.Context, string) error
	TestNode(context.Context, string, string) (uint16, error)
}

// Proxy controls the application's system-proxy ownership and recovery journal.
type Proxy interface {
	Pending() bool
	Enable(string) error
	Restore() error
	IsEnabled(string) (bool, error)
}

// Service serializes user commands, background reads and shutdown so the core
// and proxy cannot be changed by overlapping operations.
type Service struct {
	mu          sync.Mutex
	dir         string
	config      model.Settings
	core        Core
	proxy       Proxy
	testContext context.Context
	testCancel  context.CancelFunc
	testSlots   chan struct{}
}

func New(dir string, engine Core, proxy Proxy) (*Service, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	s := &Service{dir: dir, config: model.Settings{Port: 7890}, core: engine, proxy: proxy}
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err == nil {
		if err = json.Unmarshal(data, &s.config); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return s, nil
}

func (s *Service) save() error {
	return storage.WriteJSON(filepath.Join(s.dir, "settings.json"), s.config)
}

func (s *Service) Settings() model.Settings { s.mu.Lock(); defer s.mu.Unlock(); return s.config }

func (s *Service) RecoveryPending() bool { s.mu.Lock(); defer s.mu.Unlock(); return s.proxy.Pending() }
