package desktop

import (
	"context"
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (a *app) overview(c *ui.Context) {
	status := "已停止"
	if a.state.Running {
		status = "运行中"
	}
	ui.Text(c, "内核："+status).FontSize(20)
	if a.state.Version != "" {
		ui.Text(c, "Mihomo "+a.state.Version)
	}
	proxy := "未开启"
	if a.state.Proxy {
		proxy = "已开启"
	}
	ui.Text(c, "系统代理："+proxy)
	ui.Text(c, fmt.Sprintf("上传 %.1f KB/s   ·   下载 %.1f KB/s", float64(a.state.Up)/1024, float64(a.state.Down)/1024))
	ui.Row(c).Gap(10).Children(func() {
		ui.PrimaryButton(c.Key("start"), "启动内核").Disabled(a.busy || a.state.Running).OnClick(a.Start)
		ui.Button(c.Key("stop"), "停止内核").Disabled(a.busy || !a.state.Running).OnClick(func() { a.run("停止内核", func(context.Context) error { return a.backend.Stop() }) })
		label := "开启系统代理"
		if a.state.Proxy {
			label = "关闭系统代理"
		}
		ui.Button(c.Key("proxy"), label).Disabled(a.busy || !a.state.Running).OnClick(a.toggleProxy)
	})
	if a.state.Recovery {
		ui.Button(c.Key("recover"), "恢复系统代理").Disabled(a.busy).OnClick(func() { a.run("恢复系统代理", func(context.Context) error { return a.backend.SetProxy(false) }) })
	}
	ui.Text(c, "运行模式："+a.state.Mode)
	ui.Row(c).Gap(8).Children(func() {
		for _, mode := range []struct{ value, label string }{{"rule", "规则"}, {"global", "全局"}, {"direct", "直连"}} {
			ui.Button(c.Key(mode.value), mode.label).Disabled(a.busy || !a.state.Running).OnClick(func() {
				a.run("切换模式", func(ctx context.Context) error { return a.backend.SetMode(ctx, mode.value) })
			})
		}
	})
	ui.Text(c, "首次使用：在「配置」中导入订阅，即可使用内置 Mihomo。").TextColor(c.Theme().TextMuted)
	ui.Text(c, "关闭窗口后在托盘继续运行；退出会恢复代理并停止内核。").TextColor(c.Theme().TextMuted)
	ui.Button(c.Key("quit"), "退出 ClashGo").Disabled(a.busy).OnClick(func() { mygo.App.Quit() })
}
