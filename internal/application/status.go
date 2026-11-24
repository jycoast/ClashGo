package application

import (
	"context"
	"errors"
	"strconv"

	"clashgo/internal/model"
)

func (s *Service) Poll(ctx context.Context) (model.Snapshot, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, err := s.core.Snapshot(ctx)
	state.Recovery = s.proxy.Pending()
	if !state.Running && state.Recovery {
		if e := s.proxy.Restore(); e != nil {
			return state, e
		}
		state.Recovery = false
	}
	if state.Running && state.Recovery {
		var proxyErr error
		state.Proxy, proxyErr = s.proxy.IsEnabled(strconv.Itoa(s.config.Port))
		if proxyErr != nil {
			return state, errors.Join(err, proxyErr)
		}
	}
	return state, err
}
