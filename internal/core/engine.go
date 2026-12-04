// Package core adapts the pinned Mihomo Go packages to the application's port.
// Mihomo uses process-wide state. Lifecycle access is serialized across engines;
// delay requests run concurrently and are canceled and joined before shutdown.
package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/metacubex/bbolt"
	"github.com/metacubex/mihomo/common/observable"
	"github.com/metacubex/mihomo/component/profile/cachefile"
	"github.com/metacubex/mihomo/config"
	C "github.com/metacubex/mihomo/constant"
	"github.com/metacubex/mihomo/hub/executor"
	mlog "github.com/metacubex/mihomo/log"
	"github.com/sirupsen/logrus"

	"clashgo/internal/notices"
)

const Version = "v1.19.34"

var runtimeState struct {
	sync.Mutex
	owner            *Engine
	cacheInitialized bool
	cacheOpen        bool
}

type Engine struct {
	dir         string
	logs        logBuffer
	sub         observable.Subscription[mlog.Event]
	logDone     chan struct{}
	active      *config.Config
	testContext context.Context
	testCancel  context.CancelFunc
	tests       sync.WaitGroup
}

func New(dir string) *Engine   { return &Engine{dir: dir} }
func (e *Engine) Logs() string { return e.logs.text() }
func (e *Engine) Running() bool {
	runtimeState.Lock()
	defer runtimeState.Unlock()
	return runtimeState.owner == e
}

func (e *Engine) prepare(ctx context.Context, raw []byte) (*config.Config, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if runtimeState.owner != nil {
		return nil, errors.New("Mihomo 内核已经运行，请先停止")
	}
	if err := os.MkdirAll(e.dir, 0700); err != nil {
		return nil, err
	}
	if err := notices.Write(e.dir); err != nil {
		return nil, err
	}
	C.SetHomeDir(e.dir)
	C.SetConfig(filepath.Join(e.dir, "runtime.yaml"))
	C.Version = Version
	logrus.SetOutput(io.Discard)
	if err := openCache(); err != nil {
		return nil, err
	}
	cfg, err := executor.ParseWithBytes(raw)
	if err != nil {
		_ = closeCache()
		return nil, fmt.Errorf("Mihomo 配置校验失败：%w", err)
	}
	// DNS resolution remains available internally; no extra DNS server is opened.
	cfg.DNS.Listen = ""
	if err = ctx.Err(); err != nil {
		closeProviders(cfg)
		_ = closeCache()
		return nil, err
	}
	return cfg, nil
}

func (e *Engine) Validate(ctx context.Context, raw []byte) error {
	runtimeState.Lock()
	defer runtimeState.Unlock()
	cfg, err := e.prepare(ctx, raw)
	if err != nil {
		return err
	}
	closeProviders(cfg)
	return closeCache()
}

// Mihomo's cache is initialized with sync.Once. Reopen its public database
// handle after Stop so a later Start can use the cache again.
func openCache() error {
	cache := cachefile.Cache()
	if !runtimeState.cacheInitialized {
		runtimeState.cacheInitialized = true
		runtimeState.cacheOpen = cache.DB != nil
	}
	if runtimeState.cacheOpen {
		return nil
	}
	db, err := bbolt.Open(C.Path.Cache(), 0600, &bbolt.Options{Timeout: time.Second, NoStatistics: true})
	if err != nil {
		return fmt.Errorf("打开 Mihomo 缓存失败：%w", err)
	}
	cache.DB = db
	runtimeState.cacheOpen = true
	return nil
}

func closeCache() error {
	if !runtimeState.cacheOpen {
		return nil
	}
	err := cachefile.Cache().Close()
	if err == nil {
		runtimeState.cacheOpen = false
	}
	return err
}

func (e *Engine) subscribeLogs() {
	e.sub = mlog.Subscribe()
	e.logDone = make(chan struct{})
	sub, done := e.sub, e.logDone
	go func() {
		defer close(done)
		for event := range sub {
			_, _ = e.logs.Write([]byte(event.Type() + ": " + event.Payload + "\n"))
		}
	}()
}
func (e *Engine) unsubscribeLogs() {
	if e.sub == nil {
		return
	}
	mlog.UnSubscribe(e.sub)
	<-e.logDone
	e.sub = nil
}

func closeProviders(cfg *config.Config) {
	for _, p := range cfg.Providers {
		if closer, ok := p.(io.Closer); ok {
			_ = closer.Close()
		}
		for _, proxy := range p.Proxies() {
			_ = proxy.Close()
		}
	}
	for _, p := range cfg.RuleProviders {
		if closer, ok := p.(io.Closer); ok {
			_ = closer.Close()
		}
	}
	for _, proxy := range cfg.Proxies {
		_ = proxy.Close()
	}
}
