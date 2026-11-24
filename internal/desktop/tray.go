package desktop

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"

	"github.com/egoist/mygo"
)

func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 3; y < 29; y++ {
		for x := 3; x < 29; x++ {
			if x < 9 || y < 9 || y > 22 {
				img.Set(x, y, color.NRGBA{R: 55, G: 151, B: 230, A: 255})
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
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
