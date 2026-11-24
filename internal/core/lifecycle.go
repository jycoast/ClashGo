package core

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"

	"clashgo/internal/model"
	"clashgo/internal/profile"
	"clashgo/internal/storage"
)

func (s *Engine) Start(ctx context.Context, cfg model.Settings, raw []byte) error {
	if s.Running() {
		return errors.New("内核已经运行")
	}
	core, err := s.Resolve(cfg.Core)
	if err != nil {
		return err
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return err
	}
	addr := listener.Addr().String()
	listener.Close()
	secretBytes := make([]byte, 32)
	if _, err = rand.Read(secretBytes); err != nil {
		return err
	}
	secret := hex.EncodeToString(secretBytes)
	data, err := profile.RuntimeConfig(raw, cfg.Port, addr, secret)
	if err != nil {
		return err
	}
	path := filepath.Join(s.dir, "runtime.yaml")
	if err = storage.WriteFile(path, data); err != nil {
		return err
	}
	if err = s.Validate(ctx, core, path); err != nil {
		return err
	}
	// Refuse an occupied proxy port rather than report an unusable core as ready.
	probe, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(cfg.Port))
	if err != nil {
		return fmt.Errorf("代理端口被占用：%w", err)
	}
	probe.Close()
	cmd := exec.Command(core, "-d", s.dir, "-f", path)
	prepareCommand(cmd)
	cmd.Stdout = &s.logs
	cmd.Stderr = &s.logs
	if err = cmd.Start(); err != nil {
		return err
	}
	release, err := containProcess(cmd)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return fmt.Errorf("绑定内核生命周期失败：%w", err)
	}
	p := &coreProcess{cmd: cmd, done: make(chan struct{})}
	s.process = p
	go func() { p.err = cmd.Wait(); release(); close(p.done) }()
	s.api = NewClient(addr, secret)
	readyCtx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	for {
		var version any
		if err = s.api.Request(readyCtx, "GET", "/version", nil, &version); err == nil {
			return nil
		}
		select {
		case <-p.done:
			return fmt.Errorf("内核提前退出，请查看日志：%v", p.err)
		case <-readyCtx.Done():
			_ = s.kill()
			return errors.New("内核启动超时，请查看日志")
		case <-time.After(200 * time.Millisecond):
		}
	}
}

func (s *Engine) kill() error {
	if s.process == nil {
		return nil
	}
	p := s.process
	select {
	case <-p.done:
		s.process = nil
		return nil
	default:
	}
	if err := p.cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	select {
	case <-p.done:
		s.process = nil
		return nil
	case <-time.After(5 * time.Second):
		return errors.New("内核停止超时")
	}
}

func (s *Engine) Stop() error {
	if s.api != nil {
		s.api.client.CloseIdleConnections()
	}
	return s.kill()
}
