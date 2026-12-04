package desktop

import (
	"context"

	"clashgo/resources"

	"github.com/egoist/mygo"
)

func trayIcon() []byte {
	return resources.TrayIcon
}

func (a *app) installTray(show func()) {
	menu := mygo.NewMenu([]*mygo.MenuItem{{Label: "打开 ClashGo", Click: func(*mygo.MenuItem, *mygo.Window) { show() }}, {Label: "切换系统代理", Click: func(*mygo.MenuItem, *mygo.Window) { a.toggleProxy() }}, {Label: "停止内核", Click: func(*mygo.MenuItem, *mygo.Window) {
		a.run("停止内核", func(context.Context) error { return a.backend.Stop() })
	}}, mygo.Separator(), {Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) { mygo.App.Quit() }}})
	tray, trayErr := mygo.NewTray(mygo.TrayOptions{ID: "clashgo", Icon: trayIcon(), ToolTip: "ClashGo", Menu: menu})
	if trayErr != nil {
		a.status = "托盘创建失败：" + trayErr.Error()
	} else {
		a.window.OnClose(func(e *mygo.CloseEvent) {
			if !a.quitting || a.busy {
				e.PreventDefault()
				a.window.Hide()
			}
		})
		mygo.App.OnQuit(func() { tray.Destroy() })
	}

}
