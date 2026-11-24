//go:build !windows

package systemproxy

import (
	"errors"
)

type systemProxy struct{}

func (systemProxy) Read() (proxyState, error) {
	return nil, errors.New("首版仅支持 Windows 系统代理；可手动配置 127.0.0.1 代理端口")
}
func (systemProxy) Write(proxyState) error { return errors.New("此平台尚未支持系统代理") }
