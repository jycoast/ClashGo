package desktop

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"clashgo/internal/model"
)

func (a *app) run(label string, work func(context.Context) error) {
	if a.busy || a.quitting {
		return
	}
	switch label {
	case "启动内核", "停止内核", "导入配置", "退出前清理":
		a.cancelDelayTests()
	}
	a.busy = true
	a.generation++
	a.status = label + "…"
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		err := work(ctx)
		state, pollErr := a.backend.Poll(ctx)
		a.update(func() {
			a.busy = false
			a.state = state
			if err != nil {
				a.status = err.Error()
			} else if pollErr != nil {
				a.status = pollErr.Error()
			} else {
				a.status = label + "完成"
			}
		})
	}()
}

func (a *app) config() (model.Settings, error) {
	port, err := strconv.Atoi(strings.TrimSpace(a.port))
	if err != nil || port < 1024 || port > 65535 {
		return model.Settings{}, fmt.Errorf("代理端口必须在 1024–65535 之间")
	}
	return model.Settings{Source: strings.TrimSpace(a.source), Port: port, TestURL: strings.TrimSpace(a.testURL)}, nil
}

func (a *app) Start() {
	a.startCore(false)
}

// Development rebuilds and crashes may skip shutdown. Recover proxy ownership
// before the one-shot launch attempt instead of skipping automatic startup.
func (a *app) startCore(restoreProxy bool) {
	cfg, err := a.config()
	if err != nil {
		a.status = err.Error()
		return
	}
	a.run("启动内核", func(ctx context.Context) error {
		if restoreProxy {
			if err := a.backend.SetProxy(false); err != nil {
				return fmt.Errorf("恢复上次系统代理失败，内核未启动：%w", err)
			}
		}
		return a.backend.Start(ctx, cfg)
	})
}

func (a *app) toggleProxy() {
	a.setProxy(!a.state.Proxy)
}

func (a *app) setProxy(on bool) {
	a.run("更新系统代理", func(context.Context) error { return a.backend.SetProxy(on) })
}
