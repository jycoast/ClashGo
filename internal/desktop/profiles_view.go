package desktop

import (
	"context"

	"clashgo/internal/model"

	"github.com/egoist/mygo/ui"
)

func (a *app) configView(c *ui.Context) {
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Text(c, "订阅 URL 或本地 YAML 路径")
			ui.TextInput(c.Key("source"), &a.source).Label("订阅来源").Placeholder("https://… 或本地文件路径").FillWidth().Disabled(a.busy || a.state.Running)
			ui.Text(c, "本机混合代理端口")
			ui.TextInput(c.Key("port"), &a.port).Label("本机混合代理端口").Width(220).Disabled(a.busy || a.state.Running)
			ui.Text(c, "延迟测试地址（留空使用默认地址，随配置导入保存）")
			ui.TextInput(c.Key("test-url"), &a.testURL).Label("延迟测试地址").Placeholder(model.DefaultTestURL).FillWidth().Disabled(a.busy || a.state.Running)
			ui.PrimaryButton(c.Key("import"), "导入 / 更新并校验").Disabled(a.busy || a.state.Running).OnClick(func() {
				cfg, err := a.config()
				if err != nil {
					a.status = err.Error()
					return
				}
				a.run("导入配置", func(ctx context.Context) error { return a.backend.ImportConfig(ctx, cfg) })
			})
			ui.Text(c, "规则覆写 · 直连白名单").Bold()
			ui.Text(c, "停止内核后编辑并保存；+rules 优先于订阅规则，下次启动生效（规则模式）。留空保存可清除。").TextColor(c.Theme().TextMuted)
			ui.TextArea(c.Key("override"), &a.override).Label("规则覆写").
				Placeholder("+rules:\n  - IP-CIDR,172.10.10.0/24,DIRECT\n  - IP-CIDR,172.20.10.0/24,DIRECT\n  - IP-CIDR,172.16.0.0/12,DIRECT").
				FillWidth().Height(150).Disabled(a.busy || a.state.Running)
			ui.Button(c.Key("save-override"), "保存并校验覆写").Disabled(a.busy || a.state.Running).OnClick(func() {
				text := a.override
				a.run("保存覆写", func(ctx context.Context) error { return a.backend.SaveOverride(ctx, text) })
			})
			if a.backend != nil {
				ui.Text(c, "数据目录："+a.info.DataDir).FontSize(12).TextColor(c.Theme().TextMuted)
			}
		})
	})
}
