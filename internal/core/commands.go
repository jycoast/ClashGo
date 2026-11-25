package core

import (
	"context"
	"errors"
	"fmt"

	"github.com/metacubex/mihomo/adapter/outboundgroup"
	profileState "github.com/metacubex/mihomo/component/profile"
	"github.com/metacubex/mihomo/component/profile/cachefile"
	"github.com/metacubex/mihomo/tunnel"
	"github.com/metacubex/mihomo/tunnel/statistic"
)

func (e *Engine) check(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if runtimeState.owner != e {
		return errors.New("内核未运行")
	}
	return nil
}

func (e *Engine) SelectNode(ctx context.Context, group, node string) error {
	runtimeState.Lock()
	defer runtimeState.Unlock()
	if err := e.check(ctx); err != nil {
		return err
	}
	proxy, ok := tunnel.Proxies()[group]
	if !ok {
		return fmt.Errorf("策略组不存在：%s", group)
	}
	selector, ok := proxy.Adapter().(outboundgroup.SelectAble)
	if !ok {
		return errors.New("此策略组不支持手动选择")
	}
	if err := selector.Set(node); err != nil {
		return err
	}
	if profileState.StoreSelected.Load() {
		cachefile.Cache().SetSelected(group, node)
	}
	return nil
}
func (e *Engine) SetMode(ctx context.Context, value string) error {
	runtimeState.Lock()
	defer runtimeState.Unlock()
	if err := e.check(ctx); err != nil {
		return err
	}
	var mode tunnel.TunnelMode
	if err := mode.UnmarshalText([]byte(value)); err != nil {
		return err
	}
	tunnel.SetMode(mode)
	return nil
}
func (e *Engine) CloseConnection(ctx context.Context, id string) error {
	runtimeState.Lock()
	defer runtimeState.Unlock()
	if err := e.check(ctx); err != nil {
		return err
	}
	if conn := statistic.DefaultManager.Get(id); conn != nil {
		return conn.Close()
	}
	return nil
}
