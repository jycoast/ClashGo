package application

import (
	"context"
	"errors"
	"path/filepath"

	"clashgo/internal/model"
	"clashgo/internal/profile"
	"clashgo/internal/storage"
)

func (s *Service) ImportConfig(ctx context.Context, cfg model.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cancelTests()
	if s.core.Running() {
		return errors.New("请先停止内核，再导入或更新配置")
	}
	raw, err := profile.ReadSource(ctx, cfg.Source)
	if err != nil {
		return err
	}
	cfg.Override = s.config.Override
	data, err := profile.RuntimeConfigWithOverride(raw, cfg.Port, cfg.Override)
	if err != nil {
		return err
	}
	if err = s.core.Validate(ctx, data); err != nil {
		return err
	}
	if err = storage.WriteFile(filepath.Join(s.dir, "profile.yaml"), raw); err != nil {
		return err
	}
	s.config = cfg
	return s.save()
}
