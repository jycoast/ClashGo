package application

import (
	"context"
)

func (s *Service) SelectNode(ctx context.Context, group, node string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.core.SelectNode(ctx, group, node)
}

func (s *Service) SetMode(ctx context.Context, mode string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.core.SetMode(ctx, mode)
}

func (s *Service) CloseConnection(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.core.CloseConnection(ctx, id)
}
