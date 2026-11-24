package application

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"clashgo/internal/model"
	"clashgo/internal/profile"
	"clashgo/internal/storage"
)

func (s *Service) ImportConfig(ctx context.Context, cfg model.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.core.Running() {
		return errors.New("请先停止内核，再导入或更新配置")
	}
	core, err := s.core.Resolve(cfg.Core)
	if err != nil {
		return err
	}
	raw, err := profile.ReadSource(ctx, cfg.Source)
	if err != nil {
		return err
	}
	data, err := profile.RuntimeConfig(raw, cfg.Port, "127.0.0.1:19090", "validation-only")
	if err != nil {
		return err
	}
	candidate := filepath.Join(s.dir, "candidate.yaml")
	defer os.Remove(candidate)
	if err = storage.WriteFile(candidate, data); err != nil {
		return err
	}
	if err = s.core.Validate(ctx, core, candidate); err != nil {
		return err
	}
	if err = storage.WriteFile(filepath.Join(s.dir, "profile.yaml"), raw); err != nil {
		return err
	}
	s.config = cfg
	return s.save()
}
