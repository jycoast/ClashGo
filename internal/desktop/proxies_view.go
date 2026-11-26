package desktop

import (
	"context"
	"strings"

	"github.com/egoist/mygo/ui"
)

func (a *app) proxyView(c *ui.Context) {
	ui.TextInput(c.Key("search"), &a.search).Placeholder("搜索节点或策略组").Label("搜索").FillWidth()
	if !a.state.Running {
		ui.Text(c, "请先启动内核")
		return
	}
	ui.Collapsible(c.Key("advanced"), "Advanced", &a.advanced, func() {
		ui.Checkbox(c.Key("verbose"), &a.verbose, "Verbose logging")
		ui.Checkbox(c.Key("experimental"), &a.experimental, "Experimental features")
	})
	ui.Scroll(c).Fill().Children(func() {
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			if len(a.state.Groups) == 0 {
				ui.Text(c, "当前配置没有策略组")
			}
			for _, group := range a.state.Groups {
				ui.Column(c.Key("group-" + group.Name)).FillWidth().Gap(6).Children(func() {
					ui.Text(c, group.Name+" · "+group.Type+" · 当前："+group.Now).Bold()
					for _, node := range group.All {
						if a.search != "" && !strings.Contains(strings.ToLower(group.Name+" "+node), strings.ToLower(a.search)) {
							continue
						}
						label := node
						if node == group.Now {
							label = "✓ " + node
						}
						ui.Button(c.Key("node-"+node), label).Disabled(a.busy || !strings.EqualFold(group.Type, "Selector")).OnClick(func() {
							a.run("切换节点", func(ctx context.Context) error { return a.backend.SelectNode(ctx, group.Name, node) })
						})
					}
				})
			}
		})
	})
}
