package desktop

import (
	"context"

	"github.com/egoist/mygo/ui"
)

func (a *app) configView(c *ui.Context) {
	ui.Text(c, "自定义内核路径（可选）")
	ui.TextInput(c.Key("core"), &a.core).Label("内核文件").Placeholder("留空使用内置 Mihomo " + a.info.CoreVersion).FillWidth().Disabled(a.busy || a.state.Running)
	ui.Text(c, "订阅 URL 或本地 YAML 路径")
	ui.TextInput(c.Key("source"), &a.source).Label("订阅 URL 或本地 YAML 路径").Placeholder("https://… 或本地文件路径").FillWidth().Disabled(a.busy || a.state.Running)
	ui.Text(c, "本机混合代理端口")
	ui.TextInput(c.Key("port"), &a.port).Label("本机混合代理端口").Width(220).Disabled(a.busy || a.state.Running)
	ui.PrimaryButton(c.Key("import"), "导入 / 更新并校验").Disabled(a.busy || a.state.Running).OnClick(func() {
		cfg, err := a.config()
		if err != nil {
			a.status = err.Error()
			return
		}
		a.run("导入配置", func(ctx context.Context) error { return a.backend.ImportConfig(ctx, cfg) })
	})
	ui.Text(c, "支持 Clash / Mihomo YAML。更新配置前请先停止内核。")
	ui.Text(c, "首版关闭 TUN、局域网监听及额外入站，仅开放本机混合端口。")
	if a.backend != nil {
		ui.Text(c, "数据目录："+a.info.DataDir).FontSize(12).TextColor(c.Theme().TextMuted)
	}
}
