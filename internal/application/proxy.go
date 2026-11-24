package application

import (
	"errors"
	"strconv"
)

func (s *Service) SetProxy(on bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !on {
		return s.proxy.Restore()
	}
	if !s.core.Running() {
		return errors.New("请先启动内核")
	}
	return s.proxy.Enable(strconv.Itoa(s.config.Port))
}
