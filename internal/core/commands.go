package core

import (
	"context"
	"errors"
	"net/url"
)

func (s *Engine) SelectNode(ctx context.Context, group, node string) error {
	if !s.Running() {
		return errors.New("内核未运行")
	}
	return s.api.SelectNode(ctx, group, node)
}

func (s *Engine) SetMode(ctx context.Context, mode string) error {
	if !s.Running() {
		return errors.New("内核未运行")
	}
	return s.api.Request(ctx, "PATCH", "/configs", map[string]string{"mode": mode}, nil)
}

func (s *Engine) CloseConnection(ctx context.Context, id string) error {
	if !s.Running() {
		return errors.New("内核未运行")
	}
	return s.api.Request(ctx, "DELETE", "/connections/"+url.PathEscape(id), nil, nil)
}
