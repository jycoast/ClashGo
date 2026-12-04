package application

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"clashgo/internal/model"
)

func (s *Service) Start(ctx context.Context, cfg model.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancelTests()
	if s.proxy.Pending() {
		return errors.New("请先恢复上次运行遗留的系统代理")
	}
	cfg.Source = s.config.Source
	cfg.Override = s.config.Override
	raw, err := os.ReadFile(filepath.Join(s.dir, "profile.yaml"))
	if err != nil {
		return errors.New("请先导入并校验配置")
	}
	if err = s.core.Start(ctx, cfg, raw); err != nil {
		return err
	}
	s.config = cfg
	if err = s.save(); err != nil {
		_ = s.core.Stop()
		return err
	}
	return nil
}

func (s *Service) Stop() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancelTests()
	if err := s.proxy.Restore(); err != nil {
		return err
	}
	return s.core.Stop()
}
