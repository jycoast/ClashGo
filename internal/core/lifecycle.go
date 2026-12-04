package core

import (
	"context"
	"errors"
	"fmt"
	"net"
	"path/filepath"
	"strconv"
	"time"

	"github.com/metacubex/mihomo/dns"
	"github.com/metacubex/mihomo/hub/executor"
	"github.com/metacubex/mihomo/listener"
	"github.com/metacubex/mihomo/tunnel"
	"github.com/metacubex/mihomo/tunnel/statistic"

	"clashgo/internal/model"
	"clashgo/internal/profile"
	"clashgo/internal/storage"
)

func (e *Engine) Start(ctx context.Context, settings model.Settings, raw []byte) error {
	runtimeState.Lock()
	defer runtimeState.Unlock()
	data, err := profile.RuntimeConfigWithOverride(raw, settings.Port, settings.Override)
	if err != nil {
		return err
	}
	cfg, err := e.prepare(ctx, data)
	if err != nil {
		return err
	}
	transferred := false
	defer func() {
		if !transferred {
			closeProviders(cfg)
			_ = closeCache()
		}
	}()
	probe, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(settings.Port))
	if err != nil {
		return fmt.Errorf("代理端口被占用：%w", err)
	}
	_ = probe.Close()
	udpProbe, err := net.ListenPacket("udp", "127.0.0.1:"+strconv.Itoa(settings.Port))
	if err != nil {
		return fmt.Errorf("UDP 代理端口被占用：%w", err)
	}
	_ = udpProbe.Close()
	if err = storage.WriteFile(filepath.Join(e.dir, "runtime.yaml"), data); err != nil {
		return err
	}
	e.subscribeLogs()
	executor.ApplyConfig(cfg, true)
	e.active = cfg
	transferred = true
	runtimeState.owner = e
	e.testContext, e.testCancel = context.WithCancel(context.Background())
	// ApplyConfig logs bind failures instead of returning them; inspect the port.
	if listener.GetPorts().MixedPort != settings.Port {
		_ = e.stop()
		return errors.New("Mihomo 未能监听代理端口，请查看日志")
	}
	dialer := net.Dialer{Timeout: time.Second}
	conn, err := dialer.DialContext(ctx, "tcp", "127.0.0.1:"+strconv.Itoa(settings.Port))
	if err != nil {
		_ = e.stop()
		return fmt.Errorf("代理监听未就绪：%w", err)
	}
	_ = conn.Close()
	if err = ctx.Err(); err != nil {
		_ = e.stop()
		return err
	}
	return nil
}

func (e *Engine) Stop() error {
	runtimeState.Lock()
	defer runtimeState.Unlock()
	if runtimeState.owner != e {
		return nil
	}
	return e.stop()
}

func (e *Engine) stop() error {
	if e.testCancel != nil {
		e.testCancel()
		e.tests.Wait()
		e.testCancel = nil
	}
	tunnel.OnSuspend()
	listener.ReCreateMixed(0, tunnel.Tunnel)
	dns.ReCreateServer("", nil, nil)
	statistic.DefaultManager.Range(func(c statistic.Tracker) bool { _ = c.Close(); return true })
	executor.Shutdown()
	if e.active != nil {
		closeProviders(e.active)
		e.active = nil
	}
	tunnel.UpdateProxies(nil, nil)
	tunnel.UpdateRules(nil, nil, nil)
	runtimeState.owner = nil
	e.unsubscribeLogs()
	return closeCache()
}
