package core

import (
	"context"

	"clashgo/internal/model"
)

func (s *Engine) Snapshot(ctx context.Context) (model.Snapshot, error) {
	result := model.Snapshot{Running: s.Running(), Logs: s.logs.text()}
	if !result.Running {
		return result, nil
	}
	groups, err := s.api.Groups(ctx)
	if err != nil {
		return result, err
	}
	result.Groups = groups
	var cfg struct {
		Mode string `json:"mode"`
	}
	if err = s.api.Request(ctx, "GET", "/configs", nil, &cfg); err != nil {
		return result, err
	}
	result.Mode = cfg.Mode
	var version struct {
		Version string `json:"version"`
	}
	if err = s.api.Request(ctx, "GET", "/version", nil, &version); err != nil {
		return result, err
	}
	result.Version = version.Version
	var connections struct {
		Connections []model.Connection `json:"connections"`
	}
	if err = s.api.Request(ctx, "GET", "/connections", nil, &connections); err != nil {
		return result, err
	}
	result.Connections = connections.Connections
	var traffic struct {
		Up   int64 `json:"up"`
		Down int64 `json:"down"`
	}
	if err = s.api.Request(ctx, "GET", "/traffic", nil, &traffic); err != nil {
		return result, err
	}
	result.Up = traffic.Up
	result.Down = traffic.Down
	return result, nil
}
