package application

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"clashgo/internal/profile"
)

// SaveOverride validates against the imported profile, but never modifies it.
// Without a profile, a minimal configuration allows preparing DIRECT rules first.
func (s *Service) SaveOverride(ctx context.Context, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.core.Running() {
		return errors.New("请先停止内核，再保存覆写；下次启动生效")
	}
	raw, err := os.ReadFile(filepath.Join(s.dir, "profile.yaml"))
	if os.IsNotExist(err) {
		raw = []byte("rules: []\n")
	} else if err != nil {
		return err
	}
	text = strings.TrimSpace(text)
	data, err := profile.RuntimeConfigWithOverride(raw, s.config.Port, text)
	if err != nil {
		return err
	}
	if err := s.core.Validate(ctx, data); err != nil {
		return err
	}
	previous := s.config.Override
	s.config.Override = text
	if err := s.save(); err != nil {
		s.config.Override = previous
		return err
	}
	return nil
}
