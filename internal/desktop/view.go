package desktop

import (
	"github.com/egoist/mygo/ui"
)

func (a *app) view(c *ui.Context) {

	ui.Row(c).Fill().Children(func() {
		ui.Column(c).Width(150).FillHeight().Padding(18).Gap(12).Children(func() {
			ui.Text(c, "ClashGo").FontSize(24).Bold()
			a.modeSelector(c)
			ui.Form(c, func() {
				ui.Field(c, "系统代理", func() {
					on := a.state.Proxy
					ui.Switch(c.Key("system-proxy"), &on).
						Disabled(a.busy || a.quitting || (!a.state.Running && !a.state.Proxy)).
						OnClick(func() { a.setProxy(on) })
				})
			})
			for _, page := range []string{"代理", "配置", "连接", "日志"} {
				ui.Button(c.Key("nav-"+page), page).Width(112).OnClick(func() { a.page = page })
			}
		})

		ui.Column(c).Fill().Padding(24).Gap(16).Children(func() {
			title := a.page
			ui.Text(c, title).FontSize(26)
			ui.Text(c.Key("status"), a.status).TextColor(c.Theme().TextMuted)
			switch a.page {
			case "配置":
				a.configView(c)
			case "代理":
				a.proxyView(c)
			case "连接":
				a.connectionsView(c)
			case "日志":
				ui.Text(c, "内核输出 · 最近 200 行")
				ui.TextArea(c.Key("logs"), &a.state.Logs).ReadOnly(true).Fill()
			default:
				a.proxyView(c)
			}
		})
	})
}
