package desktop

import (
	"context"
	"log"
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func Run(service Backend, info Info) error {
	mygo.App.SetName("ClashGo")
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	a := &app{backend: service, info: info, source: info.Settings.Source, port: strconv.Itoa(info.Settings.Port), status: "准备就绪"}
	a.testURL = info.Settings.TestURL
	a.override = info.Settings.Override
	if info.Recovery {
		a.state.Recovery = true
		a.status = "检测到上次运行的代理恢复记录，准备恢复后启动内核"
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	mygo.App.WhenReady(func() {
		a.window = mygo.NewWindow(mygo.WindowOptions{Title: "ClashGo", Width: 980, Height: 720, MinWidth: 800, MinHeight: 600, StateKey: "main", Content: ui.View(a.view)})
		a.update = a.window.Update
		show := func() { a.window.Show(); a.window.Focus() }
		mygo.App.OnSecondInstance(func([]string, string) { show() })
		a.installTray(show)
		mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
			if a.quitting {
				if a.busy || a.state.Running || a.state.Recovery {
					e.PreventDefault()
				}
				return
			}
			if e.SessionEnding {
				a.cancelDelayTests()
				if err := service.Stop(); err != nil {
					log.Print(err)
				}
				return
			}
			e.PreventDefault()
			if a.busy {
				a.status = "请等待当前操作完成后退出"
				show()
				return
			}
			a.run("退出前清理", func(context.Context) error { return service.Stop() })
			a.quitting = true
		})
		a.startCore(info.Recovery)
		go a.pollLoop(ctx, cancel, service, show)
	})
	runErr := mygo.App.Run()
	a.cancelDelayTests()
	cancel()
	if err := service.Stop(); err != nil {
		log.Print("清理失败：", err)
	}
	return runErr
}
